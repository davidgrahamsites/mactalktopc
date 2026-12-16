package wininstall

import (
	"errors"
	"io"
	"os"

	"golang.org/x/sys/windows"
)

// Keep the Windows attachment marker on the update, falling back to the
// original download's marker. Do not modify either source or any policy.
func preserveZone(stage string, sources ...string) error {
	for _, path := range sources {
		from, err := zoneStream(path, windows.GENERIC_READ, windows.OPEN_EXISTING)
		if errors.Is(err, windows.ERROR_FILE_NOT_FOUND) {
			continue
		}
		if err != nil {
			return err
		}
		defer from.Close()
		data, err := io.ReadAll(io.LimitReader(from, 65537))
		if err != nil || len(data) > 65536 {
			return errors.New("could not preserve Windows download information")
		}
		to, err := zoneStream(stage, windows.GENERIC_WRITE, windows.CREATE_NEW)
		if err != nil {
			return err
		}
		_, err = to.Write(data)
		return errors.Join(err, to.Close())
	}
	return nil
}

func zoneStream(path string, access, mode uint32) (*os.File, error) {
	name := path + ":Zone.Identifier"
	p, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(p, access, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, mode, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(h), name), nil
}
