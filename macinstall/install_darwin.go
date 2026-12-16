// Package macinstall replaces one verified Glidepair app bundle on Apple silicon.
package macinstall

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

const appName = "Glidepair.app"

var (
	errLocation = errors.New("Open Glidepair.app from a writable local folder you own before updating.")
	errSwap     = errors.New("The Mac could not swap the app bundles. Keep the current version.")
	errRecovery = errors.New("The Mac could not restore Glidepair. Check the hidden .glidepair-update- folder beside the app.")
	errVersion  = errors.New("The update must match the signed version and be newer than the installed Mac app.")
)

// Apply installs a ZIP already authenticated by the caller. The caller must
// stop the current listener first and exit immediately after a nil result.
func Apply(payload, digest, version string, restart bool) error {
	exe, err := os.Executable()
	if err != nil || runtime.GOARCH != "arm64" {
		return errLocation
	}
	app, err := installedBundle(exe)
	if err != nil {
		return err
	}
	i := installer{
		verify: verifyBundle,
		swap:   func(a, b string) error { return unix.RenamexNp(a, b, unix.RENAME_SWAP) },
		launch: func(path string) error {
			_, err := command("/usr/bin/open", "-n", path)
			return err
		},
	}
	return i.install(app, payload, digest, version, restart)
}

func installedBundle(exe string) (string, error) {
	app := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
	if !filepath.IsAbs(exe) || filepath.Base(app) != appName || filepath.Join(app, executable) != exe {
		return "", errLocation
	}
	real, err := filepath.EvalSymlinks(exe)
	if err != nil || real != exe || strings.Contains(real, "/AppTranslocation/") {
		return "", errLocation
	}
	var volume unix.Statfs_t
	if unix.Statfs(app, &volume) != nil || volume.Flags&unix.MNT_LOCAL == 0 ||
		volume.Flags&(unix.MNT_RDONLY|unix.MNT_NOEXEC) != 0 {
		return "", errLocation
	}
	info, err := os.Lstat(app)
	if err != nil || !info.IsDir() || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
		return "", errLocation
	}
	return app, nil
}

type installer struct {
	verify func(path, requirement string) (bundleIdentity, error)
	swap   func(a, b string) error
	launch func(path string) error
}

func unchanged(path string, expected os.FileInfo) bool {
	current, err := os.Lstat(path)
	return err == nil && os.SameFile(current, expected)
}

func (i installer) install(app, payload, digest, version string, restart bool) error {
	existing, err := os.Lstat(app)
	if err != nil || !existing.IsDir() {
		return errLocation
	}
	current, err := i.verify(app, "")
	if err != nil {
		return err
	}
	if !newer(version, current.version) {
		return errVersion
	}

	stage, err := os.MkdirTemp(filepath.Dir(app), ".glidepair-update-")
	if err != nil {
		return errLocation
	}
	retain := false
	defer func() {
		if !retain {
			os.RemoveAll(stage)
		}
	}()
	if err := unpack(payload, digest, stage); err != nil {
		return err
	}
	if os.Remove(filepath.Join(stage, "payload.zip")) != nil {
		return errLocation
	}

	candidate := filepath.Join(stage, appName)
	next, err := i.verify(candidate, current.requirement)
	if err != nil {
		return err
	}
	if next.version != version {
		return errVersion
	}
	replacement, err := os.Lstat(candidate)
	if err != nil || !replacement.IsDir() || !unchanged(app, existing) {
		return errLocation
	}
	if err := i.swap(app, candidate); err != nil {
		return errSwap
	}

	// The original now lives in the private stage. Never delete it if a
	// second process moved either bundle, or if the reverse swap failed.
	if !unchanged(candidate, existing) || !unchanged(app, replacement) {
		retain = true
		return errRecovery
	}
	installed, err := i.verify(app, current.requirement)
	if err == nil && installed != next {
		err = errIdentity
	}
	if err == nil && restart && i.launch(app) != nil {
		err = errors.New("The updated Glidepair could not open. The previous app was restored.")
	}
	if err != nil && (!unchanged(app, replacement) || !unchanged(candidate, existing) || i.swap(app, candidate) != nil) {
		retain = true
		return errRecovery
	}
	return err
}
