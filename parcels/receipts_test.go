package parcels

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Receipt handlers enqueue synchronously. Fail at the missing step.
func nextNotice(t *testing.T, p *pair) event {
	t.Helper()
	select {
	case e := <-p.frames:
		return e
	default:
		t.Fatal("missing transfer notice")
		return event{}
	}
}

func TestEarlyCancelBypassesCapacity(t *testing.T) {
	p := newPair(t, slice)
	for i := 1; i < maxLive; i++ {
		check(t, p.recv.Add(fmt.Sprintf("%032x", i), p.offer, "", nil))
	}
	id := ticket()
	if err := p.recv.Add(id, p.offer, "", nil); !errors.Is(err, ErrFull) {
		t.Fatal(err)
	}
	check(t, p.recv.AddCanceled(id, p.offer))
	check(t, p.recv.AddCanceled(id, p.offer))
	other := p.offer
	other.Name = "new"
	if p.recv.AddCanceled(id, other) == nil || p.send.AddCanceled(testID, p.offer) == nil {
		t.Fatal("accepted conflicting offer")
	}
	if p.recv.Status(id).State != "canceled" {
		t.Fatal("missing cancel")
	}
	check(t, p.recv.Rollback(id))
	check(t, p.recv.AddCanceled(id, p.offer))
	p.open(t)
	check(t, p.recv.Reconcile(func(key string) bool { return key != id }))
	if p.recv.Status(id).State != "" {
		t.Fatal("orphan canceled post")
	}
	check(t, p.recv.AddCanceled(testID, p.offer))
	check(t, p.recv.Add(id, p.offer, "", nil))
	if p.recv.Status(testID).State != "canceled" {
		t.Fatal("existing offer still live")
	}
	if _, err := os.Stat(p.inbox); !os.IsNotExist(err) {
		t.Fatal("opened an unaccepted file")
	}
}

func TestReceiptRotation(t *testing.T) {
	p := newPair(t, slice)
	for i := 0; i < 3*maxLive; i++ {
		check(t, p.recv.AddCanceled(ticket(), p.offer))
	}
	p.open(t)
	p.connect()
	seen := map[string]bool{}
	for i := 0; i < 3; i++ {
		if i != 0 {
			p.recv.RetryReceipts()
		}
		if len(p.frames) != maxLive {
			t.Fatal("unbounded or stalled retries", len(p.frames))
		}
		for len(p.frames) > 0 {
			e := nextNotice(t, p)
			if seen[e.ID] || e.Op != "canceled" {
				t.Fatal("retry order", e)
			}
			seen[e.ID] = true
		}
	}
}

func TestLostReceiptOnLiveLink(t *testing.T) {
	p := newPair(t, 0)
	p.connect()
	check(t, p.recv.Action(testID, "decline"))
	nextNotice(t, p)
	p.recv.RetryReceipts()
	p.deliver(nextNotice(t, p))
	nextNotice(t, p)
	p.recv.RetryReceipts()
	p.deliver(nextNotice(t, p))
	p.deliver(nextNotice(t, p))
	p.recv.RetryReceipts()
	if len(p.frames) != 0 || p.send.Status(testID).State != "declined" {
		t.Fatal("did not converge")
	}
}

// Redirect only the private journal to a non-directory while no file I/O is
// active. This simulates a write failure even when the test has admin rights.
func interruptJournal(t *testing.T, m *Manager) func() {
	bad := filepath.Join(t.TempDir(), "unavailable")
	check(t, os.WriteFile(bad, nil, 0600))
	m.mu.Lock()
	original := m.dir
	m.dir = bad
	m.mu.Unlock()
	return func() { m.mu.Lock(); m.dir = original; m.mu.Unlock() }
}

func expectWriteError(t *testing.T, m *Manager) {
	t.Helper()
	if s := m.Status(testID); s.State != "error" || s.Error == "" {
		t.Fatal("silent journal failure", s)
	}
}

func TestInterruptedReceiptWrites(t *testing.T) {
	p := newPair(t, slice)
	p.connect()
	check(t, p.send.Action(testID, "cancel"))
	cancel := nextNotice(t, p)
	restore := interruptJournal(t, p.recv)
	p.deliver(cancel)
	expectWriteError(t, p.recv)
	if len(p.frames) != 0 {
		t.Fatal("replied before durable cancellation")
	}
	restore()
	p.deliver(cancel)
	status := nextNotice(t, p)
	if status.Op != "canceled" {
		t.Fatal(status)
	}
	restore = interruptJournal(t, p.send)
	p.deliver(status)
	expectWriteError(t, p.send)
	if len(p.frames) != 0 {
		t.Fatal("replied before durable status")
	}
	restore()
	p.deliver(status)
	receipt := nextNotice(t, p)
	if receipt.Op != "receipt" {
		t.Fatal(receipt)
	}
	restore = interruptJournal(t, p.recv)
	p.deliver(receipt)
	expectWriteError(t, p.recv)
	restore()
	p.recv.RetryReceipts()
	if len(p.frames) != 0 || p.recv.Status(testID).State != "canceled" {
		t.Fatal("receipt still pending")
	}
	p.open(t)
	p.connect()
	if len(p.frames) != 0 {
		t.Fatal("replayed acknowledged terminal state")
	}
}

func TestPublishedFileWinsOverDelayedCancel(t *testing.T) {
	p := newPair(t, 0)
	check(t, p.recv.Action(testID, "save"))
	r := p.recv.items[testID]
	check(t, p.recv.reserve(r))
	next := *r
	next.Target = p.offer.Name
	check(t, p.recv.commit(r, next))
	dest := filepath.Join(p.inbox, r.Target)
	check(t, os.Link(p.recv.part(r), dest))
	restore := interruptJournal(t, p.recv)
	if err := p.recv.AddCanceled(testID, p.offer); !errors.Is(err, journalErr) {
		t.Fatal(err)
	}
	expectWriteError(t, p.recv)
	restore()
	p.connect()
	p.complete(t)
	check(t, p.recv.AddCanceled(testID, p.offer))
	if _, err := os.Stat(dest); err != nil || p.recv.Status(testID).State != "saved" {
		t.Fatal("cancel removed saved file")
	}
	p.open(t)
	if p.recv.Status(testID).State != "saved" {
		t.Fatal("final receipt did not survive restart")
	}
}

func TestEarlyCancelStopsActiveTransfer(t *testing.T) {
	p := newPair(t, Block)
	p.connect()
	check(t, p.recv.Action(testID, "save"))
	data := p.until(t, func(e event) bool { return e.Op == "data" })
	check(t, p.recv.AddCanceled(testID, p.offer))
	p.deliver(data)
	if s := p.recv.Status(testID); s.State != "canceled" || s.Done != 0 {
		t.Fatal(s)
	}
	parts, err := os.ReadDir(p.recv.partDir())
	check(t, err)
	if len(parts) != 0 {
		t.Fatal("canceled transfer retained partial")
	}
}
