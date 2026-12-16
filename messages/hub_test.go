package messages

import (
	"edges/parcels"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func rep(s string) string { return strings.Repeat(s, 32) }
func makeHub(t *testing.T, mac bool) *Hub {
	h := New(t.TempDir(), t.TempDir(), mac)
	if err := h.Open(rep("c")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close(false) })
	return h
}
func TestLostReceipt(t *testing.T) {
	a, b := makeHub(t, true), makeHub(t, false)
	gen := a.gen
	var post, receipt Frame
	send := func(f Frame, _ bool) bool { post = f; return true }
	ack := func(f Frame, _ bool) bool { receipt = f; return true }
	if a.Online(gen, send) != nil || b.Online(gen, ack) != nil {
		t.Fatal("start")
	}
	cmd := Command{Action: "send", ID: rep("1"), Thread: rep("2"), Title: "Link", Text: "https://example.com/?a=1#b", Generation: gen}
	if a.Action(cmd) != nil || post.Post == nil || b.Receive(post) != nil || receipt.Ack == nil {
		t.Fatal("delivery")
	}
	original := *post.Post
	// The receiver has committed. Lose its receipt and restart it.
	b.Close(false)
	if b.Online(gen, ack) != nil {
		t.Fatal("restore")
	}
	wrong := *receipt.Ack
	wrong.Thread = rep("3")
	if a.Receive(Frame{Generation: gen, Ack: &wrong}) != nil || a.Snapshot("").Posts[0].Delivered {
		t.Fatal("wrong receipt accepted")
	}
	post = Frame{}
	a.flush(time.Now().Add(time.Minute))
	if post.Post == nil || *post.Post != original || b.Receive(post) != nil {
		t.Fatal("not replayed")
	}
	if v := b.Snapshot(""); len(v.Posts) != 1 || v.Unread != 1 {
		t.Fatal("duplicate receipt or read state")
	}
	if err := a.Receive(receipt); err != nil || !a.Snapshot("").Posts[0].Delivered {
		t.Fatal("no delivery status")
	}
	changed := *post.Post
	changed.Text = "unrelated"
	if b.Receive(Frame{Generation: gen, Post: &changed}) == nil {
		t.Fatal("reused ID")
	}
}
func TestMissingJournalPreservesSource(t *testing.T) {
	h := makeHub(t, true)
	id, gen := rep("1"), h.gen
	dir := h.dir
	if err := h.Stage(gen, id, "clip.mov", 0, 4, []byte("clip")); err != nil {
		t.Fatal(err)
	}
	cmd := Command{Action: "send", ID: id, Thread: rep("2"), Title: "Clip", Attach: true, Generation: gen}
	if h.Action(cmd) != nil || h.Action(cmd) != nil {
		t.Fatal("failed retry")
	}
	h.Close(false)
	if err := os.Remove(filepath.Join(dir, id+".parcel")); err != nil {
		t.Fatal(err)
	}
	if err := h.Open(gen); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, id+".source")); err != nil || string(got) != "clip" {
		t.Fatal("deleted source")
	}
	if h.Snapshot("").Posts[0].Status.State != "unavailable" {
		t.Fatal("missing recovery warning")
	}
}
func TestCanceledBeforeFirstDelivery(t *testing.T) {
	h, r := makeHub(t, true), makeHub(t, false)
	id, gen := rep("4"), h.gen
	if err := h.Stage(gen, id, "video.mov", 0, 0, nil); err != nil {
		t.Fatal(err)
	}
	cmd := Command{Action: "send", ID: id, Thread: rep("2"), Title: "Clip", Attach: true, Generation: gen}
	if h.Action(cmd) != nil {
		t.Fatal("start")
	}
	cmd.Action = "cancel"
	if h.Action(cmd) != nil {
		t.Fatal("cancel")
	}
	var post Frame
	if h.Online(gen, func(f Frame, _ bool) bool {
		if f.Post != nil {
			post = f
		}
		return true
	}) != nil || !post.Canceled {
		t.Fatal("cancel lost")
	}
	if r.Online(gen, func(Frame, bool) bool { return true }) != nil || r.Receive(post) != nil {
		t.Fatal("canceled card")
	}
	if v := r.Snapshot(""); len(v.Posts) != 1 || v.Posts[0].Status.State != "canceled" {
		t.Fatal("stale offer")
	}
}
func TestDeclineAndSaveGateBoundary(t *testing.T) {
	h := makeHub(t, true)
	var n int
	if h.Online(h.gen, func(f Frame, bulk bool) bool {
		if bulk {
			n++
		}
		return true
	}) != nil {
		t.Fatal("start")
	}
	for i, size := range []int64{999999999, 1000000000, 1000000001, 8 << 30, 8<<30 + 1} {
		id := rep(string(rune('1' + i)))
		p := Post{ID: id, Creator: "Windows", Author: "Windows", Thread: rep("f"), Title: "Archive", Clock: uint64(i + 1), At: 1000, File: &parcels.Offer{Size: size, Name: "video.mov", Hash: strings.Repeat("0", 64)}}
		err := h.Receive(Frame{Generation: h.gen, Post: &p})
		if size > parcels.Max {
			if err == nil {
				t.Fatal("accepted oversized")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Action(Command{Generation: h.gen, Action: "decline", ID: id}) != nil {
			t.Fatal("decline")
		}
	}
	if n != 0 {
		t.Fatal("unexpected data")
	}
	if files, _ := os.ReadDir(h.inbox); len(files) > 0 {
		t.Fatal("wrote before Save")
	}
}
