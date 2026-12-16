package messages

import (
	"cmp"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"time"

	"edges/history"
)

type book struct {
	store   *history.Store
	byID    map[string]Record
	threads map[string]Post
	order   []string
	pending map[string]attempt
	clock   uint64
	unread  int
	author  string
	version uint64
}
type attempt struct {
	next    time.Time
	backoff time.Duration
}

func openBook(dir, author string) (*book, error) {
	st, err := history.Open(filepath.Join(dir, "messages.sqlite"))
	if err != nil {
		return nil, err
	}
	b := &book{store: st, author: author, byID: map[string]Record{}, threads: map[string]Post{}, pending: map[string]attempt{}}
	b.clock, err = st.Read(func(row history.Entry) error {
		var r Record
		if json.Unmarshal(row.Body, &r) != nil || r.ID != row.ID || b.check(r.Post, false) != nil {
			return errors.New("invalid history record")
		}
		b.put(r)
		return nil
	})
	if err != nil {
		st.Close()
		return nil, err
	}
	return b, nil
}
func less(a, b Record) int {
	if c := cmp.Compare(a.Clock, b.Clock); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Author, b.Author); c != 0 {
		return c
	}
	return cmp.Compare(a.ID, b.ID)
}
func (b *book) put(r Record) {
	if old, ok := b.byID[r.ID]; !ok {
		i, _ := slices.BinarySearchFunc(b.order, r, func(id string, r Record) int { return less(b.byID[id], r) })
		b.order = slices.Insert(b.order, i, r.ID)
		b.threads[r.Thread] = r.Post
	} else if !old.Read {
		b.unread--
	}
	b.byID[r.ID] = r
	if !r.Read {
		b.unread++
	}
	if r.Author == b.author && !r.Delivered {
		b.pending[r.ID] = attempt{}
	} else {
		delete(b.pending, r.ID)
	}
	b.version++
}
func (b *book) commit(clock uint64, rs ...Record) error {
	if len(rs) == 0 {
		return nil
	}
	rows := make([]history.Entry, len(rs))
	for i, r := range rs {
		body, err := json.Marshal(r)
		if err != nil {
			return err
		}
		rows[i] = history.Entry{ID: r.ID, Body: body}
	}
	if err := b.store.Commit(clock, rows); err != nil {
		return errors.New("could not save message history. Check disk space")
	}
	b.clock = clock
	for _, r := range rs {
		b.put(r)
	}
	return nil
}
func (b *book) read(thread, id string) error {
	if target, ok := b.byID[id]; !ok || target.Thread != thread {
		return errors.New("check the conversation")
	}
	var updates []Record
	for _, key := range b.order {
		r := b.byID[key]
		if r.Thread == thread && !r.Read {
			r.Read = true
			updates = append(updates, r)
		}
		if key == id {
			break
		}
	}
	return b.commit(b.clock, updates...)
}
func (b *book) receipt(a Ack) error {
	r, ok := b.byID[a.ID]
	if !ok || r.Delivered || r.Thread != a.Thread || r.Author != a.Author || a.Author != b.author {
		return nil
	}
	r.Delivered = true
	return b.commit(b.clock, r)
}
