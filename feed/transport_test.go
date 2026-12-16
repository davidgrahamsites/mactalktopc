package feed

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

const (
	latest = "https://github.com/davidgrahamsites/mactalktopc/releases/latest/download/Glidepair-update.json"
	pinned = "https://github.com/davidgrahamsites/mactalktopc/releases/download/v1.12.3/"
	cdn    = "https://release-assets.githubusercontent.com/github-production-release-asset/123/item?sig=test"
	legacy = "https://objects.githubusercontent.com/github-production-release-asset-2e65be/123/item?sig=test"
)

type mock func(*http.Request) (*http.Response, error)

func (m mock) RoundTrip(r *http.Request) (*http.Response, error) { return m(r) }

func reply(r *http.Request, body []byte) *http.Response {
	return &http.Response{StatusCode: 200, Request: r, Header: make(http.Header), ContentLength: int64(len(body)), Body: io.NopCloser(bytes.NewReader(body))}
}

func moved(r *http.Request, next string) *http.Response {
	resp := reply(r, nil)
	resp.StatusCode = 302
	resp.Header.Set("Location", next)
	return resp
}

func expectRequest(t *testing.T, r *http.Request, target string, limit time.Duration) {
	t.Helper()
	if r.Method != "GET" || r.URL.String() != target || r.URL.User != nil || r.Body != nil {
		t.Fatal("wrong release request")
	}
	for _, name := range []string{"Authorization", "Proxy-Authorization", "Cookie", "Referer", "Range"} {
		if r.Header.Get(name) != "" {
			t.Fatal("unexpected request header", name)
		}
	}
	if r.Header.Get("Accept-Encoding") != "identity" {
		t.Fatal("unexpected content encoding")
	}
	until, ok := r.Context().Deadline()
	if !ok || time.Until(until) <= 0 || time.Until(until) > limit {
		t.Fatal("missing deadline")
	}
}

func TestLatestReleaseAndRedirects(t *testing.T) {
	pub, key := keyPair(t)
	r := fixture([]byte("mac"), []byte("pc"))
	data := signed(t, key, encode(t, r))
	urls := []string{latest, pinned + "Glidepair-update.json", cdn, legacy}
	i := 0
	s := source{mock(func(req *http.Request) (*http.Response, error) {
		expectRequest(t, req, urls[i], 15*time.Second)
		i++
		if i < len(urls) {
			return moved(req, urls[i]), nil
		}
		return reply(req, data), nil
	})}
	got, err := s.check(context.Background(), pub)
	if err != nil || got != r || i != len(urls) {
		t.Fatal("release check failed", err)
	}
}

func TestDisallowUnexpectedRedirects(t *testing.T) {
	pub, _ := keyPair(t)
	for _, target := range []string{
		"https://other.example/update", "https://cdn.github.com/update", "https://user:pass@github.com/davidgrahamsites/mactalktopc/releases/download/v1.12.3/Glidepair-update.json",
		"https://github.com/other/repo/releases/download/v1.12.3/Glidepair-update.json",
		"https://github.com/login", pinned + "Glidepair.exe", latest, pinned + "Glidepair-update.json?credential=bad",
		strings.Replace(cdn, "https:", "http:", 1), strings.Replace(cdn, "com/", "com:443/", 1),
		strings.Replace(cdn, "com/", "com.example/", 1), strings.Replace(cdn, "//", "//user:pass@", 1),
		strings.Replace(cdn, "123/", "../", 1), strings.Replace(cdn, "123/", "%2F/", 1),
		"https://objects.githubusercontent.com/other-bucket/file", "file:///tmp/Glidepair-update.json",
	} {
		count := 0
		s := source{mock(func(req *http.Request) (*http.Response, error) {
			count++
			return moved(req, target), nil
		})}
		if _, err := s.check(context.Background(), pub); err == nil || count != 1 {
			t.Fatal("redirect escaped policy", target)
		}
	}
	hops := 0
	s := source{mock(func(req *http.Request) (*http.Response, error) {
		hops++
		return moved(req, cdn), nil
	})}
	if _, err := s.check(context.Background(), pub); err == nil || hops != 4 || strings.Contains(err.Error(), "sig=") {
		t.Fatal("unbounded or unsanitized redirect chain", hops, err)
	}
}

func TestCheckRefusesInvalidHTTP(t *testing.T) {
	pub, key := keyPair(t)
	data := signed(t, key, encode(t, fixture([]byte("mac"), []byte("pc"))))
	for _, modify := range []func(*http.Response){
		func(r *http.Response) { r.StatusCode = 206 },
		func(r *http.Response) { r.StatusCode = 404 },
		func(r *http.Response) { r.Header.Set("Content-Range", "bytes 0-20/300") },
		func(r *http.Response) { r.Header.Set("Content-Encoding", "gzip") },
		func(r *http.Response) { r.Uncompressed = true },
		func(r *http.Response) { r.Header["Content-Encoding"] = []string{"identity", "gzip"} },
		func(r *http.Response) { r.ContentLength++ },
		func(r *http.Response) { r.ContentLength = maxManifest + 1 },
		func(r *http.Response) {
			r.ContentLength = -1
			r.Body = io.NopCloser(bytes.NewReader(append(data, bytes.Repeat([]byte(" "), maxManifest)...)))
		},
	} {
		s := source{mock(func(req *http.Request) (*http.Response, error) {
			resp := reply(req, data)
			modify(resp)
			return resp, nil
		})}
		if _, err := s.check(context.Background(), pub); err == nil {
			t.Fatal("bad manifest response accepted")
		}
	}
	s := source{mock(func(req *http.Request) (*http.Response, error) { return nil, errors.New(cdn) })}
	if _, err := s.check(context.Background(), pub); err == nil || strings.Contains(err.Error(), "sig=") {
		t.Fatal("leaked CDN URL")
	}
}

