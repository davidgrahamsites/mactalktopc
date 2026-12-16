package clipmedia

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
)

const noFollow = 0

func nativePath(p string) string { return filepath.FromSlash(p) }
func plain(st os.FileInfo) bool {
	data, ok := st.Sys().(*syscall.Win32FileAttributeData)
	// Skip cloud placeholders and recalls as well as junctions and links.
	const skip = windows.FILE_ATTRIBUTE_REPARSE_POINT | windows.FILE_ATTRIBUTE_OFFLINE | 0x40000 | 0x400000
	return ok && data.FileAttributes&skip == 0
}

func localVolume(p string) bool {
	vol := filepath.VolumeName(p)
	if len(vol) != 2 || vol[1] != ':' || strings.Contains(p[2:], ":") {
		return false
	}
	name, err := windows.UTF16PtrFromString(vol + "\\")
	if err != nil {
		return false
	}
	switch windows.GetDriveType(name) {
	case windows.DRIVE_REMOVABLE, windows.DRIVE_FIXED, windows.DRIVE_CDROM, windows.DRIVE_RAMDISK:
		return true
	}
	return false
}

// Call only after pathOK has checked the local, clean drive path. Win32
// must receive an extended path when a cache prefix pushes it past MAX_PATH.
func drivePath(path string) (*uint16, error) {
	if len(path) >= 248 {
		path = "\\\\?\\" + path
	}
	return windows.UTF16PtrFromString(path)
}

func spaceOnLocalVolume(p string, n uint64) bool {
	if n == 0 {
		return true
	}
	name, err := drivePath(p)
	if err != nil {
		return false
	}
	var available uint64
	return windows.GetDiskFreeSpaceEx(name, &available, nil, nil) == nil && available >= n
}

func openRead(path string) (*os.File, error) {
	name, err := drivePath(path)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(h), path), nil
}

func fileKey(f *os.File) string {
	var st windows.ByHandleFileInformation
	if windows.GetFileInformationByHandle(windows.Handle(f.Fd()), &st) != nil || st.NumberOfLinks != 1 {
		return ""
	}
	return fmt.Sprintf("%x-%x-%x-%x", st.VolumeSerialNumber, st.FileIndexHigh, st.FileIndexLow, st.CreationTime.Nanoseconds())
}
