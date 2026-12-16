package app

import (
	"crypto/rand"
	"crypto/subtle"
	"edges/desk"
	"edges/exchange"
	"edges/platform"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/http"
	"time"
)

const panelAddr = "127.0.0.1:49173"

func (s *Session) Panel(files fs.FS, launch bool) (bool, error) {
	ln, err := net.Listen("tcp4", panelAddr)
	if err != nil {
		req, _ := http.NewRequest("POST", "http://"+panelAddr+"/wake", nil)
		req.Header.Set("X-Glidepair-Wake", "open")
		c := http.Client{Timeout: time.Second}
		resp, e := c.Do(req)
		if e == nil {
			resp.Body.Close()
			if resp.StatusCode == 204 {
				return false, nil
			}
		}
		return false, err
	}
	s.enableMessages()
	var b [32]byte
	rand.Read(b[:])
	token := hex.EncodeToString(b[:])
	s.url = "http://" + panelAddr + "/#" + token
	server := &http.Server{Handler: s.routes(files, token), ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 25 * time.Second, WriteTimeout: 25 * time.Second}
	s.closePanel = server.Close
	go server.Serve(ln)
	if launch {
		if e := platform.Open(s.url); e != nil {
			return false, e
		}
	}
	return true, nil
}
func (s *Session) routes(files fs.FS, token string) http.Handler {
	assets := http.FileServer(http.FS(files))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != panelAddr {
			http.Error(w, "local only", 403)
			return
		}
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob: data:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; object-src 'none'; base-uri 'none'; form-action 'none'")
		if o := r.Header.Get("Origin"); o != "" && o != "http://"+panelAddr {
			http.Error(w, "local only", 403)
			return
		}
		if r.URL.Path == "/wake" && r.Method == "POST" && r.Header.Get("X-Glidepair-Wake") == "open" {
			go platform.Open(s.url)
			w.WriteHeader(204)
			return
		}
		switch r.URL.Path {
		case "/messages", "/attachment", "/state", "/action", "/frame", "/file", "/point":
		default:
			assets.ServeHTTP(w, r)
			return
		}
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Edge")), []byte(token)) != 1 {
			http.Error(w, "open Glidepair again", 403)
			return
		}
		if r.URL.Path == "/messages" || r.URL.Path == "/attachment" {
			s.handleMessages(w, r)
			return
		}
		if r.Method == "GET" {
			switch r.URL.Path {
			case "/state":
				h.Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(s.snapshot())
				return
			case "/frame":
				s.mu.Lock()
				b := s.frame
				s.mu.Unlock()
				if len(b) == 0 {
					w.WriteHeader(204)
					return
				}
				h.Set("Content-Type", "image/jpeg")
				w.Write(b)
				return
			}
		}
		if r.Method != "POST" {
			http.Error(w, "wrong method", 405)
			return
		}
		if err := s.post(w, r); err != nil {
			http.Error(w, err.Error(), 400)
		}
	})
}
func (s *Session) post(w http.ResponseWriter, r *http.Request) error {
	if r.URL.Path == "/file" {
		b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, exchange.Max))
		if e != nil {
			return errors.New("file must be 32 MiB or smaller")
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.offer(exchange.New("file", r.URL.Query().Get("name"), b))
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 100000))
	switch r.URL.Path {
	case "/action":
		var a Action
		if e := dec.Decode(&a); e != nil {
			return e
		}
		return s.action(a)
	case "/point":
		var e platform.Event
		if err := dec.Decode(&e); err != nil {
			return err
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if !s.view.Online || s.watch == 0 || !s.Desk.Active() || s.Desk.Mode != "local" {
			return errors.New("enable both computers before using the viewer")
		}
		s.send(message{T: "point", Input: &desk.Packet{Grant: s.Desk.Remote, E: e}, Share: s.watch})
		return nil
	}
	return errors.New("unknown request")
}
