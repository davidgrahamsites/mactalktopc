package clipmedia

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRejectInvalidMetadata(t *testing.T) {
	base := Frame{ID: newID(), Op: "offer", Entries: []Entry{{"a", MaxBytes}, {"b", 0}}}
	if !base.ValidOffer() {
		t.Fatal("8 GiB should fit")
	}
	for _, entries := range [][]Entry{
		nil, {{"a", -1}}, {{"a", MaxBytes}, {"b", 1}}, {{"a", 1<<63 - 1}}, {{"A.jpg", 1}, {"a.jpg", 2}}, make([]Entry, MaxFiles+1),
	} {
		f := base
		f.Entries = entries
		if f.ValidOffer() {
			t.Fatal("accepted invalid entries")
		}
	}
	for _, bad := range []string{"", "../x", "/x", "a/b", "C:\\x", "nUL.txt", "COM¹.txt", "Lpt0", "CONIN$", "con .txt", "a:b", "a.", ".hidden", "a\n", "b\u202ec", "x\\foo", "\\\\server\\share", ".."} {
		f := base
		f.Entries = []Entry{{bad, 1}}
		if f.ValidOffer() {
			t.Fatal("accepted", bad)
		}
	}
	for _, id := range []string{"foo", "../" + strings.Repeat("a", 29), strings.Repeat("g", 32)} {
		f := base
		f.ID = id
		if f.ValidOffer() {
			t.Fatal("bad ID accepted")
		}
	}
	for _, bad := range [][]Entry{{{"image.png", MaxPNG + 1}}, {{"image.png", 0}}, {{"wrong", 1}}, {{"image.png", 1}, {"b", 1}}} {
		f := base
		f.Image = true
		f.Entries = bad
		if f.ValidOffer() {
			t.Fatal("bad image offer accepted")
		}
	}
}

func TestInvalidPNG(t *testing.T) {
	p := connect(t)
	big := fixturePNG(t)
	binary.BigEndian.PutUint32(big[16:], MaxPixels+1)
	binary.BigEndian.PutUint32(big[29:], crc32.ChecksumIEEE(big[12:29]))
	partial := fixturePNG(t)
	bad := fixturePNG(t)
	bad[len(bad)-1] ^= 1
	for _, img := range [][]byte{big, partial[:len(partial)-12], bad, []byte("x")} {
		if err := p.a.Offer(Item{PNG: img}); err != errPNG {
			t.Fatal("bad image accepted")
		}
		offer := Frame{ID: newID(), Op: "offer", Image: true, Entries: []Entry{{"image.png", int64(len(img))}}}
		mustReceive(t, p.b, offer)
		p.pop("pull")
		h := sha256.Sum256(img)
		out, err := p.b.Receive(Frame{ID: offer.ID, Op: "data", Data: img, Hash: hex.EncodeToString(h[:])})
		if out.PNG != nil || err != errPNG {
			t.Fatal("peer supplied invalid PNG", err)
		}
		p.pop("cancel")
	}
}

