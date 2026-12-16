package clipmedia

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type pair struct {
	t      *testing.T
	a, b   *Transfer
	q      []Frame
	asJSON bool
}

// Serialize callbacks just like the two application workers. Never re-enter
// Receive from send or let a second window queue behind the first.
func connect(t *testing.T) *pair {
	p := &pair{t: t, asJSON: true}
	send := func(f Frame, bulk bool) bool {
		if bulk != (f.Op == "data") || len(f.Data) > sliceSize || len(p.q) >= window/sliceSize {
			t.Fatal("wrong queue or frame/window size")
		}
		if p.asJSON {
			buf, err := json.Marshal(f)
			if err != nil || len(buf) > 65535 {
				t.Fatal("wire frame too large", len(buf), err)
			}
			f = Frame{}
			if err := json.Unmarshal(buf, &f); err != nil {
				t.Fatal(err)
			}
		}
		p.q = append(p.q, f)
		return true
	}
	p.a = New(filepath.Join(t.TempDir(), "cache"), send)
	p.b = New(filepath.Join(t.TempDir(), "cache"), send)
	t.Cleanup(func() { p.q = nil; p.a.Reset(); p.b.Reset() })
	return p
}

func (p *pair) pop(op string) Frame {
	p.t.Helper()
	if len(p.q) == 0 || (op != "" && p.q[0].Op != op) {
		p.t.Fatal("expected", op, "queue length", len(p.q))
	}
	f := p.q[0]
	p.q = p.q[1:]
	return f
}

func mustReceive(t *testing.T, tr *Transfer, f Frame) Item {
	t.Helper()
	out, err := tr.Receive(f)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func (p *pair) start(in Item) Frame {
	p.t.Helper()
	if err := p.a.Offer(in); err != nil {
		p.t.Fatal(err)
	}
	offer := p.pop("offer")
	if !offer.ValidOffer() || len(p.q) > 0 || len(offer.Data) != 0 {
		p.t.Fatal("expected metadata alone before approval")
	}
	mustReceive(p.t, p.b, offer)
	return offer
}

func (p *pair) run(total int64) Item {
	p.t.Helper()
	var count int64
	for {
		f := p.pop("")
		if f.Op == "pull" {
			mustReceive(p.t, p.a, f)
			continue
		}
		if f.Op != "data" {
			p.t.Fatal("unexpected operation", f.Op)
		}
		count += int64(len(f.Data))
		item := mustReceive(p.t, p.b, f)
		if done, n := p.b.Progress(); done != count || n != total {
			p.t.Fatal("wrong progress", done, n, count, total)
		}
		if len(item.Files) > 0 || item.PNG != nil {
			if count != total || len(p.q) > 0 || !p.b.Active() || !p.a.Active() {
				p.t.Fatal("premature receipt or result")
			}
			return item
		}
	}
}

func (p *pair) publish() {
	p.t.Helper()
	p.b.Finish(true)
	mustReceive(p.t, p.a, p.pop("done"))
	if p.a.Active() || p.b.Active() || len(p.q) > 0 {
		p.t.Fatal("publication left work pending")
	}
}

func inputFile(t *testing.T, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func compareFile(t *testing.T, path string, want []byte) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(b, want) {
		t.Fatal("unexpected file contents", err)
	}
}

func expectRemoved(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatal("left a partial file", err)
	}
}

