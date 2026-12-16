package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"edges/platform"
)

type mediaBoard struct {
	fakeBoard
	*clipboard
	s     *Session
	item  platform.ClipboardItem
	reads int
}

func boardFor(t *testing.T, s *Session) *mediaBoard {
	t.Helper()
	b := &mediaBoard{s: s}
	b.clipboard = b.adapter()
	b.media = newMediaWorker(s, filepath.Join(t.TempDir(), "Clipboard"))
	b.readMedia = func(n int64) (platform.ClipboardItem, bool) {
		b.reads++
		return b.item, b.fakeBoard.version == n && !b.tagged && (len(b.item.PNG) > 0 || len(b.item.Files) > 0)
	}
	b.writeMedia = func(v platform.ClipboardItem, n int64) bool {
		if n != b.fakeBoard.version || b.locked {
			return false
		}
		b.item = v
		b.copy("")
		b.tagged = true
		b.writes++
		return true
	}
	s.sample(b.clipboard)
	return b
}

func (b *mediaBoard) change(v platform.ClipboardItem) {
	b.item = v
	b.copy("alternate text")
	b.s.sample(b.clipboard)
}
func (b *mediaBoard) next(t *testing.T) {
	t.Helper()
	select {
	case p := <-b.s.mediaIn:
		b.media.receive(b.clipboard, p)
	case e := <-b.s.copies:
		b.s.applyCopy(b.clipboard, e)
	case <-time.After(2 * time.Second):
		t.Fatal("no clipboard event", b.s.snapshot().MediaStatus)
	}
}
func grantMedia(t *testing.T, a, b *Session) {
	t.Helper()
	bothGrant(t, a, b)
	for _, s := range []*Session{a, b} {
		must(t, s, "clipboard-media", "on")
	}
	for _, s := range []*Session{a, b} {
		until(t, s, func() bool { return s.mediaAllowed(s.clipTicket()) })
	}
}

func imageCopy(t *testing.T) platform.ClipboardItem {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	img.Set(0, 0, color.NRGBA{R: 228, G: 17, B: 90, A: 160})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return platform.ClipboardItem{PNG: buf.Bytes()}
}

func TestNativeMediaBothDirections(t *testing.T) {
	mac, pc, _ := parcelPair(t)
	grantMedia(t, mac, pc)
	a, b := boardFor(t, mac), boardFor(t, pc)
	dir := t.TempDir()
	data := bytes.Repeat([]byte("glidepair"), 90000)
	paths := []string{filepath.Join(dir, "résumé.zip"), filepath.Join(dir, "empty")}
	for i, p := range paths {
		if err := os.WriteFile(p, data[:len(data)*(1-i)], 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, endpoints := range [][2]*mediaBoard{{a, b}, {b, a}} {
		src, dst := endpoints[0], endpoints[1]
		for _, v := range []platform.ClipboardItem{imageCopy(t), {Files: paths}} {
			before := dst.writes
			src.change(v)
			dst.next(t)
			if !dst.media.transfer.Active() || dst.writes != before {
				t.Fatal("published offer before contents")
			}
			deadline := time.After(8 * time.Second)
			for src.media.transfer.Active() || dst.media.transfer.Active() {
				select {
				case p := <-src.s.mediaIn:
					src.media.receive(src.clipboard, p)
				case p := <-dst.s.mediaIn:
					dst.media.receive(dst.clipboard, p)
				case <-deadline:
					t.Fatal("transfer stalled", src.s.snapshot().MediaStatus, dst.s.snapshot().MediaStatus)
				}
			}
			if dst.writes != before+1 || !dst.tagged || !bytes.Equal(v.PNG, dst.item.PNG) || len(v.Files) != len(dst.item.Files) {
				t.Fatal("incomplete native copy")
			}
			for i, path := range dst.item.Files {
				if path == paths[i] || filepath.Base(path) != filepath.Base(paths[i]) {
					t.Fatal("wrong staging path")
				}
				contents, err := os.ReadFile(path)
				if err != nil || !bytes.Equal(contents, data[:len(data)*(1-i)]) {
					t.Fatal("wrong file contents", err)
				}
			}
			for _, end := range endpoints {
				end.s.sample(end.clipboard)
				if !strings.HasPrefix(end.s.snapshot().MediaStatus, "Ready") || len(end.s.copies) != 0 || len(end.s.mail.hub.Snapshot("").Posts) != 0 {
					t.Fatal("echo, history or no completion")
				}
			}
		}
	}
}

func TestMediaExplicitGrantAndForget(t *testing.T) {
	mac, pc, _ := parcelPair(t)
	bothGrant(t, mac, pc)
	must(t, mac, "clipboard-media", "on")
	a := boardFor(t, mac)
	a.copy("")
	a.item = imageCopy(t)
	mac.sample(a.clipboard)
	if a.reads != 0 || a.media.transfer.Active() {
		t.Fatal("inspected media before both grants")
	}
	must(t, pc, "clipboard-media", "on")
	until(t, mac, func() bool { return mac.mediaAllowed(mac.clipTicket()) })
	mac.sample(a.clipboard)
	if a.reads != 0 || a.media.transfer.Active() {
		t.Fatal("sent the existing clipboard")
	}
	if !New(pc.Store, false, pc.inbox, pc.receipts).snapshot().ShareMedia {
		t.Fatal("choice lost")
	}
	must(t, mac, "clipboard", "off")
	if mac.Store.Get().ShareMedia || mac.snapshot().ShareMedia {
		t.Fatal("master switch did not stop media")
	}
	must(t, pc, "forget", "")
	if pc.Store.Get().ShareMedia || pc.snapshot().ShareMedia {
		t.Fatal("forget retained media grant")
	}
}

func TestMediaRespectsLocalEditLockAndCancel(t *testing.T) {
	for _, reason := range []string{"new edit", "lock", "cancel", "revoke", "timeout"} {
		t.Run(reason, func(t *testing.T) {
			mac, pc, _ := parcelPair(t)
			grantMedia(t, mac, pc)
			a, b := boardFor(t, mac), boardFor(t, pc)
			a.change(imageCopy(t))
			b.next(t) // request first window
			a.next(t) // transmit first window
			switch reason {
			case "new edit":
				b.copy("new")
			case "lock":
				b.locked = true
			case "cancel":
				id := pc.snapshot().MediaID
				if id == "" {
					t.Fatal("missing cancellation id")
				}
				must(t, pc, "media-cancel", id)
			case "revoke":
				must(t, pc, "clipboard-media", "off")
			case "timeout":
				b.media.lastFrame = time.Now().Add(-time.Minute)
				b.media.poll(b.clipboard)
			}
			b.s.sample(b.clipboard)
			b.media.poll(b.clipboard)
			select {
			case p := <-pc.mediaIn:
				b.media.receive(b.clipboard, p)
			default:
			}
			if b.writes != 0 || b.media.transfer.Active() || !pc.snapshot().Clipboard {
				t.Fatal("late update or canceled text")
			}
		})
	}
}
