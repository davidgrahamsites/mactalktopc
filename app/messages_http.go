package app

import (
	"edges/messages"
	"edges/parcels"
	"edges/platform"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
)

func (s *Session) openMessages() error {
	if s.mail == nil || s.url == "" {
		return errors.New("reopen Glidepair to use Messages")
	}
	return platform.OpenMessages(strings.Replace(s.url, "/#", "/messages.html#", 1))
}
func (s *Session) handleMessages(w http.ResponseWriter, r *http.Request) {
	if s.mail == nil {
		http.Error(w, "Messages unavailable", 503)
		return
	}
	q := r.URL.Query()
	h := s.mail.hub
	if r.Method == "GET" && r.URL.Path == "/messages" {
		v := h.Snapshot(q.Get("revision"))
		if v.Revision == q.Get("revision") {
			w.WriteHeader(204)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
		return
	}
	if r.Method != "POST" {
		http.Error(w, "wrong method", 405)
		return
	}
	var err error
	if r.URL.Path == "/attachment" {
		size, e1 := strconv.ParseInt(q.Get("size"), 10, 64)
		off, e2 := strconv.ParseInt(q.Get("offset"), 10, 64)
		if e1 != nil || e2 != nil || size < 0 || size > parcels.Max {
			http.Error(w, "invalid file size", 400)
			return
		}
		data, e := io.ReadAll(http.MaxBytesReader(w, r.Body, parcels.Block))
		if e != nil {
			http.Error(w, "invalid upload chunk", 400)
			return
		}
		err = h.Stage(q.Get("generation"), q.Get("id"), q.Get("name"), off, size, data)
	} else {
		var c messages.Command
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536)).Decode(&c) != nil {
			http.Error(w, "invalid request", 400)
			return
		}
		err = h.Action(c)
		if err == nil && c.Action == "folder" {
			err = platform.Open(s.inbox)
		}
	}
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	w.WriteHeader(204)
}