func fixturePNG(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	m := image.NewNRGBA(image.Rect(0, 0, 13, 23))
	m.Pix[3] = 128
	if err := png.Encode(&buf, m); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestRoundTripAndPublish(t *testing.T) {
	p := connect(t)
	blobs := [][]byte{nil, bytes.Repeat([]byte{0, 7, 13, 255}, window/2+3), nil, bytes.Repeat([]byte("a"), window)}
	var paths []string
	for i, name := range []string{"zero.bin", "Мой проект.zip", "empty.txt", "even.dat"} {
		paths = append(paths, inputFile(t, name, blobs[i]))
	}
	var prior string
	for range 2 {
		offer := p.start(Item{Files: paths})
		if offer.Image || offer.ID == prior || offer.Total() != window*3+12 {
			t.Fatal("wrong offer")
		}
		for i, e := range offer.Entries {
			if e.Name != filepath.Base(paths[i]) {
				t.Fatal("path escaped")
			}
		}
		prior = offer.ID
		item := p.run(offer.Total())
		if item.PNG != nil || len(item.Files) != len(paths) {
			t.Fatal("wrong selection")
		}
		p.publish()
		p.b.Reset()
		for i, path := range item.Files {
			if path != filepath.Join(nativePath(p.b.root), offer.ID, filepath.Base(paths[i])) {
				t.Fatalf("wrong staging path %q", path)
			}
			compareFile(t, path, blobs[i])
		}
		paths = item.Files
		p.a, p.b = p.b, p.a
	}
}

func TestImageInMemory(t *testing.T) {
	p := connect(t)
	image := fixturePNG(t)
	for range 2 {
		offer := p.start(Item{PNG: image})
		if !offer.Image || offer.Total() != int64(len(image)) {
			t.Fatal("expected image offer")
		}
		got := p.run(offer.Total())
		if !bytes.Equal(got.PNG, image) || len(got.Files) > 0 {
			t.Fatal("invalid received image")
		}
		p.publish()
		expectRemoved(t, p.b.root)
		p.a, p.b = p.b, p.a
	}
}

func TestCancelledPublication(t *testing.T) {
	p := connect(t)
	source := inputFile(t, "empty.dat", nil)
	offer := p.start(Item{Files: []string{source}})
	got := p.run(0)
	if len(got.Files) != 1 {
		t.Fatal("zero length file not sent")
	}
	p.b.Finish(false)
	if _, err := p.a.Receive(p.pop("cancel")); err != ErrCanceled {
		t.Fatal("no cancellation", err)
	}
	expectRemoved(t, filepath.Join(p.b.root, offer.ID))
	compareFile(t, source, nil)
}

func TestBadFrameDiscardsAllParts(t *testing.T) {
	for _, mutate := range []func(*Frame){
		func(f *Frame) { f.Hash = strings.Repeat("0", 64) },
		func(f *Frame) { f.Data[0] ^= 1 },
		func(f *Frame) { f.Offset++ },
		func(f *Frame) { f.Index++ },
		func(f *Frame) { f.Data = make([]byte, sliceSize+1) },
		func(f *Frame) { f.Image = true },
	} {
		p := connect(t)
		offer := p.start(Item{Files: []string{inputFile(t, "one", nil), inputFile(t, "two", []byte("second"))}})
		mustReceive(t, p.a, p.pop("pull"))
		first := mustReceive(t, p.b, p.pop("data"))
		if len(first.Files) > 0 {
			t.Fatal("incomplete selection published")
		}
		mustReceive(t, p.a, p.pop("pull"))
		f := p.pop("data")
		mutate(&f)
		result, err := p.b.Receive(f)
		if err == nil || result.PNG != nil || len(result.Files) > 0 || p.b.Active() {
			t.Fatal("accepted bad data")
		}
		expectRemoved(t, filepath.Join(p.b.root, offer.ID))
		if _, err := p.a.Receive(p.pop("cancel")); err != ErrCanceled {
			t.Fatal(err)
		}
	}
}

func TestTransportFailureAndStaleID(t *testing.T) {
	p := connect(t)
	item := Item{PNG: fixturePNG(t)}
	reject := func(Frame, bool) bool { return false }
	if err := New("", reject).Offer(item); err != errTransport {
		t.Fatal(err)
	}
	offer := p.start(item)
	if err := p.a.Offer(item); err != errBusy {
		t.Fatal(err)
	}
	mustReceive(t, p.a, Frame{Op: "cancel", ID: newID()})
	if !p.a.Active() {
		t.Fatal("stale cancellation applied")
	}
	p.a.send = reject
	if _, err := p.a.Receive(p.pop("pull")); err != errTransport || p.a.Active() {
		t.Fatal("failed send still active")
	}
	p.b.Reset()
	if p.b.Active() {
		t.Fatal("reset still active")
	}
	if _, err := New(p.b.root, reject).Receive(offer); err != errTransport {
		t.Fatal(err)
	}
}
