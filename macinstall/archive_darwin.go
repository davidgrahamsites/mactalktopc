package macinstall

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

const (
	maxArchive  = 128 << 20
	maxExpanded = 256 << 20
	maxEntries  = 256
	executable  = "Contents/MacOS/Glidepair"
)

var errArchive = errors.New("The Mac update contains unexpected files or exceeds the size limit.")

// Copy from one open regular file. Verify that exact copy before parsing the ZIP.
func unpack(payload, digest, stage string) error {
	file, err := os.OpenFile(payload, os.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return errors.New("Cannot open the downloaded Mac update.")
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxArchive {
		return errArchive
	}
	copyFile, err := os.OpenFile(filepath.Join(stage, "payload.zip"), os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return errors.New("Cannot stage the Mac update.")
	}
	defer copyFile.Close()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(copyFile, h), io.LimitReader(file, maxArchive+1))
	if err != nil || n != info.Size() || hex.EncodeToString(h.Sum(nil)) != digest {
		return errors.New("The downloaded Mac update did not match its signed checksum.")
	}
	zr, err := zip.NewReader(copyFile, n)
	if err != nil || len(zr.File) == 0 || len(zr.File) > maxEntries {
		return errArchive
	}
	seen := make(map[string]bool)
	remaining := uint64(maxExpanded)
	for _, entry := range zr.File {
		name := strings.TrimSuffix(entry.Name, "/")
		key := strings.ToLower(name)
		if !safeName(name) || seen[key] || entry.UncompressedSize64 > remaining {
			return errArchive
		}
		seen[key] = true
		remaining -= entry.UncompressedSize64
		dest := filepath.Join(stage, name)
		if entry.Mode().Type() == os.ModeDir {
			if entry.UncompressedSize64 != 0 || os.MkdirAll(dest, 0755) != nil {
				return errArchive
			}
			continue
		}
		if !entry.Mode().IsRegular() || strings.HasSuffix(entry.Name, "/") ||
			!strings.HasPrefix(name, appName+"/Contents/") {
			return errArchive
		}
		perm := os.FileMode(0644)
		if name == appName+"/"+executable {
			perm = 0755
		}
		if err := extract(entry, dest, perm); err != nil {
			return errArchive
		}
	}
	return nil
}

func safeName(name string) bool {
	if len(name) > 512 || strings.Count(name, "/") > 15 || !fs.ValidPath(name) ||
		strings.ContainsAny(name, "\\:\x00") {
		return false
	}
	if name != appName && name != appName+"/Contents" && !strings.HasPrefix(name, appName+"/Contents/") {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if strings.HasPrefix(part, "._") || part == "__MACOSX" {
			return false
		}
	}
	return true
}

func extract(entry *zip.File, dest string, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return err
	}
	src, err := entry.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	size := int64(entry.UncompressedSize64)
	n, err := io.Copy(dst, io.LimitReader(src, size+1))
	closeErr := dst.Close()
	if err != nil || n != size {
		return errArchive
	}
	return closeErr
}
