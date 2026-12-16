package updater

import "edges/wininstall"

var apply = wininstall.Apply

func cleanup() { wininstall.Cleanup() }
