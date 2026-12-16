package clipmedia

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

const noFollow = unix.O_NOFOLLOW_ANY | unix.O_NONBLOCK

// System temporary locations can use either spelling on macOS. Expand only
// the OS aliases. Do not resolve any symlink selected by an application.
func nativePath(p string) string {
	if strings.HasPrefix(p, "/tmp/") || strings.HasPrefix(p, "/var/") {
		return "/private" + p
	}
	return p
}

func plain(st os.FileInfo) bool { return st.Mode()&os.ModeSymlink == 0 }
func localVolume(p string) bool {
	return !strings.HasPrefix(p, "/net/") && !strings.HasPrefix(p, "/Network/")
}

func spaceOnLocalVolume(p string, n uint64) bool {
	var st unix.Statfs_t
	return unix.Statfs(p, &st) == nil && st.Flags&unix.MNT_LOCAL != 0 && st.Bavail*uint64(st.Bsize) >= n
}

func openRead(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDONLY|noFollow, 0)
}

func fileKey(f *os.File) string {
	var st unix.Stat_t
	if unix.Fstat(int(f.Fd()), &st) != nil || st.Nlink != 1 {
		return ""
	}
	return fmt.Sprintf("%x-%x-%x-%x", st.Dev, st.Ino, st.Btim.Sec, st.Btim.Nsec)
}
