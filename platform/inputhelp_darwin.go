package platform

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
)

// OpenInputHelp runs only for an explicit local panel action. The panel
// chooses a fixed destination. It cannot supply a URL or a filesystem path.
func OpenInputHelp(target string) error {
	var executable string
	if target == "reveal" {
		var err error
		executable, err = os.Executable()
		if err != nil {
			return errors.New("Could not locate the running Glidepair app.")
		}
	}
	args, err := inputHelpArgs(target, executable)
	if err != nil {
		return err
	}
	if err := exec.Command("/usr/bin/open", args...).Run(); err != nil {
		return errors.New("macOS could not open this shortcut.")
	}
	return nil
}

func inputHelpArgs(target, executable string) ([]string, error) {
	const settings = "x-apple.systempreferences:com.apple.preference.security?"
	switch target {
	case "accessibility":
		return []string{settings + "Privacy_Accessibility"}, nil
	case "monitoring":
		return []string{settings + "Privacy_ListenEvent"}, nil
	case "reveal":
		bundle := filepath.Dir(filepath.Dir(filepath.Dir(executable)))
		if !filepath.IsAbs(bundle) || filepath.Base(bundle) != "Glidepair.app" ||
			filepath.Join(bundle, "Contents", "MacOS", "Glidepair") != executable {
			return nil, errors.New("Open Glidepair.app to show it in Finder.")
		}
		return []string{"-R", bundle}, nil
	default:
		return nil, errors.New("Unknown input help action.")
	}
}
