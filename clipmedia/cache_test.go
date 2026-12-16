package clipmedia

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func (p *pair) cacheFile(now time.Time) string {
	in := inputFile(p.t, "report.txt", []byte("hello"))
	offer := p.start(Item{Files: []string{in}})
	item := p.run(offer.Total())
	p.publish()
	path := item.Files[0]
	if err := os.Chtimes(filepath.Join(filepath.Dir(path), markerName), now, now); err != nil {
		p.t.Fatal(err)
	}
	return path
}

func TestSweepKeepsSelectedAndThreeRecent(t *testing.T) {
	p := connect(t)
	now := time.Now().Add(3 * time.Hour).Truncate(time.Second)
	keep := p.cacheFile(now.Add(-2 * time.Hour))
	var other []string
	for i := 1; i <= 4; i++ {
		other = append(other, p.cacheFile(now.Add(-time.Duration(i)*time.Minute)))
	}
	Sweep(p.b.root, filepath.Base(filepath.Dir(keep)), now)
	compareFile(t, keep, []byte("hello"))
	for i := range 3 {
		compareFile(t, other[i], []byte("hello"))
	}
	expectRemoved(t, filepath.Dir(other[3]))
	Sweep(p.b.root, "", now.Add(time.Hour))
	expectRemoved(t, filepath.Dir(keep))
	for i := range 3 {
		expectRemoved(t, filepath.Dir(other[i]))
	}
}

func TestSweepPreservesUserData(t *testing.T) {
	p := connect(t)
	now := time.Now().Add(time.Minute)
	p.cacheFile(now)
	changed := p.cacheFile(now)
	if err := os.WriteFile(changed, []byte("edited"), 0600); err != nil {
		t.Fatal(err)
	}
	replaced := p.cacheFile(now)
	if err := os.Rename(replaced, replaced+".moved"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(replaced, []byte("other"), 0600); err != nil {
		t.Fatal(err)
	}
	owned := p.cacheFile(now)
	foreign := filepath.Join(filepath.Dir(owned), "unknown")
	if err := os.WriteFile(foreign, []byte("other"), 0600); err != nil {
		t.Fatal(err)
	}
	fake := filepath.Join(p.b.root, newID())
	if err := os.Mkdir(fake, 0700); err != nil {
		t.Fatal(err)
	}
	fakeMarker := filepath.Join(fake, markerName)
	if err := os.WriteFile(fakeMarker, []byte("non-app marker"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(fakeMarker, now, now); err != nil {
		t.Fatal(err)
	}
	Sweep(p.b.root, "", now.Add(2*time.Hour))
	compareFile(t, changed, []byte("edited"))
	compareFile(t, replaced, []byte("other"))
	compareFile(t, replaced+".moved", []byte("hello"))
	compareFile(t, foreign, []byte("other"))
	compareFile(t, fakeMarker, []byte("non-app marker"))
	expectRemoved(t, owned)
}

func TestSweepSkipsLinks(t *testing.T) {
	p := connect(t)
	now := time.Now().Add(time.Minute)
	path := p.cacheFile(now)
	target := inputFile(t, "original", []byte("saved"))
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Skip(err)
	}
	if err := os.Symlink(filepath.Dir(target), filepath.Join(p.b.root, newID())); err != nil {
		t.Fatal(err)
	}
	Sweep(p.b.root, "", now.Add(2*time.Hour))
	compareFile(t, target, []byte("saved"))
	if _, err := os.Readlink(path); err != nil {
		t.Fatal("deleted foreign link", err)
	}
}

func TestSweepAbandonedTransfer(t *testing.T) {
	p := connect(t)
	in := inputFile(t, "partial.txt", make([]byte, window+1))
	offer := p.start(Item{Files: []string{in}})
	mustReceive(t, p.a, p.pop("pull"))
	mustReceive(t, p.b, p.pop("data"))
	// Simulate dropped process handles with no normal cancellation.
	j := p.b.job
	if err := j.current.Close(); err != nil {
		t.Fatal(err)
	}
	if err := j.marker.close(); err != nil {
		t.Fatal(err)
	}
	p.b.job = nil
	Sweep(p.b.root, "", time.Now().Add(2*time.Hour))
	expectRemoved(t, filepath.Join(p.b.root, offer.ID))
	compareFile(t, in, make([]byte, window+1))
}
