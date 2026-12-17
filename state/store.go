package state

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Settings struct {
	DisableUpdates        bool
	ShareText, ShareMedia bool
	ChatLocal, ChatRemote string
	ChatConfirmed         bool
	Seed                  []byte
	Pin, Label            string
	Flip                  bool
}
type Store struct {
	path string
	mu   sync.Mutex
	s    Settings
	Cert tls.Certificate
}

func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	d := &Store{path: filepath.Join(dir, "identity.json")}
	b, err := os.ReadFile(d.path)
	if errors.Is(err, os.ErrNotExist) {
		// A new desk has Windows on the left. Never overwrite a saved arrangement.
		d.s.Flip = true
		d.s.Seed = make([]byte, 32)
		rand.Read(d.s.Seed)
		err = d.save(d.s)
	} else if err == nil {
		err = json.Unmarshal(b, &d.s)
	}
	if err != nil {
		return nil, err
	}
	if len(d.s.Seed) != 32 {
		return nil, errors.New("invalid local identity")
	}
	priv := ed25519.NewKeyFromSeed(d.s.Seed)
	tpl := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-24 * time.Hour), NotAfter: time.Now().AddDate(10, 0, 0), KeyUsage: x509.KeyUsageDigitalSignature}
	raw, err := x509.CreateCertificate(rand.Reader, tpl, tpl, priv.Public(), priv)
	if err != nil {
		return nil, err
	}
	d.Cert = tls.Certificate{Certificate: [][]byte{raw}, PrivateKey: priv}
	return d, nil
}
func Hash(c *x509.Certificate) string {
	h := sha256.Sum256(c.RawSubjectPublicKeyInfo)
	return hex.EncodeToString(h[:])
}
func (d *Store) Get() Settings { d.mu.Lock(); defer d.mu.Unlock(); return d.s }
func (d *Store) Change(f func(*Settings)) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	s := d.s
	f(&s)
	return d.save(s)
}
func (d *Store) save(s Settings) error {
	b, e := json.Marshal(s)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(d.path), "settings-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	if e = os.Rename(f.Name(), d.path); e == nil {
		d.s = s
	}
	return e
}
