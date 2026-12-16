package link

import (
	"crypto/tls"
	"crypto/x509"
	"edges/state"
	"errors"
	"fmt"
	"net"
	"time"
)

func authenticate(raw net.Conn, d *state.Store, server bool) (*tls.Conn, string, string, error) {
	raw.SetDeadline(time.Now().Add(5 * time.Second))
	own, err := x509.ParseCertificate(d.Cert.Certificate[0])
	if err != nil {
		return nil, "", "", err
	}
	var peer string
	cfg := &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{d.Cert}, SessionTicketsDisabled: true, NextProtos: []string{"glidepair/1"}}
	cfg.VerifyConnection = func(cs tls.ConnectionState) error {
		if len(cs.PeerCertificates) != 1 || cs.NegotiatedProtocol != "glidepair/1" {
			return errors.New("incompatible device")
		}
		peer = state.Hash(cs.PeerCertificates[0])
		if peer == state.Hash(own) {
			return errors.New("same identity")
		}
		if p := d.Get().Pin; p != "" && peer != p {
			return errors.New("identity changed. Check both devices before pairing again")
		}
		return nil
	}
	var c *tls.Conn
	if server {
		cfg.ClientAuth = tls.RequireAnyClientCert
		c = tls.Server(raw, cfg)
	} else {
		// VerifyConnection pins the key. On first use both screens must
		// approve a matching channel binding before features become available.
		cfg.InsecureSkipVerify = true
		c = tls.Client(raw, cfg)
	}
	if err = c.Handshake(); err != nil {
		return nil, "", "", err
	}
	a, b := state.Hash(own), peer
	if server {
		a, b = b, a
	}
	cs := c.ConnectionState()
	key, err := cs.ExportKeyingMaterial("EXPORTER-Glidepair-compare-v1", []byte(a+b), 12)
	if err != nil {
		return nil, "", "", err
	}
	code := fmt.Sprintf("%X %X %X %X", key[:3], key[3:6], key[6:9], key[9:])
	raw.SetDeadline(time.Time{})
	return c, peer, code, nil
}