func TestSourceValidation(t *testing.T) {
	p := connect(t)
	path := inputFile(t, "example", []byte("ready"))
	for _, paths := range [][]string{nil, {path, path}, {"relative.bin"}, {path + "/../example"}, {"//host/share/file"}, {filepath.Dir(path)}, {path + ".missing"}} {
		err := p.a.Offer(Item{Files: paths})
		if err == nil || strings.Contains(err.Error(), "example") {
			t.Fatal("invalid source or path leak", err)
		}
	}
	if err := p.a.Offer(Item{Files: []string{path}, PNG: fixturePNG(t)}); err != errPNG {
		t.Fatal("mixed selection accepted")
	}
	if len(p.q) != 0 {
		t.Fatal("invalid source reached network")
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(path, link); err != nil {
		t.Skip(err)
	}
	parent := filepath.Join(t.TempDir(), "folder")
	if err := os.Symlink(filepath.Dir(path), parent); err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{link, filepath.Join(parent, "example")} {
		if err := p.a.Offer(Item{Files: []string{src}}); err == nil {
			t.Fatal("followed link")
		}
	}
	p.b.root = parent
	if err := p.a.Offer(Item{Files: []string{path}}); err != nil {
		t.Fatal(err)
	}
	f := p.pop("offer")
	if _, err := p.b.Receive(f); err != errDisk {
		t.Fatal("accepted unsafe cache")
	}
	expectRemoved(t, filepath.Join(filepath.Dir(path), f.ID))
}

func TestSourceChanged(t *testing.T) {
	for _, during := range []bool{false, true} {
		p := connect(t)
		path := inputFile(t, "version", make([]byte, window+9))
		offer := p.start(Item{Files: []string{path}})
		if during {
			mustReceive(t, p.a, p.pop("pull"))
			for range window / sliceSize {
				mustReceive(t, p.b, p.pop("data"))
			}
		}
		if err := os.WriteFile(path, []byte("new content"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := p.a.Receive(p.pop("pull")); err != errChanged {
			t.Fatal("sent changed file", err)
		}
		if _, err := p.b.Receive(p.pop("cancel")); err != ErrCanceled {
			t.Fatal("failed to cancel")
		}
		expectRemoved(t, filepath.Join(p.b.root, offer.ID))
		compareFile(t, path, []byte("new content"))
	}
}

func TestNeverOverwrite(t *testing.T) {
	for _, beforeOffer := range []bool{false, true} {
		p := connect(t)
		if err := p.a.Offer(Item{Files: []string{inputFile(t, "taken", []byte("new"))}}); err != nil {
			t.Fatal(err)
		}
		f := p.pop("offer")
		dir := filepath.Join(p.b.root, f.ID)
		if beforeOffer {
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
		} else {
			mustReceive(t, p.b, f)
			mustReceive(t, p.a, p.pop("pull"))
			f = p.pop("data")
		}
		path := filepath.Join(dir, "taken")
		if err := os.WriteFile(path, []byte("old"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := p.b.Receive(f); err != errDisk {
			t.Fatal("overwrote destination", err)
		}
		p.b.Reset()
		compareFile(t, path, []byte("old"))
	}
}

func TestLargeStream(t *testing.T) {
	if os.Getenv("GLIDEPAIR_LARGE_TEST") != "1" {
		t.Skip("set GLIDEPAIR_LARGE_TEST=1 to write a 1 GiB test copy")
	}
	p := connect(t)
	p.asJSON = false
	path := inputFile(t, "archive.zip", []byte("sample"))
	const size = 1<<30 + 1
	if err := os.Truncate(path, size); err != nil {
		t.Fatal(err)
	}
	offer := p.start(Item{Files: []string{path}})
	got := p.run(offer.Total())
	p.publish()
	sum := func(path string) []byte {
		in, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer in.Close()
		h := sha256.New()
		if n, err := io.Copy(h, in); err != nil || n != size {
			t.Fatal("invalid size", n, err)
		}
		return h.Sum(nil)
	}
	if !bytes.Equal(sum(path), sum(got.Files[0])) {
		t.Fatal("large copy mismatch")
	}
}

func TestOfferIsSnapshot(t *testing.T) {
	p := connect(t)
	path := inputFile(t, "report", []byte("kept"))
	offer := p.start(Item{Files: []string{path}})
	offer.Entries[0].Name = "../redirect"
	item := p.run(4)
	p.publish()
	if len(item.Files) != 1 || filepath.Base(item.Files[0]) != "report" {
		t.Fatal("mutable offer changed destination")
	}
	expectRemoved(t, filepath.Join(p.b.root, "redirect"))
}

func TestSourceReplacementSameSize(t *testing.T) {
	p := connect(t)
	path := inputFile(t, "report", []byte("kept"))
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	p.start(Item{Files: []string{path}})
	if err := os.Rename(path, path+".original"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("fake"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, st.ModTime(), st.ModTime()); err != nil {
		t.Fatal(err)
	}
	if _, err := p.a.Receive(p.pop("pull")); err != errChanged {
		t.Fatal("sent replacement", err)
	}
	p.pop("cancel")
}

func TestMaximumSelection(t *testing.T) {
	p := connect(t)
	dir := t.TempDir()
	var paths []string
	for i := range MaxFiles {
		name := string(rune('亐'+i)) + strings.Repeat("a", 150) + ".png"
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	p.start(Item{Files: paths})
	got := p.run(0)
	p.publish()
	if len(got.Files) != MaxFiles {
		t.Fatal("incomplete file selection")
	}
}
