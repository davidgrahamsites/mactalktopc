//go:build !windows && !darwin

package updater

import "errors"

func apply(string, string, string, bool) error { return errors.New("unsupported platform") }
func cleanup()                                 {}
