package macinstall

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

type fixture struct {
	path string
	mode os.FileMode
}

func makeArchive(t *testing.T, root string, entries ...fixture) (string, string) {
	t.Helper()
	var data bytes.Buffer
	z := zip.NewWriter(&data)
	for _, entry := range entries {
		h := zip.FileHeader{Name: entry.path}
		h.SetMode(entry.mode)
		f, err := z.CreateHeader(&h)
		if err != nil {
			t.Fatal(err)
		}
		if !entry.mode.IsDir() && !strings.HasSuffix(entry.path, "/") {
			if _, err := f.Write([]byte("0.5.0")); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "fixture.zip")
	if err := os.WriteFile(path, data.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(data.Bytes())
	return path, hex.EncodeToString(digest[:])
}

func TestRejectArchive(t *testing.T) {
	const file = appName + "/" + executable
	for _, bad := range []fixture{
		{"../escape", 0644}, {appName + "/Contents/../../../escape", 0644},
		{"/" + file, 0644}, {"Glidepair.exe", 0644}, {"Other.app/Contents/file", 0644},
		{appName + "/Contents/._extra", 0644}, {file + "\\bad", 0644}, {file + ":fork", 0644},
		{appName + "/Contents/link", os.ModeSymlink | 0777},
		{appName + "/Contents/link/", os.ModeSymlink | 0777},
		{file, 0644}, {strings.Replace(file, "MacOS", "macos", 1), 0644},
	} {
		root := t.TempDir()
		payload, digest := makeArchive(t, root, fixture{file, 0755}, bad)
		if err := unpack(payload, digest, root); err == nil {
			t.Errorf("accepted %q", bad.path)
		}
	}
	root := t.TempDir()
	many := make([]fixture, maxEntries+1)
	for n := range many {
		many[n] = fixture{fmt.Sprintf("%s/Contents/Resources/%d", appName, n), 0644}
	}
	payload, digest := makeArchive(t, root, many...)
	if unpack(payload, digest, root) == nil {
		t.Fatal("accepted too many files")
	}
}

func TestCheckBeforeExtract(t *testing.T) {
	root := t.TempDir()
	payload, digest := makeArchive(t, root, fixture{appName + "/" + executable, 0755})
	if unpack(payload, strings.Repeat("0", 64), root) == nil {
		t.Fatal("accepted wrong checksum")
	}
	if _, err := os.Lstat(filepath.Join(root, appName)); !os.IsNotExist(err) {
		t.Fatal("extracted before verification")
	}
	link := filepath.Join(root, "alias")
	if err := os.Symlink(payload, link); err != nil {
		t.Fatal(err)
	}
	if unpack(link, digest, t.TempDir()) == nil {
		t.Fatal("followed a link")
	}
	if err := os.Truncate(payload, maxArchive+1); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(unpack(payload, digest, t.TempDir()), errArchive) {
		t.Fatal("did not enforce compressed limit")
	}
}

func makeBundle(t *testing.T) (string, string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	app := filepath.Join(root, appName)
	bin := filepath.Join(app, executable)
	if err := os.MkdirAll(filepath.Dir(bin), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("0.4.1"), 0755); err != nil {
		t.Fatal(err)
	}
	return root, app
}

func TestBundlePath(t *testing.T) {
	root, app := makeBundle(t)
	bin := filepath.Join(app, executable)
	if got, err := installedBundle(bin); err != nil || got != app {
		t.Fatalf("valid path %q, %v", got, err)
	}
	for _, name := range []string{"/AppTranslocation/" + appName + "/" + executable, app, bin + ".copy", appName + "/" + executable} {
		if _, err := installedBundle(name); err == nil {
			t.Error("accepted invalid bundle path")
		}
	}
	alias := filepath.Join(root, "link")
	if err := os.Symlink(root, alias); err != nil {
		t.Fatal(err)
	}
	if _, err := installedBundle(filepath.Join(alias, appName, executable)); err == nil {
		t.Fatal("accepted symlink")
	}
}

// Exercise a real atomic swap between two inert directories. Inject only
// the signature decision, launch result and forced file system failures.
func TestAtomicInstall(t *testing.T) {
	for _, scenario := range []string{"restart", "stay closed", "signature", "version", "swap", "postcheck", "launch", "rollback"} {
		t.Run(scenario, func(t *testing.T) {
			root, app := makeBundle(t)
			sibling := filepath.Join(root, "Glidepair.exe")
			if err := os.WriteFile(sibling, []byte("unchanged"), 0600); err != nil {
				t.Fatal(err)
			}
			payload, digest := makeArchive(t, root, fixture{appName + "/", os.ModeDir | 0755}, fixture{appName + "/" + executable, 0644})
			launched, swaps := false, 0
			i := installer{
				verify: func(path, required string) (bundleIdentity, error) {
					if path != app && scenario == "signature" || path == app && swaps > 0 && scenario == "postcheck" {
						return bundleIdentity{}, errIdentity
					}
					if (path != app || swaps > 0) && required != "existing" {
						t.Fatal("missing installed requirement")
					}
					bin := filepath.Join(path, executable)
					info, err := os.Stat(bin)
					if err != nil || info.Mode()&0100 == 0 {
						t.Fatal("missing executable")
					}
					body, err := os.ReadFile(bin)
					return bundleIdentity{"existing", string(body)}, err
				},
				swap: func(a, b string) error {
					swaps++
					if scenario == "swap" || scenario == "rollback" && swaps == 2 {
						return errSwap
					}
					return unix.RenamexNp(a, b, unix.RENAME_SWAP)
				},
				launch: func(path string) error {
					if path != app {
						t.Fatal("launch must use the installed path")
					}
					launched = true
					if scenario == "launch" || scenario == "rollback" {
						return errors.New("simulated")
					}
					return nil
				},
			}
			version := "0.5.0"
			if scenario == "version" {
				version = "0.6.0"
			}
			err := i.install(app, payload, digest, version, scenario != "stay closed")
			success := scenario == "restart" || scenario == "stay closed"
			if success != (err == nil) {
				t.Fatalf("unexpected result %v", err)
			}
			if launched != (scenario == "restart" || scenario == "launch" || scenario == "rollback") {
				t.Fatal("unexpected launch")
			}
			want := "0.4.1"
			if success || scenario == "rollback" {
				want = "0.5.0"
			}
			got, _ := os.ReadFile(filepath.Join(app, executable))
			if string(got) != want {
				t.Fatalf("installed %q, want %s", got, want)
			}
			win, _ := os.ReadFile(sibling)
			if string(win) != "unchanged" {
				t.Fatal("touched Windows app")
			}
			stages, _ := filepath.Glob(filepath.Join(root, ".glidepair-update-*"))
			if scenario == "rollback" {
				if !errors.Is(err, errRecovery) || len(stages) != 1 {
					t.Fatal("lost recovery copy")
				}
				saved, _ := os.ReadFile(filepath.Join(stages[0], appName, executable))
				if string(saved) != "0.4.1" {
					t.Fatal("wrong recovery copy")
				}
			} else if len(stages) != 0 {
				t.Fatal("stage leak")
			}
		})
	}
}
