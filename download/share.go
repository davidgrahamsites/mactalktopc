// Package download provides a short-lived, read-only Windows binary download.
package download

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"sync"
	"time"
)

const lifetime = 2 * time.Hour
const port = "8787"

type Share struct {
	mu           sync.Mutex
	path, digest string
	server       *http.Server
	timer        *time.Timer
	url          string
}

func New(path, digest string) *Share {
	if len(digest) != 64 {
		return nil
	}
	if _, err := hex.DecodeString(digest); err != nil {
		return nil
	}
	return &Share{path: path, digest: digest}
}

func (s *Share) Status() (string, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.url, s.digest
}

func (s *Share) verified() ([]byte, error) {
	f, err := os.Open(s.path)
	if err != nil {
		return nil, errors.New("keep Glidepair.exe next to Glidepair.app and try again")
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > 64<<20 {
		return nil, errors.New("invalid Windows package")
	}
	data, err := io.ReadAll(io.LimitReader(f, 64<<20+1))
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != s.digest {
		return nil, errors.New("Glidepair.exe does not match this Mac release")
	}
	return data, nil
}

// Start is idempotent. Each listener is restricted to one private interface.
func (s *Share) Start(lan *net.IPNet) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.server != nil {
		return nil
	}
	if lan == nil || lan.IP.To4() == nil || !lan.IP.IsPrivate() || len(lan.Mask) != 4 {
		return errors.New("connect the Mac to a private Wi-Fi or Ethernet network first")
	}
	data, err := s.verified()
	if err != nil {
		return err
	}
	host := net.JoinHostPort(lan.IP.String(), port)
	ln, err := net.Listen("tcp4", host)
	if err != nil {
		return errors.New("could not start the download on port " + port)
	}
	srv := &http.Server{Handler: handler(host, lan, data, s.digest), ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 2 * time.Minute, IdleTimeout: 12 * time.Second, MaxHeaderBytes: 8192}
	s.server = srv
	s.url = "http://" + host + "/"
	s.timer = time.AfterFunc(lifetime, func() { s.close(srv) })
	go func() { _ = srv.Serve(ln); s.close(srv) }()
	return nil
}

func (s *Share) Stop() { s.close(nil) }
func (s *Share) close(expected *http.Server) {
	s.mu.Lock()
	srv := s.server
	if srv == nil || (expected != nil && srv != expected) {
		s.mu.Unlock()
		return
	}
	s.server = nil
	s.timer.Stop()
	s.url = ""
	s.mu.Unlock()
	_ = srv.Close()
}

// No filesystem routing, command endpoints or panel credentials.
func handler(host string, lan *net.IPNet, data []byte, digest string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sender, _, err := net.SplitHostPort(r.RemoteAddr)
		ip := net.ParseIP(sender)
		if err != nil || !ip.IsPrivate() || !lan.Contains(ip) || r.Host != host {
			http.Error(w, "private network only", 403)
			return
		}
		if r.URL.Path != "/" && r.URL.Path != "/Glidepair.exe" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "read only", 405)
			return
		}
		h := w.Header()
		h.Set("Content-Type", "application/octet-stream")
		h.Set("Content-Disposition", "attachment; filename=\"Glidepair.exe\"")
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("ETag", "\""+digest+"\"")
		http.ServeContent(w, r, "Glidepair.exe", time.Time{}, bytes.NewReader(data))
	})
}
