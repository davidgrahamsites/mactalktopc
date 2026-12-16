package link

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"sync"
	"time"
)

type Peer struct {
	Conn            net.Conn
	Pin, Code, Addr string
	urgent, bulk    chan []byte
	Done            chan struct{}
	once            sync.Once
}

func NewPeer(c net.Conn, pin, code, addr string) *Peer {
	return &Peer{Conn: c, Pin: pin, Code: code, Addr: addr, urgent: make(chan []byte, 256), bulk: make(chan []byte, 3), Done: make(chan struct{})}
}
func (p *Peer) Close() { p.once.Do(func() { close(p.Done); p.Conn.Close() }) }
func (p *Peer) Send(v any, bulk bool) bool {
	b, e := json.Marshal(v)
	if e != nil || len(b) > 65535 {
		return false
	}
	n := len(b)
	b = append([]byte{byte(n >> 8), byte(n)}, b...)
	if bulk {
		select {
		case <-p.Done:
			return false
		case p.bulk <- b:
			return true
		case <-time.After(time.Second):
			p.Close()
			return false
		}
	}
	select {
	case <-p.Done:
		return false
	case p.urgent <- b:
		return true
	default:
		go p.Close()
		return false
	}
}
func (p *Peer) writer() {
	for {
		var b []byte
		select {
		case <-p.Done:
			return
		case b = <-p.urgent:
		default:
			select {
			case <-p.Done:
				return
			case b = <-p.urgent:
			case b = <-p.bulk:
			}
		}
		p.Conn.SetWriteDeadline(time.Now().Add(time.Second))
		if _, e := p.Conn.Write(b); e != nil {
			p.Close()
			return
		}
	}
}
func (p *Peer) Read(out any) error {
	var h [2]byte
	p.Conn.SetReadDeadline(time.Now().Add(1600 * time.Millisecond))
	if _, e := io.ReadFull(p.Conn, h[:]); e != nil {
		return e
	}
	n := int(h[0])<<8 | int(h[1])
	if n == 0 {
		return errors.New("bad frame")
	}
	b := make([]byte, n)
	if _, e := io.ReadFull(p.Conn, b); e != nil {
		return e
	}
	return json.Unmarshal(b, out)
}

// StartWriter starts one writer per peer. Application and bulk messages share a bounded stream.
func (p *Peer) StartWriter() { go p.writer() }
