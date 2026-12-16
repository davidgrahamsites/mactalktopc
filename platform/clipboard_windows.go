package platform

import (
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

// Resolve the documented user-mode export on Windows x64. A missing
// entry point must skip the copy without stopping the connector.
var clipboardMove = syscall.NewLazyDLL("ntdll.dll").NewProc("RtlMoveMemory")

func ClipboardVersion() int64 {
	v, _, _ := winUser.NewProc("GetClipboardSequenceNumber").Call()
	if uint32(v) == 0 {
		return -1
	}
	return int64(uint32(v))
}

func clipboardFormatName(id uint32) string {
	var name [256]uint16
	n, _, _ := winUser.NewProc("GetClipboardFormatNameW").Call(uintptr(id), uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)))
	if n == 0 || n >= uintptr(len(name)) {
		return ""
	}
	return syscall.UTF16ToString(name[:n])
}

func ClipboardText(version int64) (string, bool) {
	if version < 0 {
		return "", false
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if ok, _, _ := winUser.NewProc("OpenClipboard").Call(0); ok == 0 {
		return "", false
	}
	defer winUser.NewProc("CloseClipboard").Call()
	if ClipboardVersion() != version {
		return "", false
	}
	var ids [64]uint32
	var count uint32
	ok, _, _ := winUser.NewProc("GetUpdatedClipboardFormats").Call(uintptr(unsafe.Pointer(&ids[0])),
		uintptr(len(ids)), uintptr(unsafe.Pointer(&count)))
	if ok == 0 || count == 0 || count > uint32(len(ids)) {
		return "", false
	}
	allowed, urlOnly := windowsTextFormats(ids[:count], clipboardFormatName)
	if !allowed {
		return "", false
	}
	h, _, _ := winUser.NewProc("GetClipboardData").Call(13)
	if h == 0 || ClipboardVersion() != version {
		return "", false
	}
	size, _, _ := winKernel.NewProc("GlobalSize").Call(h)
	if size < 4 {
		return "", false
	}
	mem, _, _ := winKernel.NewProc("GlobalLock").Call(h)
	if mem == 0 {
		return "", false
	}
	defer winKernel.NewProc("GlobalUnlock").Call(h)
	// Allow the worst-case CRLF expansion. Bound the copy by the actual
	// allocation and require a terminator before decoding any received bytes.
	units := make([]uint16, min(size/2, 2*clipboardLimit+1))
	if clipboardMove.Find() != nil {
		return "", false
	}
	clipboardMove.Call(uintptr(unsafe.Pointer(&units[0])), mem, uintptr(2*len(units)))
	if ClipboardVersion() != version {
		return "", false
	}
	return decodeWindowsText(units, urlOnly)
}

type clipboardBlock struct {
	format, handle uintptr
}

// Win32 owns a block only after SetClipboardData succeeds. Allocate everything
// before EmptyClipboard, including zero DWORDs for history and cloud policy.
func (b *clipboardBlock) allocate(bytes uintptr) bool {
	b.handle, _, _ = winKernel.NewProc("GlobalAlloc").Call(0x42, bytes) // GMEM_MOVEABLE | GMEM_ZEROINIT
	return b.handle != 0
}

func (b *clipboardBlock) release() {
	if b.handle != 0 {
		winKernel.NewProc("GlobalFree").Call(b.handle)
	}
}

func (b *clipboardBlock) unicode(text string) bool {
	// CF_UNICODETEXT uses CRLF. The extra, zero-initialized unit terminates the string.
	s := strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\n", "\r\n")
	data := []byte(s)
	if !b.allocate(uintptr(2 * (len(data) + 1))) {
		return false
	}
	mem, _, _ := winKernel.NewProc("GlobalLock").Call(b.handle)
	if mem == 0 {
		return false
	}
	defer winKernel.NewProc("GlobalUnlock").Call(b.handle)
	n, _, _ := winKernel.NewProc("MultiByteToWideChar").Call(65001, 8, // CP_UTF8, MB_ERR_INVALID_CHARS
		uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), mem, uintptr(len(data)))
	return n > 0
}

func SetClipboardText(text string, expected int64) bool {
	w := trayWindow.Load()
	if !plainTextAllowed(text) || expected < 0 || w == 0 {
		return false
	}
	var blocks [5]clipboardBlock
	for i := range blocks {
		defer blocks[i].release()
	}
	register := winUser.NewProc("RegisterClipboardFormatW")
	for i, name := range []string{
		clipboardOrigin,
		"ExcludeClipboardContentFromMonitorProcessing",
		"CanIncludeInClipboardHistory",
		"CanUploadToCloudClipboard",
	} {
		blocks[i].format, _, _ = register.Call(uintptr(unsafe.Pointer(winString(name))))
		if blocks[i].format == 0 || !blocks[i].allocate(4) {
			return false
		}
	}
	blocks[4].format = 13 // CF_UNICODETEXT
	if !blocks[4].unicode(text) {
		return false
	}
	// Open and close on one thread. If another application owns the lock,
	// skip this update rather than overwriting a newer copy on a delayed retry.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if ok, _, _ := winUser.NewProc("OpenClipboard").Call(w); ok == 0 {
		return false
	}
	defer winUser.NewProc("CloseClipboard").Call()
	if ClipboardVersion() != expected {
		return false
	}
	if ok, _, _ := winUser.NewProc("EmptyClipboard").Call(); ok == 0 {
		return false
	}
	set := winUser.NewProc("SetClipboardData")
	for i, block := range blocks {
		if ok, _, _ := set.Call(block.format, block.handle); ok == 0 {
			return false
		}
		blocks[i].handle = 0
	}
	return true
}