func TestPinnedAssetDownloads(t *testing.T) {
	m, w := bytes.Repeat([]byte("Mac"), 65000), bytes.Repeat([]byte("Windows"), 41000)
	r := fixture(m, w)
	for a, want := range map[Asset][]byte{r.Mac: m, r.Windows: w} {
		count := 0
		s := source{mock(func(req *http.Request) (*http.Response, error) {
			count++
			if count == 1 {
				expectRequest(t, req, pinned+a.Name, 3*time.Minute)
				return moved(req, cdn), nil
			}
			expectRequest(t, req, cdn, 3*time.Minute)
			out := reply(req, want)
			if a == r.Windows {
				out.ContentLength = -1
			}
			return out, nil
		})}
		var buf bytes.Buffer
		var last int64
		err := s.download(context.Background(), r, a, &buf, func(n int64) {
			if n <= last || n-last > 64<<10 || n != int64(buf.Len()) {
				t.Fatal("incorrect progress", n)
			}
			last = n
		})
		if err != nil || !bytes.Equal(buf.Bytes(), want) || last != a.Size || count != 2 {
			t.Fatal("download failed", err)
		}
	}
}

func TestAssetCannotChangeVersionOrName(t *testing.T) {
	r := fixture([]byte("mac"), []byte("pc"))
	calls := 0
	s := source{mock(func(req *http.Request) (*http.Response, error) {
		calls++
		return moved(req, strings.Replace(pinned, "1.12.3", "9.0.0", 1)+r.Windows.Name), nil
	})}
	bad := r
	bad.Version = "1.2.3/../../../escape"
	a := r.Windows
	a.SHA256 = r.Mac.SHA256
	if s.download(context.Background(), r, a, io.Discard, nil) == nil ||
		s.download(context.Background(), bad, bad.Windows, io.Discard, nil) == nil ||
		s.download(context.Background(), r, r.Mac, nil, nil) == nil || calls != 0 {
		t.Fatal("bad asset reached transport")
	}
	if s.download(context.Background(), r, r.Windows, io.Discard, nil) == nil || calls != 1 {
		t.Fatal("retagged redirect accepted")
	}
}

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }

func TestAssetFailures(t *testing.T) {
	data := bytes.Repeat([]byte("Mac"), 45000)
	r := fixture(data, []byte("pc"))
	a := r.Mac
	for _, tc := range []struct {
		size int64
		body []byte
	}{
		{a.Size + 1, data}, {a.Size - 1, data}, {-1, data[:len(data)-1]}, {-1, append(data, 0)}, {a.Size, make([]byte, len(data))},
	} {
		s := source{mock(func(req *http.Request) (*http.Response, error) {
			out := reply(req, tc.body)
			out.ContentLength = tc.size
			return out, nil
		})}
		var buf bytes.Buffer
		var last int64
		err := s.download(context.Background(), r, a, &buf, func(n int64) { last = n })
		if err == nil || last >= a.Size || int64(buf.Len()) > a.Size {
			t.Fatal("bad body reported complete", err)
		}
	}
	s := source{mock(func(req *http.Request) (*http.Response, error) { return reply(req, data), nil })}
	if err := s.download(context.Background(), r, a, shortWriter{}, nil); err != errWrite {
		t.Fatal("short write accepted", err)
	}
}

func TestContextCancellation(t *testing.T) {
	data := bytes.Repeat([]byte("Mac"), 45000)
	r := fixture(data, []byte("pc"))
	pub, _ := keyPair(t)
	s := source{mock(func(req *http.Request) (*http.Response, error) { return reply(req, data), nil })}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var buf bytes.Buffer
	err := s.download(ctx, r, r.Mac, &buf, func(int64) { cancel() })
	if !errors.Is(err, context.Canceled) || buf.Len() != 64<<10 {
		t.Fatal("missed cancellation", err)
	}
	if _, err := Check(ctx, pub); err != context.Canceled {
		t.Fatal("ignored canceled check", err)
	}
	if err := Download(ctx, r, r.Mac, io.Discard, nil); err != context.Canceled {
		t.Fatal("ignored canceled download", err)
	}
	deadline, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	s = source{mock(func(req *http.Request) (*http.Response, error) {
		parent, _ := deadline.Deadline()
		child, _ := req.Context().Deadline()
		if child.After(parent) {
			t.Fatal("extended caller deadline")
		}
		stop()
		return nil, req.Context().Err()
	})}
	if _, err := s.check(deadline, pub); err != context.Canceled {
		t.Fatal("lost caller cancellation", err)
	}
}
