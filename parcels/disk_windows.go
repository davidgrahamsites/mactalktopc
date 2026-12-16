package parcels

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

func identity(f *os.File) (string, error) {
	var st syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(syscall.Handle(f.Fd()), &st); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x-%x-%x", st.VolumeSerialNumber, st.FileIndexHigh, st.FileIndexLow), nil
}

var freeSpace = syscall.NewLazyDLL("kernel32.dll").NewProc("GetDiskFreeSpaceExW")

func available(dir string) (uint64, error) {
	name, err := syscall.UTF16PtrFromString(dir)
	if err != nil {
		return 0, err
	}
	var n uint64
	ok, _, err := freeSpace.Call(uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&n)), 0, 0)
	if ok == 0 {
		return 0, err
	}
	return n, nil
}
func exclusive(f *os.File) bool {
	var st syscall.ByHandleFileInformation
	return syscall.GetFileInformationByHandle(syscall.Handle(f.Fd()), &st) == nil && st.NumberOfLinks == 1
}
