package parcels

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestVerifiedResume(t *testing.T) {
	verifiedResume(t, 3*Block+1)
}

func TestLargeVerifiedResume(t *testing.T) {
	if os.Getenv("GLIDEPAIR_LARGE_TEST") != "1" {
		t.Skip("set GLIDEPAIR_LARGE_TEST=1 for a 2 GiB + 1 byte temporary fixture")
	}
	verifiedResume(t, 2<<30+1)
}

func verifiedResume(t *testing.T, size int64) {
	started := time.Now()
	p := newPair(t, size)
	p.connect()
	check(t, p.recv.Action(testID, "save"))
	start := size / 2 / Block * Block
	lost := p.until(t, func(e event) bool { return e.Op == "data" && e.Offset == start+slice })
	p.open(t)
	p.connect()
	first := p.until(t, func(e event) bool { return e.Op == "pull" || e.Op == "hold" })
	if first.Op != "pull" || first.Offset != start || first.Ticket == lost.Ticket {
		t.Fatal("bad resume", first.Op, first.Offset)
	}
	p.deliver(first)
	p.complete(t)
	f, err := os.Open(filepath.Join(p.inbox, p.offer.Name))
	check(t, err)
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	check(t, err)
	if n != size || hex.EncodeToString(h.Sum(nil)) != p.offer.Hash {
		t.Fatal("wrong saved data")
	}
	t.Logf("saved %d bytes, restarted both managers after %d, resumed from %d, SHA-256 verified, elapsed %s", n, lost.Offset, first.Offset, time.Since(started))
}
