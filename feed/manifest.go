// Package feed verifies signed Glidepair release metadata and downloads only
// the named artifacts of that version. The caller owns storage and installation.
package feed

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

const (
	manifestName = "Glidepair-update.json"
	macName      = "Glidepair-mac-arm64.zip"
	windowsName  = "Glidepair.exe"
	maxManifest  = 8 << 10
	maxMac       = 128 << 20
	maxWindows   = 64 << 20
)

var (
	errManifest  = errors.New("invalid Glidepair release information")
	errSignature = errors.New("could not verify the Glidepair release signature")
	errAsset     = errors.New("invalid Glidepair update file")
)

// Release and Asset define the signed wire format. Field order and case matter.
type Release struct {
	Version      string
	Mac, Windows Asset
}

type Asset struct {
	Name   string
	Size   int64
	SHA256 string
}

type envelope struct{ Payload, Signature []byte }

// Verify authenticates the original bytes before parsing the signed release.
// Only the outer envelope may include extra formatting whitespace.
func Verify(data []byte, publicKey ed25519.PublicKey) (Release, error) {
	if len(data) == 0 || len(data) > maxManifest {
		return Release{}, errManifest
	}
	var env envelope
	var compact bytes.Buffer
	if json.Unmarshal(data, &env) != nil || json.Compact(&compact, data) != nil || !canonical(compact.Bytes(), env) {
		return Release{}, errManifest
	}
	if len(publicKey) != ed25519.PublicKeySize || !ed25519.Verify(publicKey, env.Payload, env.Signature) {
		return Release{}, errSignature
	}
	var r Release
	if json.Unmarshal(env.Payload, &r) != nil || !canonical(env.Payload, r) || !r.valid() {
		return Release{}, errManifest
	}
	return r, nil
}

// Reject unknown, duplicate or aliased fields even when encoding/json would
// otherwise accept them. Both issuer and verifier use this same Go schema.
func canonical(data []byte, value any) bool {
	b, err := json.Marshal(value)
	return err == nil && bytes.Equal(data, b)
}

func (r Release) valid() bool {
	_, ok := version(r.Version)
	return ok && r.Mac.valid(macName, maxMac) && r.Windows.valid(windowsName, maxWindows)
}

func (a Asset) valid(name string, limit int64) bool {
	if a.Name != name || a.Size < 1 || a.Size > limit || len(a.SHA256) != 2*sha256.Size || strings.ToLower(a.SHA256) != a.SHA256 {
		return false
	}
	_, err := hex.DecodeString(a.SHA256)
	return err == nil
}

func version(s string) ([3]uint64, bool) {
	var out [3]uint64
	parts := strings.SplitN(s, ".", 4)
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		if p == "" || len(p) > 1 && p[0] == '0' {
			return out, false
		}
		n, err := strconv.ParseUint(p, 10, 64)
		if err != nil {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// Newer returns false if either version is malformed.
func Newer(candidate, current string) bool {
	next, ok := version(candidate)
	old, valid := version(current)
	if !ok || !valid {
		return false
	}
	for i, n := range next {
		if n != old[i] {
			return n > old[i]
		}
	}
	return false
}
