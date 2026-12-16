package link

import (
	"net"
	"sort"
	"sync"
	"testing"
	"time"
)

type probe struct {
	Serial int
	Blob   []byte
}

func TestDuplexUnderLoad(t *testing.T) {
	for _, role := range []string{"Mac-source", "PC-source"} {
		for _, load := range []bool{false, true} {
			t.Run(role+map[bool]string{true: "-loaded", false: "-idle"}[load], func(t *testing.T) {
				a, b := net.Pipe()
				defer a.Close()
				defer b.Close()
				m, w := identity(t), identity(t)
				ready := make(chan net.Conn, 1)
				go func() {
					c, _, _, e := authenticate(a, m, true)
					if e != nil {
						ready <- nil
					} else {
						ready <- c
					}
				}()
				c, _, _, e := authenticate(b, w, false)
				if e != nil {
					t.Fatal(e)
				}
				mac := <-ready
				if mac == nil {
					t.Fatal("server handshake failed")
				}
				x, y := NewPeer(mac, "", "", ""), NewPeer(c, "", "", "")
				if role == "PC-source" {
					x, y = y, x
				}
				x.StartWriter()
				y.StartWriter()
				begun := make(chan struct{})
				var once sync.Once
				go func() {
					for {
						var v probe
						if y.Read(&v) != nil {
							return
						}
						if v.Serial < 0 {
							once.Do(func() { close(begun) })
							continue
						}
						if !y.Send(v, false) {
							return
						}
					}
				}()
				stop := make(chan struct{})
				defer close(stop)
				if load {
					go func() {
						chunk := probe{Serial: -1, Blob: make([]byte, 16384)}
						for {
							select {
							case <-stop:
								return
							default:
								if !x.Send(chunk, true) {
									return
								}
							}
						}
					}()
					select {
					case <-begun:
					case <-time.After(time.Second):
						t.Fatal("file queue idle")
					}
				}
				var samples []time.Duration
				for i := 1; i <= 100; i++ {
					start := time.Now()
					if !x.Send(probe{Serial: i}, false) {
						t.Fatal("probe dropped")
					}
					var result probe
					if err := x.Read(&result); err != nil || result.Serial != i {
						t.Fatal("round trip", i, err)
					}
					samples = append(samples, time.Since(start))
				}
				sort.Slice(samples, func(i, j int) bool { return samples[i] < samples[j] })
				t.Logf("100 in-memory TLS echoes, p95 %v, p99 %v", samples[94], samples[98])
				if samples[94] >= 50*time.Millisecond {
					t.Fatal("test fixture exceeded 50 ms")
				}
			})
		}
	}
}
