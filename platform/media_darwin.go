package platform

/*
#include <stdint.h>
#include <stdlib.h>
#include <sys/mount.h>
void *gpReadMedia(int64_t version, int maxFiles, int maxPNG, int maxPixels, int *image, int *size);
int gpWriteMedia(const unsigned char *data, int size, int image, int maxFiles,
                 int maxPixels, const char *origin, int64_t version);
*/
import "C"

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf8"
	"unsafe"
)

// Finder paths cross this boundary only as a local NUL-delimited list.
// Neither the list nor any path is a network representation.
func localMediaFile(path string) bool {
	if !filepath.IsAbs(path) || len(path) >= 4096 || !utf8.ValidString(path) ||
		strings.ContainsRune(path, 0) || filepath.Clean(path) != path || strings.HasPrefix(path, "/Network/") {
		return false
	}
	// A file URL can also point at an SMB share mounted under /Volumes.
	// Check the actual mount and reject directories and symbolic links.
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	var volume syscall.Statfs_t
	return syscall.Statfs(path, &volume) == nil && volume.Flags&C.MNT_LOCAL != 0
}

func ClipboardMedia(version int64) (ClipboardItem, bool) {
	if version < 0 {
		return ClipboardItem{}, false
	}
	var image, size C.int
	p := C.gpReadMedia(C.int64_t(version), MediaMaxFiles, MediaMaxPNG, MediaMaxPixels, &image, &size)
	if p == nil {
		return ClipboardItem{}, false
	}
	defer C.free(p)
	if size <= 0 || size > MediaMaxPNG {
		return ClipboardItem{}, false
	}
	data := C.GoBytes(p, size)
	// Recheck the version after image conversion or file inspection.
	if image != 0 {
		if ClipboardVersion() != version {
			return ClipboardItem{}, false
		}
		return ClipboardItem{PNG: data}, true
	}
	var files []string
	for len(data) > 0 {
		path, rest, ok := bytes.Cut(data, []byte{0})
		if !ok || len(files) >= MediaMaxFiles || !localMediaFile(string(path)) {
			return ClipboardItem{}, false
		}
		files = append(files, string(path))
		data = rest
	}
	if len(files) == 0 || ClipboardVersion() != version {
		return ClipboardItem{}, false
	}
	return ClipboardItem{Files: files}, true
}

func SetClipboardMedia(item ClipboardItem, expected int64) bool {
	if expected < 0 || len(item.PNG) > MediaMaxPNG || len(item.Files) > MediaMaxFiles {
		return false
	}
	data := item.PNG
	var image C.int
	if len(data) != 0 {
		if len(item.Files) != 0 {
			return false
		}
		image = 1
	} else {
		data = nil
		for _, path := range item.Files {
			if !localMediaFile(path) {
				return false
			}
			data = append(data, path...)
			data = append(data, 0)
		}
	}
	if len(data) == 0 {
		return false
	}
	origin := C.CString(clipboardOrigin)
	defer C.free(unsafe.Pointer(origin))
	return C.gpWriteMedia((*C.uchar)(unsafe.Pointer(&data[0])), C.int(len(data)), image, MediaMaxFiles, MediaMaxPixels, origin, C.int64_t(expected)) != 0
}
