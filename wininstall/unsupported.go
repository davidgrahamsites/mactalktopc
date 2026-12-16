//go:build !windows

package wininstall

import "errors"

func Cleanup() {}

func Apply(payload, digest, version string, restart bool) error {
	return errors.New("Windows updates require Windows")
}
