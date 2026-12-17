package platform

import "unsafe"

var (
	getPhysical = winUser.NewProc("GetPhysicalCursorPos")
	getClip     = winUser.NewProc("GetClipCursor")
	asyncKey    = winUser.NewProc("GetAsyncKeyState")
	scanVirtual = winUser.NewProc("MapVirtualKeyW")
	awareness   = winUser.NewProc("GetThreadDpiAwarenessContext")
	sameDPI     = winUser.NewProc("AreDpiAwarenessContextsEqual")
)

// Windows never needs a corrective warp.
var pinSource func(pointerPosition) bool

// Windows keeps the prior physical point by rejecting the low-level mouse
// event. ShowCursor is local to a GUI thread. Do not change other apps' cursors.
func refreshForwarding() {}

func readPointer() (pointerPosition, bool) {
	if !Ready() {
		return pointerPosition{}, false
	}
	var p winPoint
	ok, _, _ := getPhysical.Call(uintptr(unsafe.Pointer(&p)))
	return pointerPosition{float64(p.X), float64(p.Y)}, ok != 0
}

func canLand(e Event) bool {
	dpi, _, _ := awareness.Call()
	correct, _, _ := sameDPI.Call(dpi, ^uintptr(3)) // PER_MONITOR_AWARE_V2
	if correct == 0 {
		return false
	}
	var clip winRect
	ok, _, _ := getClip.Call(uintptr(unsafe.Pointer(&clip)))
	return ok != 0 && e.X >= int(clip.Left) && e.X < int(clip.Right) && e.Y >= int(clip.Top) && e.Y < int(clip.Bottom)
}

// Check only physical mouse buttons and modifier keys. Use the high bit,
// which reports a current hold, never the unreliable recent-press bit.
func InputNeutral() bool {
	if _, ok := readPointer(); !ok {
		return false
	}
	for _, vk := range [...]uintptr{
		1, 2, 4, 5, 6, // left, right, middle and two side buttons
		0xA0, 0xA1, 0xA2, 0xA3, 0xA4, 0xA5, 0x5B, 0x5C, // Shift, Ctrl, Alt and Windows
	} {
		state, _, _ := asyncKey.Call(vk)
		if state&0x8000 != 0 {
			return false
		}
	}
	return Unlocked()
}

// Released resolves only the scan code (or physical button) of one refused
// release. Unknown mappings and protected desktops cannot confirm recovery.
func Released(e Event) bool {
	if e.Down {
		return false
	}
	var vk uintptr
	switch e.Kind {
	case "button":
		if e.Button < 1 || e.Button > 3 {
			return false
		}
		vk = [...]uintptr{0, 1, 2, 4}[e.Button]
	case "key":
		if e.Key <= 0 || e.Key >= len(scanForUsage) || scanForUsage[e.Key] == 0 {
			return false
		}
		scan := uintptr(scanForUsage[e.Key])
		if scan&0x100 != 0 {
			scan = 0xe000 | (scan & 0xff)
		}
		vk, _, _ = scanVirtual.Call(scan, 3) // MAPVK_VSC_TO_VK_EX
		if vk == 0 || vk > 0xff {
			return false
		}
	default:
		return false
	}
	if _, ok := readPointer(); !ok {
		return false
	}
	state, _, _ := asyncKey.Call(vk)
	return state&0x8000 == 0 && Unlocked()
}
