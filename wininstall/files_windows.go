package wininstall

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

// All changes target an already-open file. Denying shared writes and deletes
// keeps the checked object stable until publication or rollback.
type image struct {
	*os.File
	id string
}

func openImage(path string, access uint32, attrs *windows.SecurityAttributes) (*image, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	mode := uint32(windows.OPEN_EXISTING)
	if attrs != nil {
		mode = windows.CREATE_NEW
	}
	h, err := windows.CreateFile(p, windows.GENERIC_READ|access, windows.FILE_SHARE_READ,
		attrs, mode, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, err
	}
	var info windows.ByHandleFileInformation
	err = windows.GetFileInformationByHandle(h, &info)
	if err != nil || info.NumberOfLinks != 1 || info.FileAttributes&(windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_DIRECTORY) != 0 {
		windows.CloseHandle(h)
		return nil, errors.New("use a local Windows app file without links")
	}
	id := fmt.Sprintf("%08x%08x%08x", info.VolumeSerialNumber,
		info.FileIndexHigh, info.FileIndexLow)
	return &image{os.NewFile(uintptr(h), path), id}, nil
}

func privateStage(dir string) (*image, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;SY)(A;;FA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		return nil, err
	}
	var attrs windows.SecurityAttributes
	attrs.Length = uint32(unsafe.Sizeof(attrs))
	attrs.SecurityDescriptor = sd
	var random [16]byte
	if _, err = rand.Read(random[:]); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, ".glidepair-"+hex.EncodeToString(random[:])+".tmp")
	return openImage(path, windows.GENERIC_WRITE|windows.DELETE, &attrs)
}

// FILE_RENAME_INFO. Zero ReplaceIfExists and RootDirectory require an
// unoccupied absolute destination. This applies equally to rollback.
func (f *image) move(path string) error {
	name, err := windows.UTF16FromString(path)
	if err != nil {
		return err
	}
	type renameInfo struct {
		flags  uint32
		root   windows.Handle
		length uint32
		name   [1]uint16
	}
	data := make([]byte, int(unsafe.Sizeof(renameInfo{}))+len(name)*2)
	info := (*renameInfo)(unsafe.Pointer(&data[0]))
	info.length = uint32((len(name) - 1) * 2)
	copy(unsafe.Slice(&info.name[0], len(name)), name)
	return windows.SetFileInformationByHandle(windows.Handle(f.Fd()), windows.FileRenameInfo, &data[0], uint32(len(data)))
}

func (f *image) discard() error {
	remove := byte(1)
	return windows.SetFileInformationByHandle(windows.Handle(f.Fd()), windows.FileDispositionInfo, &remove, 1)
}
