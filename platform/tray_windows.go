package platform

import (
	"runtime"
	"strconv"
	"sync/atomic"
	"syscall"
	"unsafe"
)

const (
	displayMessage = 0x8003
	trayCallback   = 0x8004
	trayRefresh    = 0x8005
)

var (
	trayWindow  atomic.Uintptr
	trayFlags   atomic.Uint32
	trayUnread  atomic.Int32
	trayCommand func(string)
	postWindow  = winUser.NewProc("PostMessageW")
	notifyIcon  = syscall.NewLazyDLL("shell32.dll").NewProc("Shell_NotifyIconW")
)

// Menu is configured before Run. Keep all shell and popup operations off
// the input-hook thread, including when the user leaves the menu open.
func Menu(handler func(string)) { trayCommand = handler }

// Only the Mac displays its address in the menu.
func MenuAddress(func() string) {}

func Indicator(armed, sharing bool) {
	var bits uint32
	if armed {
		bits |= 1
	}
	if sharing {
		bits |= 2
	}
	if trayFlags.Swap(bits) != bits {
		refreshTray()
	}
}

func Unread(count int) {
	n := int32(unreadCount(count))
	if trayUnread.Swap(n) != n {
		refreshTray()
	}
}

func refreshTray() {
	if w := trayWindow.Load(); w != 0 {
		postWindow.Call(w, trayRefresh, 0, 0)
	}
}

func trayBadge() string {
	switch n := trayUnread.Load(); n {
	case 0:
		return ""
	case 100:
		return "99+"
	default:
		return strconv.Itoa(int(n))
	}
}

type windowClass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClassExtra, WindowExtra            int32
	Instance, Icon, Cursor, Background uintptr
	MenuName, ClassName                *uint16
	SmallIcon                          uintptr
}

// NOTIFYICONDATAW on Windows 11, with its complete version 4 layout.
type trayIcon struct {
	Size                uint32
	Window              uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, Mask         uint32
	Info                [256]uint16
	Version             uint32
	Title               [64]uint16
	InfoFlags           uint32
	GUID                [16]byte
	BalloonIcon         uintptr
}

type tray struct {
	item              trayIcon
	standard, badged  uintptr
	taskbarCreated    uintptr
	installed, modern bool
}

