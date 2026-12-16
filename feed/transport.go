package feed

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"net/http"
	"path"
	"strings"
	"time"
)

const (
	releasePath     = "/davidgrahamsites/mactalktopc/releases/"
	releaseURL      = "https://github.com" + releasePath
	latestURL       = releaseURL + "latest/download/" + manifestName
	checkTimeout    = 15 * time.Second
	downloadTimeout = 3 * time.Minute
)

var (
	errRequest   = errors.New("could not retrieve the Glidepair update from GitHub")
	errIntegrity = errors.New("the downloaded update failed its size or SHA-256 check")
	errWrite     = errors.New("could not save the Glidepair update")
)

// Separate client without a cookie jar, ambient proxy credentials or automatic
// decompression. The production caller cannot substitute a URL or transport.
type source struct{ transport http.RoundTripper }

var github = source{&http.Transport{
	DialContext:            (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
	TLSClientConfig:        &tls.Config{MinVersion: tls.VersionTLS12},
	TLSHandshakeTimeout:    5 * time.Second,
	ResponseHeaderTimeout:  10 * time.Second,
	MaxResponseHeaderBytes: 32 << 10,
	DisableCompression:     true,
	ForceAttemptHTTP2:      true,
	IdleConnTimeout:        30 * time.Second,
	MaxIdleConns:           2,
}}

// The latest URL may resolve to a version tag in this repository. An asset
// URL already names a fixed tag and must never change repositories or tags.
func redirect(req *http.Request, via []*http.Request) error {
	u := req.URL
	if len(via) == 0 || len(via) > 3 || req.Method != http.MethodGet ||
		u.Scheme != "https" || u.User != nil || u.Opaque != "" ||
		u.Fragment != "" || u.RawPath != "" || path.Clean(u.Path) != u.Path {
		return errRequest
	}
	switch u.Host {
	case "github.com":
		prefix := releasePath + "download/v"
		suffix := "/" + manifestName
		v := strings.TrimSuffix(strings.TrimPrefix(u.Path, prefix), suffix)
		if _, ok := version(v); !ok || len(via) != 1 || via[0].URL.String() != latestURL || u.Path != prefix+v+suffix || u.RawQuery != "" {
			return errRequest
		}
	case "release-assets.githubusercontent.com", "objects.githubusercontent.com":
		if !strings.HasPrefix(u.Path, "/github-production-release-asset/") && !strings.HasPrefix(u.Path, "/github-production-release-asset-2e65be/") {
			return errRequest
		}
	default:
		return errRequest
	}
	// Signed CDN URLs contain temporary parameters. Never turn them into a
	// Referer, persist them, or include raw HTTP errors in the app status.
	req.Header = publicHeaders()
	return nil
}

func publicHeaders() http.Header {
	return http.Header{"User-Agent": {"Glidepair-Updater"}, "Accept-Encoding": {"identity"}}
}

func failure(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

func (s source) get(ctx context.Context, target string) (*http.Response, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, errRequest
	}
	req.Header = publicHeaders()
	client := http.Client{Transport: s.transport, CheckRedirect: redirect}
	resp, err := client.Do(req)
	if err != nil {
		return nil, failure(ctx, errRequest)
	}
	encoding := resp.Header.Values("Content-Encoding")
	identity := len(encoding) == 0 || len(encoding) == 1 && encoding[0] == "identity"
	if resp.StatusCode != http.StatusOK || resp.Uncompressed || !identity || resp.Header.Get("Content-Range") != "" {
		resp.Body.Close()
		return nil, failure(ctx, errRequest)
	}
	return resp, nil
}

// Check retrieves the signed latest release. Compare it to the installed
// version using Newer before offering an update.
func Check(ctx context.Context, publicKey ed25519.PublicKey) (Release, error) {
	return github.check(ctx, publicKey)
}

func (s source) check(parent context.Context, key ed25519.PublicKey) (Release, error) {
	if len(key) != ed25519.PublicKeySize {
		return Release{}, errSignature
	}
	ctx, cancel := context.WithTimeout(parent, checkTimeout)
	defer cancel()
	resp, err := s.get(ctx, latestURL)
	if err != nil {
		return Release{}, err
	}
	defer resp.Body.Close()
	if resp.ContentLength > maxManifest {
		return Release{}, errManifest
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxManifest+1))
	if err != nil || ctx.Err() != nil {
		return Release{}, failure(ctx, errRequest)
	}
	if resp.ContentLength >= 0 && resp.ContentLength != int64(len(b)) {
		return Release{}, errManifest
	}
	return Verify(b, key)
}

// Download writes to a private staging file. Pass a release from Check or
// Verify and one of its two assets. Discard the entire file on any error.
func Download(ctx context.Context, r Release, asset Asset, dst io.Writer, progress func(done int64)) error {
	return github.download(ctx, r, asset, dst, progress)
}

func (s source) download(parent context.Context, r Release, asset Asset, dst io.Writer, progress func(int64)) error {
	if !r.valid() || (asset != r.Mac && asset != r.Windows) || dst == nil {
		return errAsset
	}
	ctx, cancel := context.WithTimeout(parent, downloadTimeout)
	defer cancel()
	resp, err := s.get(ctx, releaseURL+"download/v"+r.Version+"/"+asset.Name)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.ContentLength >= 0 && resp.ContentLength != asset.Size {
		return errIntegrity
	}
	hash := sha256.New()
	buffer := make([]byte, 64<<10)
	for done := int64(0); done < asset.Size; {
		if err := ctx.Err(); err != nil {
			return err
		}
		block := buffer[:min(int64(len(buffer)), asset.Size-done)]
		if _, err := io.ReadFull(resp.Body, block); err != nil {
			return failure(ctx, errIntegrity)
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := dst.Write(block)
		if err != nil || n != len(block) {
			return failure(ctx, errWrite)
		}
		hash.Write(block)
		done += int64(n)
		if progress != nil && done < asset.Size {
			progress(done)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// One extra byte detects an oversized chunked response without writing
	// beyond the signed limit or waiting to read the entire oversized body.
	n, err := resp.Body.Read(buffer[:1])
	if err != io.EOF || n != 0 || hex.EncodeToString(hash.Sum(nil)) != asset.SHA256 {
		return failure(ctx, errIntegrity)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if progress != nil {
		progress(asset.Size)
	}
	return ctx.Err()
}
