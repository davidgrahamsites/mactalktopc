package platform

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"runtime"
	"syscall"
	"unsafe"
)

var winGDI = syscall.NewLazyDLL("gdi32.dll")
var captureFailed = errors.New("Windows primary display capture unavailable")

type bitmapHeader struct {
	Size                             uint32
	Width, Height                    int32
	Planes, Depth                    uint16
	Compression, ImageSize           uint32
	PixelsPerMeterX, PixelsPerMeterY int32
	Used, Important                  uint32
}

func Capture() ([]byte, error) {
	im, err := copyPrimary()
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err = jpeg.Encode(&out, im, &jpeg.Options{Quality: 76}); err != nil {
		return nil, err
	}
	if !Unlocked() {
		return nil, captureFailed
	}
	return out.Bytes(), nil
}

// Copy only the primary monitor to a bounded top-down DIB. The desktop DC
// must be released on the same Windows thread that acquired it.
func copyPrimary() (*image.RGBA, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if !Unlocked() {
		return nil, captureFailed
	}
	w, h := metric(0), metric(1) // SM_CXSCREEN, SM_CYSCREEN
	if w < 1 || h < 1 {
		return nil, captureFailed
	}
	outW := min(w, 1280)
	outH := max(1, (h*outW+w/2)/w)
	if outH > 1920 {
		outH = 1920
		outW = max(1, (w*outH+h/2)/h)
	}
	screen, _, _ := winUser.NewProc("GetDC").Call(0)
	if screen == 0 {
		return nil, captureFailed
	}
	defer winUser.NewProc("ReleaseDC").Call(0, screen)
	mem, _, _ := winGDI.NewProc("CreateCompatibleDC").Call(screen)
	if mem == 0 {
		return nil, captureFailed
	}
	defer winGDI.NewProc("DeleteDC").Call(mem)
	var bits *byte
	header := bitmapHeader{Width: int32(outW), Height: -int32(outH), Planes: 1, Depth: 32}
	header.Size = uint32(unsafe.Sizeof(header))
	bmp, _, _ := winGDI.NewProc("CreateDIBSection").Call(screen, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 {
		return nil, captureFailed
	}
	defer winGDI.NewProc("DeleteObject").Call(bmp)
	if bits == nil {
		return nil, captureFailed
	}
	selectObject := winGDI.NewProc("SelectObject")
	old, _, _ := selectObject.Call(mem, bmp)
	if old == 0 || old == ^uintptr(0) {
		return nil, captureFailed
	}
	defer selectObject.Call(mem, old)
	winGDI.NewProc("SetStretchBltMode").Call(mem, 4) // HALFTONE
	winGDI.NewProc("SetBrushOrgEx").Call(mem, 0, 0, 0)
	ok, _, _ := winGDI.NewProc("StretchBlt").Call(mem, 0, 0, uintptr(outW), uintptr(outH), screen, 0, 0, uintptr(w), uintptr(h), 0x40cc0020) // SRCCOPY | CAPTUREBLT
	if ok == 0 {
		return nil, captureFailed
	}
	flushed, _, _ := winGDI.NewProc("GdiFlush").Call()
	if flushed == 0 || metric(0) != w || metric(1) != h || !Unlocked() {
		return nil, captureFailed
	}
	im := image.NewRGBA(image.Rect(0, 0, outW, outH))
	src := unsafe.Slice(bits, len(im.Pix))
	for n := 0; n < len(src); n += 4 {
		im.Pix[n+0], im.Pix[n+1], im.Pix[n+2], im.Pix[n+3] = src[n+2], src[n+1], src[n], 255
	}
	return im, nil
}
