package wininstall

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A header-only fixture. Never run a test image or touch the installed app.
func fixturePE() []byte {
	b := make([]byte, 512)
	copy(b, "MZ")
	b[60] = 64
	p := b[64:]
	copy(p, "PE")
	binary.LittleEndian.PutUint16(p[4:], 0x8664)
	p[6], p[20], p[22] = 1, 240, 2
	binary.LittleEndian.PutUint16(p[24:], 0x20b)
	p[41], p[92] = 16, 2
	return b
}

func hashBytes(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

func TestStage(t *testing.T) {
	valid := fixturePE()
	hash := hashBytes(valid)
	for _, tc := range []struct {
		name string
		data []byte
		sum  string
		ok   bool
	}{
		{"match", valid, hash, true},
		{"mismatch", valid, strings.Repeat("0", 64), false},
		{"empty", nil, hashBytes(nil), false},
		{"truncated", valid[:100], hashBytes(valid[:100]), false},
		{"uppercase", valid, strings.ToUpper(hash), false},
		{"invalid", valid, strings.Repeat("z", 64), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst, err := os.CreateTemp(t.TempDir(), "stage")
			if err != nil {
				t.Fatal(err)
			}
			defer dst.Close()
			if err = stageImage(dst, bytes.NewReader(tc.data), tc.sum); (err == nil) != tc.ok {
				t.Fatalf("stage returned %v", err)
			}
			if tc.ok {
				got := make([]byte, len(valid))
				if _, err = dst.ReadAt(got, 0); err != nil || !bytes.Equal(got, valid) {
					t.Fatal("published bytes differ")
				}
			}
		})
	}
}

func TestPERejectsInvalidHeaders(t *testing.T) {
	for _, tc := range []struct {
		offset int
		value  byte
	}{
		{0, 0}, {60, 0}, {64, 0}, {68, 0}, {70, 0}, {84, 0}, {86, 0}, {87, 32}, {89, 1}, {105, 0}, {156, 3},
	} {
		b := fixturePE()
		b[tc.offset] = tc.value
		if windowsGUI(bytes.NewReader(b)) {
			t.Fatalf("accepted broken PE field at %d", tc.offset)
		}
	}
}

func TestReplacement(t *testing.T) {
	for _, scenario := range []string{"publish", "restart", "old locked", "prior occupied", "publish failed", "destination occupied", "restart failed"} {
		t.Run(scenario, func(t *testing.T) {
			current := filepath.Join("Downloads", "Glidepair (1).exe")
			prior := "previous"
			files := map[string]string{current: "original"}
			if scenario == "prior occupied" {
				files[prior] = "user file"
			}
			oldPath := current
			r := replacement{
				current: current, prior: prior,
				moveCurrent: func(to string) error {
					if scenario == "old locked" || files[to] != "" {
						return errors.New("locked")
					}
					files[to] = files[oldPath]
					delete(files, oldPath)
					oldPath = to
					return nil
				},
				publish: func() error {
					if scenario == "destination occupied" {
						files[current] = "user file"
					}
					if files[current] != "" || scenario == "publish failed" {
						return errors.New("move denied")
					}
					files[current] = "update"
					return nil
				},
			}
			started := false
			if strings.HasPrefix(scenario, "restart") {
				r.launch = func() error {
					started = true
					if files[current] != "update" {
						t.Fatal("started wrong image")
					}
					if scenario == "restart failed" {
						return errors.New("launch denied")
					}
					return nil
				}
				r.removeNew = func() error {
					if files[current] != "update" {
						t.Fatal("discarded wrong image")
					}
					delete(files, current)
					return nil
				}
			}
			err := r.run()
			ok := scenario == "publish" || scenario == "restart"
			if (err == nil) != ok || started != (r.launch != nil) {
				t.Fatalf("restart %v, error %v", started, err)
			}
			wantCurrent, wantPrior := "original", ""
			switch scenario {
			case "publish", "restart":
				wantCurrent, wantPrior = "update", "original"
			case "prior occupied":
				wantPrior = "user file"
			case "destination occupied":
				wantCurrent, wantPrior = "user file", "original"
				if !strings.Contains(err.Error(), prior) {
					t.Fatal("missing recovery path")
				}
			}
			if files[current] != wantCurrent || files[prior] != wantPrior {
				t.Fatal(files)
			}
		})
	}
}

func TestPriorTokenBindsFileIdentity(t *testing.T) {
	hash := hashBytes(fixturePE())
	token := priorToken("original", hash)
	if !validHash(token) || token == priorToken("copy", hash) || token == priorToken("original", hashBytes(nil)) {
		t.Fatal("cleanup token must identify both the original file and its contents")
	}
}
