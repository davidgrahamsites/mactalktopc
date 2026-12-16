package updater

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"edges/feed"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func waitPhase(t *testing.T, m *Manager, phase string) Status {
	t.Helper()
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
		if s := m.Snapshot(); s.Phase == phase {
			return s
		}
	}
	t.Fatalf("wanted %s, got %+v", phase, m.Snapshot())
	return Status{}
}

func fake(t *testing.T, auto bool) *Manager {
	m := New(t.TempDir(), auto)
	m.check = func(_ context.Context, key ed25519.PublicKey) (feed.Release, error) {
		if len(key) != ed25519.PublicKeySize {
			t.Error("bad embedded key")
		}
		return feed.Release{Version: "9.0.1", Mac: feed.Asset{Name: "mac", Size: 3, SHA256: "macHash"}, Windows: feed.Asset{Name: "pc", Size: 2, SHA256: "pcHash"}}, nil
	}
	m.download = func(_ context.Context, _ feed.Release, a feed.Asset, w io.Writer, progress func(int64)) error {
		_, err := io.WriteString(w, a.Name)
		progress(a.Size)
		return err
	}
	m.apply = func(string, string, string, bool) error { t.Fatal("unexpected install"); return nil }
	return m
}
func TestOnlyInstallAtQuitOrExplicitRestart(t *testing.T) {
	for _, tc := range []struct{ windows, auto, restart, install bool }{
		{false, true, false, true}, {true, true, false, true}, {true, false, false, false}, {false, false, true, true}, {true, true, true, true},
	} {
		m := fake(t, tc.auto)
		m.windows = tc.windows
		calls := 0
		m.apply = func(path, digest, v string, restart bool) error {
			calls++
			expected := "mac"
			if tc.windows {
				expected = "pc"
			}
			data, e := os.ReadFile(path)
			if e != nil || string(data) != expected || digest != expected+"Hash" || v != "9.0.1" || restart != tc.restart {
				t.Fatal("wrong installer arguments")
			}
			return nil
		}
		m.Start()
		if !tc.auto && m.Snapshot().Phase != "idle" {
			t.Fatal("automatic check while disabled")
		}
		m.Check()
		s := waitPhase(t, m, "ready")
		if calls != 0 || s.Done == 0 || s.Done != s.Total || s.Checked == 0 {
			t.Fatalf("unexpected readiness %+v", s)
		}
		for range 2 {
			if err := m.Finish(tc.restart); err != nil {
				t.Fatal(err)
			}
		}
		if (calls == 1) != tc.install || calls > 1 {
			t.Fatalf("%+v: %d installs", tc, calls)
		}
		if entries, _ := os.ReadDir(m.dir); len(entries) != 0 {
			t.Fatal("staging left behind")
		}
	}
}

func TestNoDowngradeOrBadUpdate(t *testing.T) {
	for _, version := range []string{"0.1.0", Version, "bad", "bad-signature", "bad-digest"} {
		m := fake(t, true)
		original := m.check
		m.check = func(ctx context.Context, k ed25519.PublicKey) (feed.Release, error) {
			if version == "bad-signature" {
				return feed.Verify([]byte("{}"), k)
			}
			r, _ := original(ctx, k)
			if version != "bad-digest" {
				r.Version = version
			}
			return r, nil
		}
		m.download = func(_ context.Context, _ feed.Release, _ feed.Asset, w io.Writer, _ func(int64)) error {
			if version != "bad-digest" {
				t.Error("downloaded stale or invalid release")
			}
			io.WriteString(w, "incomplete")
			return errors.New("integrity failure")
		}
		m.Check()
		phase := "current"
		if version == "bad-signature" || version == "bad-digest" {
			phase = "error"
		}
		waitPhase(t, m, phase)
		m.Finish(false)
		if entries, _ := os.ReadDir(m.dir); len(entries) != 0 {
			t.Fatal("left partial file")
		}
	}
}

func TestCancelAndDuplicateChecks(t *testing.T) {
	for _, quit := range []bool{false, true} {
		m := fake(t, true)
		var count atomic.Int32
		started := make(chan struct{}, 1)
		m.download = func(ctx context.Context, _ feed.Release, _ feed.Asset, _ io.Writer, _ func(int64)) error {
			count.Add(1)
			started <- struct{}{}
			<-ctx.Done()
			return ctx.Err()
		}
		m.Check()
		select {
		case <-started:
		case <-time.After(3 * time.Second):
			t.Fatal("check failed")
		}
		for range 20 {
			m.Check()
		}
		if quit {
			m.Finish(false)
		} else {
			m.Automatic(false)
			waitPhase(t, m, "idle")
			m.Finish(false)
		}
		for end := time.Now().Add(time.Second); ; time.Sleep(time.Millisecond) {
			if entries, _ := os.ReadDir(m.dir); len(entries) == 0 {
				break
			}
			if time.Now().After(end) {
				t.Fatal("partial file left")
			}
		}
		if count.Load() != 1 {
			t.Error("duplicate download")
		}
	}
}
func TestFailedInstallReportedOnce(t *testing.T) {
	m := fake(t, true)
	m.apply = func(string, string, string, bool) error { return errors.New("read-only") }
	m.Check()
	waitPhase(t, m, "ready")
	if m.Finish(true) == nil {
		t.Fatal("missing error")
	}
	next := New(filepath.Dir(m.dir), false)
	next.Start()
	if s := next.Snapshot(); s.Phase != "error" || s.Note == "" {
		t.Fatal(s)
	}
	next.Finish(false)
}

func TestSignedReleasePackages(t *testing.T) {
	if os.Getenv("GLIDEPAIR_VERIFY_RELEASE") != "1" {
		t.Skip("requires packaged release")
	}
	key, err := hex.DecodeString(string(bytes.TrimSpace([]byte(publicHex))))
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../release/Glidepair-update.json")
	if err != nil {
		t.Fatal(err)
	}
	r, err := feed.Verify(data, key)
	if err != nil || r.Version != Version {
		t.Fatalf("index %v %v", r, err)
	}
	for _, a := range []feed.Asset{r.Mac, r.Windows} {
		b, err := os.ReadFile(filepath.Join("../release", a.Name))
		digest := sha256.Sum256(b)
		if err != nil || int64(len(b)) != a.Size || hex.EncodeToString(digest[:]) != a.SHA256 {
			t.Fatalf("%s mismatch: %v", a.Name, err)
		}
	}
	if os.Getenv("GLIDEPAIR_VERIFY_PUBLIC") == "1" {
		ctx := context.Background()
		published, err := feed.Check(ctx, key)
		if err != nil || published != r {
			t.Fatalf("GitHub index: %v %v", published, err)
		}
		for _, a := range []feed.Asset{r.Windows, r.Mac} {
			if err := feed.Download(ctx, r, a, io.Discard, func(int64) {}); err != nil {
				t.Fatal(a.Name, err)
			}
			t.Log("Verified GitHub package", a.Name, a.Size, a.SHA256)
		}
	}
}
