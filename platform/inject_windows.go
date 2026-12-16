package platform

import (
	"errors"
	"unsafe"
)

var winSendInput = winUser.NewProc("SendInput")

// Windows amd64 and arm64 INPUT use an 8-byte aligned, 32-byte union.
type winInput struct {
	Kind uint32
	_    uint32
	Data [4]uint64
}
type mouseInput struct {
	X, Y              int32
	Data, Flags, Time uint32
	Extra             uintptr
}
type keyboardInput struct {
	Virtual, Scan uint16
	Flags, Time   uint32
	Extra         uintptr
}

const glideTag uintptr = 0x474c4450

// Aim at the center of the requested pixel's normalized interval.
// Keep signed desktop offsets until subtraction.
func normalizePixel(v, base, size int) (int32, bool) {
	if size < 1 || size > 65536 || v < base || v >= base+size {
		return 0, false
	}
	return int32(((v-base)*65536 + 32768) / size), true
}

func Inject(e Event) error {
	if !Unlocked() {
		return errors.New("Windows desktop locked")
	}
	var input winInput
	m := (*mouseInput)(unsafe.Pointer(&input.Data))
	m.Extra = glideTag
	switch e.Kind {
	case "move":
		x, okX := normalizePixel(e.X, metric(76), metric(78)) // SM_XVIRTUALSCREEN, SM_CXVIRTUALSCREEN
		y, okY := normalizePixel(e.Y, metric(77), metric(79))
		if !okX || !okY {
			return errors.New("point outside desktop")
		}
		m.X, m.Y = x, y
		m.Flags = 0x8000 | 0x4000 | 0x1 // ABSOLUTE, VIRTUALDESK, MOVE
	case "button":
		if e.Button < 1 || e.Button > 3 {
			return errors.New("unknown button")
		}
		m.Flags = 2 << (2 * (e.Button - 1))
		if !e.Down {
			m.Flags <<= 1
		}
	case "wheel":
		m.Flags = 0x0800
		m.Data = uint32(max(-100, min(100, e.DY)) * 120)
	case "key":
		if e.Key <= 0 || e.Key >= len(scanForUsage) || scanForUsage[e.Key] == 0 {
			return errors.New("unknown key position")
		}
		input.Kind = 1
		k := (*keyboardInput)(unsafe.Pointer(&input.Data))
		scan := scanForUsage[e.Key]
		k.Scan = scan & 0xff
		k.Flags = 8 | uint32(scan>>8) // KEYEVENTF_SCANCODE and optional EXTENDEDKEY
		if !e.Down {
			k.Flags |= 2
		}
		k.Extra = glideTag
	default:
		return errors.New("unrecognized input")
	}
	n, _, _ := winSendInput.Call(1, uintptr(unsafe.Pointer(&input)), unsafe.Sizeof(input))
	if n != 1 {
		return errors.New("Windows refused input. Use a standard desktop window")
	}
	return nil
}
