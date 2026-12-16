package platform

import (
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

// Only drive-rooted local files are eligible. Check every parent before
// descending. A junction to a network share must not trigger a network read.
func localClipboardFiles(files []string) bool {
	if len(files) < 1 || len(files) > MediaMaxFiles {
		return false
	}
	for _, path := range files {
		if !windowsDrivePath(path) || !filepath.IsLocal(path[3:]) {
			return false
		}
		root := path[:3]
		drive, _, _ := winKernel.NewProc("GetDriveTypeW").Call(uintptr(unsafe.Pointer(winString(root))))
		switch drive {
		case 2, 3, 5, 6:
		default:
			return false
		}
		for n := 3; n <= len(path); n++ {
			if n < len(path) && path[n] != '\\' {
				continue
			}
			p, err := syscall.UTF16PtrFromString(path[:n])
			if err != nil {
				return false
			}
			attrs, err := syscall.GetFileAttributes(p)
			if err != nil || attrs&(syscall.FILE_ATTRIBUTE_REPARSE_POINT|0x1000|0x40000|0x400000) != 0 {
				return false
			} // offline or recall
			if (n == len(path)) == (attrs&syscall.FILE_ATTRIBUTE_DIRECTORY != 0) {
				return false
			}
		}
	}
	return true
}

func mediaBytes(id uint32, limit int) []byte {
	h, _, _ := winUser.NewProc("GetClipboardData").Call(uintptr(id))
	if h == 0 {
		return nil
	}
	size, _, _ := winKernel.NewProc("GlobalSize").Call(h)
	if size == 0 || size > uintptr(limit) || clipboardMove.Find() != nil {
		return nil
	}
	mem, _, _ := winKernel.NewProc("GlobalLock").Call(h)
	if mem == 0 {
		return nil
	}
	defer winKernel.NewProc("GlobalUnlock").Call(h)
	data := make([]byte, size)
	clipboardMove.Call(uintptr(unsafe.Pointer(&data[0])), mem, size)
	return data
}

// Copy only the chosen format while the clipboard is locked. Decoding,
// filesystem access and image conversion happen after CloseClipboard.
func readWindowsMedia(version int64) (uint32, []byte) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if ok, _, _ := winUser.NewProc("OpenClipboard").Call(0); ok == 0 {
		return 0, nil
	}
	defer winUser.NewProc("CloseClipboard").Call()
	if ClipboardVersion() != version {
		return 0, nil
	}
	var ids [96]uint32
	var count uint32
	ok, _, _ := winUser.NewProc("GetUpdatedClipboardFormats").Call(uintptr(unsafe.Pointer(&ids[0])),
		uintptr(len(ids)), uintptr(unsafe.Pointer(&count)))
	if ok == 0 || count == 0 || count > uint32(len(ids)) {
		return 0, nil
	}
	f := mediaFormats(ids[:count], clipboardFormatName)
	if f.files {
		if f.effect != 0 && !copyEffect(mediaBytes(f.effect, 64)) {
			return 0, nil
		}
		return cfDrop, mediaBytes(cfDrop, maxDropBytes)
	}
	if f.png != 0 {
		if p := mediaBytes(f.png, MediaMaxPNG); len(p) != 0 {
			return f.png, p
		}
	}
	if f.bitmap {
		// Prefer a native DIBV5 to preserve alpha. Ask for CF_DIB when
		// Windows must synthesize a bitmap for a CF_BITMAP-only producer.
		for _, id := range ids[:count] {
			if id == cfDibV5 {
				if p := mediaBytes(id, maxDIBBytes); len(p) > 0 {
					return id, p
				}
			}
		}
		return cfDib, mediaBytes(cfDib, maxDIBBytes)
	}
	return 0, nil
}

func ClipboardMedia(version int64) (ClipboardItem, bool) {
	if version < 0 {
		return ClipboardItem{}, false
	}
	id, p := readWindowsMedia(version)
	if len(p) == 0 || ClipboardVersion() != version {
		return ClipboardItem{}, false
	}
	var item ClipboardItem
	switch id {
	case cfDrop:
		item.Files = decodeDropFiles(p)
		if !localClipboardFiles(item.Files) {
			return ClipboardItem{}, false
		}
	case cfDib, cfDibV5:
		item.PNG = clipboardPNG(decodeDIB(p))
	default:
		item.PNG = clipboardPNG(decodeClipboardPNG(p))
	}
	if len(item.PNG) == 0 && len(item.Files) == 0 || ClipboardVersion() != version {
		return ClipboardItem{}, false
	}
	return item, true
}

func (b *clipboardBlock) media(data []byte) bool {
	if b.format == 0 || len(data) == 0 || clipboardMove.Find() != nil || !b.allocate(uintptr(len(data))) {
		return false
	}
	ptr, _, _ := winKernel.NewProc("GlobalLock").Call(b.handle)
	if ptr == 0 {
		return false
	}
	defer winKernel.NewProc("GlobalUnlock").Call(b.handle)
	clipboardMove.Call(ptr, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)))
	return true
}

func prepareMedia(blocks []clipboardBlock, item ClipboardItem) bool {
	register := func(name string) uintptr {
		id, _, _ := winUser.NewProc("RegisterClipboardFormatW").Call(uintptr(unsafe.Pointer(winString(name))))
		return id
	}
	// Set policy and origin before any user content. A partially published
	// clipboard must never cause a copy to bounce back to its source.
	for i, name := range []string{clipboardOrigin, "ExcludeClipboardContentFromMonitorProcessing",
		"CanIncludeInClipboardHistory", "CanUploadToCloudClipboard"} {
		blocks[i].format = register(name)
		if blocks[i].format == 0 || !blocks[i].allocate(4) {
			return false
		}
	}
	if len(item.Files) != 0 {
		if len(item.PNG) != 0 || !localClipboardFiles(item.Files) {
			return false
		}
		blocks[4].format = register(dropEffectName)
		blocks[5].format = cfDrop
		return blocks[4].media([]byte{1, 0, 0, 0}) && blocks[5].media(encodeDropFiles(item.Files))
	}
	img := decodeClipboardPNG(item.PNG)
	if img == nil {
		return false
	}
	blocks[4].format = register("PNG")
	blocks[5].format = cfDibV5
	return blocks[4].media(item.PNG) && blocks[5].media(encodeDIBV5(img))
}

func SetClipboardMedia(item ClipboardItem, expected int64) bool {
	w := trayWindow.Load()
	if w == 0 || expected < 0 || ClipboardVersion() != expected {
		return false
	}
	var blocks [6]clipboardBlock
	for i := range blocks {
		defer blocks[i].release()
	}
	if !prepareMedia(blocks[:], item) || !Unlocked() {
		return false
	}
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
	for i, b := range blocks {
		if ok, _, _ := set.Call(b.format, b.handle); ok == 0 {
			return false
		}
		blocks[i].handle = 0
	}
	return true
}