func winString(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

func (t *tray) notify(op uintptr) bool {
	ok, _, _ := notifyIcon.Call(op, uintptr(unsafe.Pointer(&t.item)))
	return ok != 0
}

func (t *tray) refresh() {
	if t.item.Icon == 0 {
		return
	}
	labels := [4]string{"Local control", "Control allowed", "Sharing screen", "Sharing screen and control allowed"}
	tip := "Glidepair • " + labels[trayFlags.Load()&3]
	t.item.Icon = t.standard
	if n := trayBadge(); n != "" {
		tip += " • " + n + " unread"
		if t.badged != 0 {
			t.item.Icon = t.badged
		}
	}
	s, _ := syscall.UTF16FromString(tip)
	copy(t.item.Tip[:], s)
	if t.installed && t.notify(1) {
		return
	} // NIM_MODIFY
	t.installed = t.notify(0) // NIM_ADD
	if t.installed {
		t.item.Version = 4
		t.modern = t.notify(4) // NIM_SETVERSION
	}
}

func (t *tray) popup(w, at uintptr) {
	menu, _, _ := winUser.NewProc("CreatePopupMenu").Call()
	if menu == 0 {
		return
	}
	defer winUser.NewProc("DestroyMenu").Call(menu)
	add := winUser.NewProc("AppendMenuW")
	messages := "Messages"
	if n := trayBadge(); n != "" {
		messages += " (" + n + ")"
	}
	for i, title := range []string{"Open Glidepair", messages, "Stop control and sharing", "Check for updates…", "Quit Glidepair"} {
		if i == 2 || i == 3 {
			add.Call(menu, 0x800, 0, 0)
		} // MF_SEPARATOR
		add.Call(menu, 0, uintptr(i+1), uintptr(unsafe.Pointer(winString(title))))
	}
	x, y := int32(int16(at)), int32(int16(at>>16))
	if !t.modern || (x == -1 && y == -1) {
		var pt winPoint
		getCursor.Call(uintptr(unsafe.Pointer(&pt)))
		x, y = pt.X, pt.Y
	}
	winUser.NewProc("SetForegroundWindow").Call(w)
	// TPM_RETURNCMD | TPM_NONOTIFY | TPM_RIGHTBUTTON
	cmd, _, _ := winUser.NewProc("TrackPopupMenu").Call(menu, 0x182, uintptr(x), uintptr(y), 0, w, 0)
	postWindow.Call(w, 0, 0, 0)
	switch cmd {
	case 1:
		go trayCommand("open")
	case 2:
		go trayCommand("messages")
	case 3:
		go trayCommand("stop")
	case 4:
		go trayCommand("update-check")
	case 5:
		t.notify(2)
		t.installed = false
		winUser.NewProc("DestroyWindow").Call(w)
		go trayCommand("quit")
	default:
		t.notify(3) // NIM_SETFOCUS
	}
}

func (t *tray) dispatch(w, msg, wp, lp uintptr) uintptr {
	switch {
	case msg == 0x7e: // WM_DISPLAYCHANGE
		if thread := hookThread.Load(); thread != 0 {
			postThread.Call(uintptr(thread), displayMessage, 0, 0)
		}
	case msg == trayRefresh:
		t.refresh()
	case msg == t.taskbarCreated && msg != 0: // Restore after Explorer restarts.
		t.installed = false
		t.refresh()
	case msg == trayCallback:
		event := lp & 0xffff
		if event == 0x400 || event == 0x401 || (!t.modern && event == 0x202) {
			go trayCommand("open")
		}
		if event == 0x7b || (!t.modern && event == 0x205) {
			t.popup(w, wp)
		}
	case msg == 2: // WM_DESTROY
		trayWindow.Store(0)
		if t.installed {
			t.notify(2)
		}
		winUser.NewProc("PostQuitMessage").Call(0)
	default:
		ret, _, _ := winUser.NewProc("DefWindowProcW").Call(w, msg, wp, lp)
		return ret
	}
	return 0
}

func runTray(module uintptr) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var t tray
	t.taskbarCreated, _, _ = winUser.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(winString("TaskbarCreated"))))
	// RT_GROUP_ICON (14), ID 1, is built from the same artwork as the Mac.
	icon, _, _ := winUser.NewProc("LoadImageW").Call(module, 1, 1, uintptr(metric(49)), uintptr(metric(50)), 0x8000) // IMAGE_ICON, LR_SHARED
	t.standard, t.badged = icon, unreadIcon(icon)
	if t.badged != 0 {
		defer winUser.NewProc("DestroyIcon").Call(t.badged)
	}
	name := winString("GlidepairDesktop")
	class := windowClass{Instance: module, ClassName: name, Proc: syscall.NewCallback(t.dispatch), Icon: icon, SmallIcon: icon}
	class.Size = uint32(unsafe.Sizeof(class))
	atom, _, _ := winUser.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&class)))
	if atom == 0 {
		return
	}
	defer winUser.NewProc("UnregisterClassW").Call(atom, module)
	// A hidden top-level window receives display and taskbar broadcasts.
	w, _, _ := winUser.NewProc("CreateWindowExW").Call(0, atom, uintptr(unsafe.Pointer(name)), 0x80000000, 0, 0, 0, 0, 0, 0, module, 0)
	if w == 0 {
		return
	}
	t.item = trayIcon{Size: uint32(unsafe.Sizeof(trayIcon{})), Window: w, ID: 1, Flags: 0x87, Callback: trayCallback, Icon: icon}
	trayWindow.Store(w)
	t.refresh()
	var msg winMessage
	get := winUser.NewProc("GetMessageW")
	dispatch := winUser.NewProc("DispatchMessageW")
	for {
		ok, _, _ := get.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ok) <= 0 {
			return
		}
		dispatch.Call(uintptr(unsafe.Pointer(&msg)))
	}
}
