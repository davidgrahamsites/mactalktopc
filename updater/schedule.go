// Package updater keeps the release check separate from the LAN session.
// A successful check can only stage a package. Only Finish may install it.
package updater

import (
	"context"
	"crypto/ed25519"
	_ "embed"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"edges/feed"
)

const Version = "0.5.0"

//go:embed release.pub
var publicHex string

type Status struct {
	Current, Latest, Phase, Note string
	Automatic                    bool
	Done, Total, Checked         int64
}

type Manager struct {
	mu       sync.Mutex
	dir      string
	status   Status
	ctx      context.Context
	stop     context.CancelFunc
	job      context.Context
	cancel   context.CancelFunc
	staged   string
	digest   string
	windows  bool
	check    func(context.Context, ed25519.PublicKey) (feed.Release, error)
	download func(context.Context, feed.Release, feed.Asset, io.Writer, func(int64)) error
	apply    func(string, string, string, bool) error
}

func New(root string, automatic bool) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	return &Manager{dir: filepath.Join(root, "Updates"), status: Status{Current: Version, Phase: "idle", Automatic: automatic},
		ctx: ctx, stop: cancel, windows: runtime.GOOS == "windows", check: feed.Check, download: feed.Download, apply: apply}
}

func (m *Manager) Snapshot() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.status
}

func (m *Manager) directory() error {
	if err := os.MkdirAll(m.dir, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(m.dir)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("invalid update folder")
	}
	return nil
}

// Start is called once, after this process owns the local control port.
func (m *Manager) Start() {
	cleanup()
	m.mu.Lock()
	failed := false
	if m.directory() == nil {
		entries, _ := os.ReadDir(m.dir)
		for _, e := range entries {
			if e.Type().IsRegular() && strings.HasPrefix(e.Name(), "package-") && strings.HasSuffix(e.Name(), ".part") {
				os.Remove(filepath.Join(m.dir, e.Name()))
			}
		}
		if os.Remove(filepath.Join(m.dir, "install-failed")) == nil {
			failed = true
			m.status.Phase = "error"
			m.status.Note = "The last update could not install. Check that Glidepair is in a writable local folder, then try again."
		}
	}
	m.mu.Unlock()
	if !failed {
		m.request(false)
	}
	go func() {
		ticker := time.NewTicker(6 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				m.request(false)
			case <-m.ctx.Done():
				return
			}
		}
	}()
}

func (m *Manager) Automatic(on bool) {
	m.mu.Lock()
	if !on && m.status.Automatic && m.job != nil {
		m.cancel()
		m.job = nil
		m.status = Status{Current: Version, Phase: "idle"}
	}
	m.status.Automatic = on
	m.mu.Unlock()
	if on {
		m.request(false)
	}
}

func (m *Manager) Check() { m.request(true) }

func (m *Manager) request(manual bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ctx.Err() != nil || m.job != nil || m.staged != "" || (!manual && !m.status.Automatic) {
		return
	}
	m.job, m.cancel = context.WithCancel(m.ctx)
	m.status = Status{Current: Version, Phase: "checking", Automatic: m.status.Automatic}
	go m.fetch(m.job)
}

func (m *Manager) fetch(ctx context.Context) {
	key, _ := hex.DecodeString(strings.TrimSpace(publicHex))
	release, err := m.check(ctx, key)
	var path string
	asset := release.Mac
	if m.windows {
		asset = release.Windows
	}
	if err == nil && feed.Newer(release.Version, Version) {
		m.mu.Lock()
		if m.job != ctx {
			m.mu.Unlock()
			return
		}
		m.status.Phase, m.status.Latest, m.status.Total = "downloading", release.Version, asset.Size
		m.mu.Unlock()
		path, err = m.stage(ctx, release, asset)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.job != ctx || ctx.Err() != nil {
		if path != "" {
			os.Remove(path)
		}
		return
	}
	m.job = nil
	m.cancel()
	m.status.Checked = time.Now().Unix()
	switch {
	case err != nil:
		m.status.Phase = "error"
		m.status.Note = "Could not check or download the update (" + err.Error() + "). Try again."
	case path != "":
		m.staged, m.digest = path, asset.SHA256
		m.status.Phase = "ready"
		m.status.Done = asset.Size
	default:
		m.status.Phase = "current"
		m.status.Latest = release.Version
	}
}

func (m *Manager) stage(ctx context.Context, r feed.Release, a feed.Asset) (string, error) {
	disk := errors.New("check free space and folder permissions")
	if m.directory() != nil {
		return "", disk
	}
	f, err := os.CreateTemp(m.dir, "package-*.part")
	if err != nil {
		return "", disk
	}
	err = m.download(ctx, r, a, f, func(done int64) {
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.job == ctx {
			m.status.Done = done
		}
	})
	if err == nil && f.Sync() != nil {
		err = disk
	}
	if f.Close() != nil && err == nil {
		err = disk
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// Finish consumes the package once. Both native installers recheck its digest
// from the staged bytes before they replace the running application.
func (m *Manager) Finish(restart bool) error {
	m.mu.Lock()
	m.stop()
	path, digest, status := m.staged, m.digest, m.status
	m.staged = ""
	m.mu.Unlock()
	if path == "" {
		return nil
	}
	defer os.Remove(path)
	if !restart && !status.Automatic {
		return nil
	}
	if status.Phase != "ready" || !feed.Newer(status.Latest, Version) {
		return errors.New("update is not ready")
	}
	if err := m.apply(path, digest, status.Latest, restart); err != nil {
		if m.directory() == nil {
			f, e := os.OpenFile(filepath.Join(m.dir, "install-failed"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if e == nil {
				f.Close()
			}
		}
		return err
	}
	return nil
}
