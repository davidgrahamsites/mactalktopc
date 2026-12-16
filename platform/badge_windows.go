package platform

import (
	"syscall"
	"unsafe"
)

// Make one private copy of Glidepair's tray artwork with a red unread dot.
// The shell still gets the count in text if the icon format is unavailable.
func unreadIcon(icon uintptr) uintptr {
	if icon == 0 {
		return 0
	}
	var info struct {
		Icon, HotX, HotY uint32
		Mask, Color      uintptr
	}
	ok, _, _ := winUser.NewProc("GetIconInfo").Call(icon, uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return 0
	}
	gdi := syscall.NewLazyDLL("gdi32.dll")
	defer gdi.NewProc("DeleteObject").Call(info.Mask)
	if info.Color == 0 {
		return 0
	}
	defer gdi.NewProc("DeleteObject").Call(info.Color)
	dc, _, _ := winUser.NewProc("GetDC").Call(0)
	if dc == 0 {
		return 0
	}
	defer winUser.NewProc("ReleaseDC").Call(0, dc)
	var dib struct {
		Size                                             uint32
		W, H                                             int32
		Planes, Depth                                    uint16
		Compression, Bytes, X, Y, Used, Important, Color uint32
	}
	dib.Size = 40 // BITMAPINFOHEADER
	get := gdi.NewProc("GetDIBits")
	ok, _, _ = get.Call(dc, info.Color, 0, 0, 0, uintptr(unsafe.Pointer(&dib)), 0)
	if ok == 0 || dib.W < 12 || dib.W != dib.H || dib.W > 256 || dib.Depth != 32 {
		return 0
	}
	size := int(dib.W)
	pixels := make([]uint32, size*size)
	dib.Compression, dib.H = 0, -dib.H // BI_RGB, top-down
	rows, _, _ := get.Call(dc, info.Color, 0, uintptr(size), uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&dib)), 0)
	if rows != uintptr(size) {
		return 0
	}
	r := size / 5
	for y := 0; y <= 2*r; y++ {
		for x := 0; x <= 2*r; x++ {
			d2 := (x-r)*(x-r) + (y-r)*(y-r)
			pos := y*size + size - x - 1
			if d2 <= (r-1)*(r-1) {
				pixels[pos] = 0xfff04158
			} else if d2 <= r*r {
				pixels[pos] = 0xffffffff
			}
		}
	}
	rows, _, _ = gdi.NewProc("SetDIBits").Call(dc, info.Color, 0, uintptr(size), uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&dib)), 0)
	if rows != uintptr(size) {
		return 0
	}
	copy, _, _ := winUser.NewProc("CreateIconIndirect").Call(uintptr(unsafe.Pointer(&info)))
	return copy
}
