package platform

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"unsafe"
)

var (
	winUser           = syscall.NewLazyDLL("user32.dll")
	winKernel         = syscall.NewLazyDLL("kernel32.dll")
	winGetMonitorInfo = winUser.NewProc("GetMonitorInfoW")
	winMonitorDPI     = syscall.NewLazyDLL("shcore.dll").NewProc("GetDpiForMonitor")
	winMetrics        = winUser.NewProc("GetSystemMetrics")
	winOpenDesktop    = winUser.NewProc("OpenInputDesktop")
	winGetObjectInfo  = winUser.NewProc("GetUserObjectInformationW")
	winCloseDesktop   = winUser.NewProc("CloseDesktop")
	winEnumCallback   = syscall.NewCallback(addMonitor)
)

func init() {
	// Make native coordinates physical on every Windows 11 display.
	winUser.NewProc("SetProcessDpiAwarenessContext").Call(^uintptr(3)) // PER_MONITOR_AWARE_V2
}

type winPoint struct{ X, Y int32 }
type winRect struct{ Left, Top, Right, Bottom int32 }
type monitorInfo struct {
	Size         uint32
	Bounds, Work winRect
	Flags        uint32
	Name         [32]uint16
}

func metric(idx uintptr) int {
	x, _, _ := winMetrics.Call(idx)
	return int(int32(x))
}

func addMonitor(monitor, _ uintptr, _ *winRect, result *[]Display) uintptr {
	var info monitorInfo
	info.Size = uint32(unsafe.Sizeof(info))
	ok, _, _ := winGetMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return 0
	}
	b := info.Bounds
	if b.Right <= b.Left || b.Bottom <= b.Top {
		return 1
	}
	var x, y uint32
	hr, _, _ := winMonitorDPI.Call(monitor, 0, uintptr(unsafe.Pointer(&x)), uintptr(unsafe.Pointer(&y)))
	if int32(hr) < 0 || x == 0 {
		x = 96
	}
	*result = append(*result, Display{
		ID: syscall.UTF16ToString(info.Name[:]), Primary: info.Flags&1 != 0,
		X: int(b.Left), Y: int(b.Top), W: int(b.Right - b.Left), H: int(b.Bottom - b.Top),
		Scale: int((x*100 + 48) / 96),
	})
	return 1
}

func Displays() []Display {
	var result []Display
	ok, _, _ := winUser.NewProc("EnumDisplayMonitors").Call(0, 0, winEnumCallback, uintptr(unsafe.Pointer(&result)))
	if ok == 0 {
		return nil
	}
	sort.Slice(result, func(i, j int) bool {
		a, b := result[i], result[j]
		if a.Primary != b.Primary {
			return a.Primary
		}
		return a.ID < b.ID
	})
	return result
}

// Unlocked fails closed on the sign-in desktop and secure UAC desktop.
func Unlocked() bool {
	d, _, _ := winOpenDesktop.Call(0, 0, 1) // DESKTOP_READOBJECTS
	if d == 0 {
		return false
	}
	defer winCloseDesktop.Call(d)
	var name [64]uint16
	var size uint32
	ok, _, _ := winGetObjectInfo.Call(d, 2, uintptr(unsafe.Pointer(&name)), unsafe.Sizeof(name), uintptr(unsafe.Pointer(&size))) // UOI_NAME
	return ok != 0 && strings.EqualFold(syscall.UTF16ToString(name[:]), "default")
}

// Open accepts only our loopback panel or a local inbox directory.
// ShellExecute receives one path/URL. No command interpreter is involved.
func Open(target string) error {
	u, err := url.Parse(target)
	if err != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" || u.User != nil {
		if !filepath.IsAbs(target) || strings.HasPrefix(target, "\\") {
			return errors.New("expected local directory or panel")
		}
		info, e := os.Stat(target)
		if e != nil || !info.IsDir() {
			return errors.New("inbox unavailable")
		}
	}
	p, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	r, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, 0, uintptr(unsafe.Pointer(p)), 0, 0, 1)
	if int32(r) <= 32 {
		return errors.New("Windows could not open the panel or inbox")
	}
	return nil
}
