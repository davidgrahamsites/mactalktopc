package parcels

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const testID = "0123456789abcdef0123456789abcdef"

type event struct {
	Frame
	toSender bool
}

type pair struct {
	send, recv  *Manager
	frames      chan event
	a, b, inbox string
	offer       Offer
	hashes      []string
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func newPair(t *testing.T, size int64) *pair {
	t.Helper()
	p := &pair{a: t.TempDir(), b: t.TempDir(), inbox: filepath.Join(t.TempDir(), "Inbox")}
	p.open(t)
	t.Cleanup(func() { p.send.Close(); p.recv.Close() })
	path := p.send.source(testID)
	f, err := os.Create(path)
	check(t, err)
	check(t, f.Truncate(size))
	check(t, f.Close())
	h := sha256.New()
	b := make([]byte, min(Block, size))
	full := digest(b)
	for left := size; left > 0; {
		piece := b[:min(left, Block)]
		h.Write(piece)
		if len(piece) != len(b) {
			full = digest(piece)
		}
		p.hashes = append(p.hashes, full)
		left -= int64(len(piece))
	}
	p.offer = Offer{Name: "Family video.mov", Size: size, Hash: hex.EncodeToString(h.Sum(nil))}
	check(t, p.send.Add(testID, p.offer, path, p.hashes))
	check(t, p.recv.Add(testID, p.offer, "", nil))
	return p
}

func (p *pair) open(t *testing.T) {
	if p.send != nil {
		p.send.Close()
		p.recv.Close()
	}
	p.frames = make(chan event, 96)
	var err error
	p.send, err = Open(p.a, p.inbox, func(f Frame, bulk bool) bool {
		if (f.Op == "data") != bulk || len(f.Data) > slice {
			t.Error("bad frame priority or size")
		}
		p.frames <- event{f, false}
		return true
	})
	check(t, err)
	p.recv, err = Open(p.b, p.inbox, func(f Frame, bulk bool) bool {
		if bulk {
			t.Error("bulk request")
		}
		p.frames <- event{f, true}
		return true
	})
	check(t, err)
}

func (p *pair) connect() { p.send.Online(true); p.recv.Online(true) }
func (p *pair) deliver(e event) {
	if e.toSender {
		p.send.Receive(e.Frame)
	} else {
		p.recv.Receive(e.Frame)
	}
}
func (p *pair) until(t *testing.T, stop func(event) bool) event {
	t.Helper()
	timer := time.NewTimer(3 * time.Minute)
	defer timer.Stop()
	for {
		select {
		case e := <-p.frames:
			if stop(e) {
				return e
			}
			p.deliver(e)
		case <-timer.C:
			t.Fatalf("no frame. Sender %+v, receiver %+v", p.send.Status(testID), p.recv.Status(testID))
		}
	}
}

func (p *pair) complete(t *testing.T) {
	t.Helper()
	e := p.until(t, func(e event) bool {
		return e.Op == "receipt" || e.Op == "failed" || (e.Op == "hold" && p.recv.Status(testID).State == "error")
	})
	if e.Op != "receipt" {
		t.Fatal(e.Op, p.recv.Status(testID))
	}
	p.deliver(e)
	for _, m := range []*Manager{p.send, p.recv} {
		if s := m.Status(testID); s.State != "saved" || s.Done != p.offer.Size {
			t.Fatal(s)
		}
	}
	if _, err := os.Stat(p.send.source(testID)); !os.IsNotExist(err) {
		t.Fatal("staged file retained")
	}
}

func TestConsentCollisionAndLostReceipt(t *testing.T) {
	p := newPair(t, Block+slice+7)
	check(t, os.MkdirAll(p.inbox, 0700))
	dst := filepath.Join(p.inbox, p.offer.Name)
	check(t, os.WriteFile(dst, []byte("existing"), 0600))
	p.connect()
	if len(p.frames) != 0 {
		t.Fatal("sent before Save")
	}
	p.recv.Receive(Frame{ID: testID, Op: "data", Data: []byte("bad")})
	if _, err := os.Stat(p.recv.partDir()); !os.IsNotExist(err) {
		t.Fatal("created partial before Save")
	}
	check(t, p.recv.Action(testID, "save"))
	check(t, p.recv.Action(testID, "save"))
	p.until(t, func(e event) bool { return e.Op == "saved" }) // lose the final receipt
	p.open(t)
	p.connect()
	p.complete(t)
	check(t, p.recv.Add(testID, p.offer, "", nil))
	check(t, p.send.Add(testID, p.offer, p.send.source(testID), nil))
	b, err := os.ReadFile(dst)
	check(t, err)
	if string(b) != "existing" {
		t.Fatal("overwritten")
	}
	b, err = os.ReadFile(filepath.Join(p.inbox, "(1) "+p.offer.Name))
	check(t, err)
	if digest(b) != p.offer.Hash {
		t.Fatal("wrong received data")
	}
	entries, err := os.ReadDir(p.inbox)
	check(t, err)
	if len(entries) != 3 {
		t.Fatal("extra publication", entries)
	}
}

func TestEmptyFile(t *testing.T) {
	p := newPair(t, 0)
	check(t, p.recv.Action(testID, "save")) // offline
	if p.recv.Status(testID).State != "queued" {
		t.Fatal("consent lost")
	}
	p.connect()
	p.complete(t)
}

func TestPauseCancelAndLateFrames(t *testing.T) {
	p := newPair(t, 2*Block)
	p.connect()
	check(t, p.recv.Action(testID, "save"))
	lost := p.until(t, func(e event) bool { return e.Op == "data" && e.Offset == Block+slice })
	check(t, p.recv.Action(testID, "pause"))
	p.deliver(lost)
	if s := p.recv.Status(testID); s.State != "paused" || s.Done != Block {
		t.Fatal(s)
	}
	p.open(t)
	p.connect()
	if len(p.frames) != 0 {
		t.Fatal("resumed without permission")
	}
	check(t, p.recv.Action(testID, "resume"))
	first := p.until(t, func(e event) bool { return e.Op == "pull" })
	if first.Offset != Block || first.Ticket == lost.Ticket {
		t.Fatal("stale or incorrect request")
	}
	p.deliver(lost)
	p.deliver(first)
	check(t, p.recv.Action(testID, "cancel"))
	p.deliver(p.until(t, func(e event) bool { return e.Op == "receipt" }))
	if p.send.Status(testID).State != "canceled" {
		t.Fatal("sender state")
	}
	parts, err := os.ReadDir(p.recv.partDir())
	check(t, err)
	if len(parts) > 0 {
		t.Fatal("partial retained")
	}
	if _, err := os.Stat(filepath.Join(p.inbox, p.offer.Name)); !os.IsNotExist(err) {
		t.Fatal("published after Cancel")
	}
}

func TestOfferLimits(t *testing.T) {
	a := Offer{Name: "clip.mp4", Size: Max, Hash: strings.Repeat("f", 64)}
	if !a.Valid() {
		t.Fatal("8 GiB")
	}
	a.Size++
	if a.Valid() {
		t.Fatal("exceeded limit")
	}
	a.Size = 1
	for _, name := range []string{"../x", "a:b", "NUL.jpg", "COM².exe", "a\\b", "aux .txt", "a\u202egpj.exe"} {
		a.Name = name
		if a.Valid() {
			t.Fatal(name)
		}
	}
}

func TestChangedStagingAndCorruptBytes(t *testing.T) {
	p := newPair(t, slice)
	p.connect()
	path := p.send.source(testID)
	check(t, os.WriteFile(path, make([]byte, 1), 0600))
	check(t, p.recv.Action(testID, "save"))
	p.deliver(p.until(t, func(e event) bool { return e.Op == "failed" }))
	if p.recv.Status(testID).State != "error" {
		t.Fatal("changed source accepted")
	}
	check(t, os.WriteFile(path, make([]byte, slice), 0600))
	check(t, p.recv.Action(testID, "retry"))
	e := p.until(t, func(e event) bool { return e.Op == "data" })
	e.Data[0]++
	p.deliver(e)
	if p.recv.Status(testID).State != "error" {
		t.Fatal("corrupt transfer published")
	}
	check(t, p.recv.Action(testID, "retry"))
	p.complete(t)
}

func TestRejectedOffer(t *testing.T) {
	p := newPair(t, slice)
	p.connect()
	check(t, p.recv.Action(testID, "decline"))
	p.deliver(p.until(t, func(e event) bool { return e.Op == "receipt" }))
	if p.send.Status(testID).State != "declined" {
		t.Fatal("no rejection")
	}
	if _, err := os.Stat(p.inbox); !os.IsNotExist(err) {
		t.Fatal("received before Save")
	}
	if _, err := os.Stat(p.send.source(testID)); !os.IsNotExist(err) {
		t.Fatal("staged copy retained")
	}
}

func TestSenderCancelCrossesSave(t *testing.T) {
	p := newPair(t, slice)
	p.connect()
	check(t, p.recv.Action(testID, "save"))
	saved := p.until(t, func(e event) bool { return e.Op == "saved" })
	check(t, p.send.Action(testID, "cancel"))
	p.deliver(saved)
	p.complete(t)
}

func TestInvalidPrefixAndRecovery(t *testing.T) {
	p := newPair(t, 2*Block)
	p.connect()
	check(t, p.recv.Action(testID, "save"))
	p.until(t, func(e event) bool { return e.Op == "pull" && e.Offset == Block })
	p.recv.Online(false)
	path := p.recv.part(p.recv.items[testID])
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	check(t, err)
	_, err = f.Write([]byte{1})
	check(t, err)
	check(t, f.Close())
	p.open(t)
	p.connect()
	p.until(t, func(e event) bool { return e.Op == "hold" })
	if p.recv.Status(testID).State != "error" {
		t.Fatal("accepted damaged prefix")
	}
	check(t, p.recv.Action(testID, "retry"))
	p.complete(t)
}

func TestForgetPreservesFiles(t *testing.T) {
	p := newPair(t, slice)
	p.connect()
	check(t, p.recv.Action(testID, "save"))
	p.until(t, func(e event) bool { return e.Op == "pull" })
	dst := filepath.Join(p.inbox, p.offer.Name)
	check(t, os.WriteFile(dst, []byte("original"), 0600))
	p.send.Forget()
	p.recv.Forget()
	b, err := os.ReadFile(dst)
	check(t, err)
	if string(b) != "original" {
		t.Fatal("existing file changed")
	}
	parts, err := os.ReadDir(p.recv.partDir())
	check(t, err)
	if len(parts) != 0 {
		t.Fatal("partial retained")
	}
	if _, err := os.Stat(p.send.source(testID)); !os.IsNotExist(err) {
		t.Fatal("staged copy retained")
	}
}

func TestInterruptedPublication(t *testing.T) {
	for _, linked := range []bool{false, true} {
		p := newPair(t, 0)
		r := p.recv.items[testID]
		check(t, p.recv.Action(testID, "save"))
		check(t, p.recv.reserve(r))
		next := *r
		next.Target = r.Offer.Name
		check(t, p.recv.commit(r, next))
		if linked {
			check(t, os.Link(p.recv.part(r), filepath.Join(p.inbox, next.Target)))
		}
		p.open(t)
		p.connect()
		if !linked {
			if s := p.recv.Status(testID); s.State != "error" || !strings.Contains(s.Error, "destination") {
				t.Fatal(s)
			}
			check(t, p.recv.Action(testID, "retry"))
		}
		p.complete(t)
	}
}

func TestRollbackAndReconcile(t *testing.T) {
	p := newPair(t, 23)
	path := p.send.source(testID)
	check(t, p.send.Rollback(testID))
	check(t, p.send.Rollback(testID))
	check(t, p.send.Add(testID, p.offer, path, p.hashes))
	p.open(t)
	check(t, p.send.Reconcile(func(id string) bool { return false }))
	check(t, p.recv.Reconcile(func(id string) bool { return id == testID }))
	if p.send.Status(testID).State != "" || p.recv.Status(testID).State != "offered" {
		t.Fatal("reconciliation")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("staging path removed")
	}
	p.open(t)
	check(t, p.send.Add(testID, p.offer, path, p.hashes))
	check(t, p.recv.Action(testID, "save"))
	if p.recv.Rollback(testID) == nil {
		t.Fatal("dropped consent")
	}
	p.connect()
	p.complete(t)
}
