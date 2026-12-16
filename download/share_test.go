package download

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestOnlyWindowsBinary(t *testing.T) {
	const host = "192.168.50.2:8787"
	data := []byte("MZ test application")
	_, lan, _ := net.ParseCIDR("192.168.50.0/24")
	h := handler(host, lan, data, "sample")
	for _, tc := range []struct {
		method, path, addr, authority string
		status                        int
	}{
		{"GET", "/", "192.168.50.4", host, 200}, {"HEAD", "/Glidepair.exe", "192.168.50.2", host, 200},
		{"GET", "/state", "192.168.50.3", host, 404}, {"GET", "/../identity.json", "192.168.50.3", host, 404},
		{"GET", "/Glidepair.app", "192.168.50.3", host, 404}, {"GET", "/", "192.168.51.4", host, 403},
		{"GET", "/", "203.0.113.8", host, 403}, {"GET", "/", "192.168.50.3", "example.com", 403},
		{"POST", "/", "192.168.50.4", host, 405}, {"DELETE", "/", "192.168.50.4", host, 405},
	} {
		r := httptest.NewRequest(tc.method, "http://"+tc.authority+tc.path, nil)
		r.RemoteAddr = tc.addr + ":2000"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Errorf("%+v returned %d", tc, w.Code)
		}
		if tc.status == 200 {
			if tc.method == "GET" && !bytes.Equal(w.Body.Bytes(), data) {
				t.Error("wrong bytes")
			}
			if tc.method == "HEAD" && w.Body.Len() != 0 {
				t.Error("body on HEAD")
			}
			if w.Header().Get("Content-Disposition") != "attachment; filename=\"Glidepair.exe\"" {
				t.Error("wrong name")
			}
		} else if bytes.Equal(w.Body.Bytes(), data) {
			t.Fatal("unauthorized download")
		}
	}
}
func TestReleaseDigest(t *testing.T) {
	p := filepath.Join(t.TempDir(), "Glidepair.exe")
	data := []byte("release")
	digest := sha256.Sum256(data)
	s := New(p, hex.EncodeToString(digest[:]))
	if _, e := s.verified(); e == nil {
		t.Fatal("missing package accepted")
	}
	if e := os.WriteFile(p, data, 0600); e != nil {
		t.Fatal(e)
	}
	if got, e := s.verified(); e != nil || !bytes.Equal(got, data) {
		t.Fatal(e)
	}
	if e := os.WriteFile(p, []byte("different"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := s.verified(); e == nil {
		t.Fatal("updated file trusted")
	}
	if s.Start(nil) == nil || s.Start(&net.IPNet{IP: net.IPv4(8, 8, 8, 8), Mask: net.CIDRMask(24, 32)}) == nil {
		t.Fatal("public binding")
	}
}
func TestExpiryAndRestart(t *testing.T) {
	s := &Share{}
	old := &http.Server{}
	now := &http.Server{}
	s.server = now
	s.close(old)
	if s.server != now {
		t.Fatal("old timer canceled current share")
	}
}

func TestDownloadStopsWhenMacIPChanges(t *testing.T) {
	share := &Share{url: "http://192.168.1.2:8787/", server: &http.Server{}, timer: time.NewTimer(time.Hour)}
	if url, _ := share.StatusFor("10.0.0.5  192.168.1.2"); url == "" {
		t.Fatal("valid secondary address removed")
	}
	if url, _ := share.StatusFor("192.168.1.20"); url != "" || share.server != nil {
		t.Fatal("old download left active")
	}
}
