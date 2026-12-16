package platform

import "errors"

func OpenInputHelp(target string) error {
	return errors.New("Input permission shortcuts are only available on the Mac.")
}
