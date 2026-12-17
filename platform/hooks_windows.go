package platform

import (
	"runtime"
	"sync/atomic"
	"syscall"
	"unsafe"
)

type hookMouse struct {
	Where             winPoint
	Data, Flags, Time uint32
	Extra             uintptr
}

type hookKeyboard struct {
	Virtual, Scan, Flags, Time uint32
	Extra                      uintptr
}

type winMessage struct {
	Window  uintptr
	ID      uint32
	W, L    uintptr
	Time    uint32
	Cursor  winPoint
	Private uint32
}

const (
	reinstallMessage = 0x8001
	desktopSwitch    = 0x0020
)

var (
	hookThread atomic.Uint32
	hookReady  atomic.Bool
	postThread = winUser.NewProc("PostThreadMessageW")
	getCursor  = winUser.NewProc("GetCursorPos")
	nextHook   = winUser.NewProc("CallNextHookEx")
)

func Ready() bool { return hookReady.Load() && Unlocked() }
func readInputAccess() inputAccess {
	return inputAccess{protected: !Unlocked(), running: hookReady.Load()}
}

func Request() {
	if id := hookThread.Load(); id != 0 {
		postThread.Call(uintptr(id), reinstallMessage, 0, 0)
	}
}

// Only the message-loop thread owns the wheel remainder. Never carry a
// partial wheel step across a handoff.
type physicalInput struct {
	handle     func(Event) bool
	wheelOwner *pointerHold
	wheel      int
}

func (p *physicalInput) stop() {
	SetForwarding(false)
	p.wheelOwner = nil
	p.wheel = 0
	p.handle(Event{Kind: "stop"})
}

func (p *physicalInput) keyboard(code, msg uintptr, d *hookKeyboard) uintptr {
	if code == 0 && d.Flags&0x10 == 0 && d.Extra != glideTag && d.Scan < 256 {
		scan := d.Scan | ((d.Flags & 1) << 8)
		if u := usageForScan[scan]; u != 0 {
			down := msg == 0x100 || msg == 0x104
			if p.handle(Event{Kind: "key", Key: int(u), Down: down}) {
				return 1
			}
		}
	}
	r, _, _ := nextHook.Call(0, code, msg, uintptr(unsafe.Pointer(d)))
	return r
}

func (p *physicalInput) mouse(code, msg uintptr, d *hookMouse) uintptr {
	if code == 0 && d.Flags&1 == 0 && d.Extra != glideTag && p.routeMouse(msg, d) {
		return 1
	}
	r, _, _ := nextHook.Call(0, code, msg, uintptr(unsafe.Pointer(d)))
	return r
}

func (p *physicalInput) routeMouse(msg uintptr, d *hookMouse) bool {
	e := Event{X: int(d.Where.X), Y: int(d.Where.Y)}
	switch msg {
	case 0x200: // WM_MOUSEMOVE. The hook runs before the desktop cursor moves.
		var old winPoint
		if ok, _, _ := getPhysical.Call(uintptr(unsafe.Pointer(&old))); ok == 0 {
			p.stop()
			return false
		}
		e = windowsMove(e.X, e.Y, int(old.X), int(old.Y))
		// Consume the first outward step before it lands. This leaves the
		// source inside the edge and preserves the next signed delta.
		return p.handle(e) || sender.hold.Load() != nil
	case 0x201, 0x202, 0x204, 0x205, 0x207, 0x208:
		e.Kind = "button"
		e.Button = int((msg-0x201)/3) + 1
		e.Down = (msg-0x201)%3 == 0
	case 0x20a:
		owner := sender.hold.Load()
		if owner != p.wheelOwner {
			p.wheelOwner, p.wheel = owner, 0
		}
		p.wheel += int(int16(d.Data >> 16))
		e.Kind = "wheel"
		e.DY = p.wheel / 120
		p.wheel %= 120
		if e.DY == 0 {
			return owner != nil
		}
	default:
		return false
	}
	return p.handle(e)
}

func Run(handler func(Event) bool) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer watchSource(handler)()
	var msg winMessage
	winUser.NewProc("PeekMessageW").Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 0)
	thread, _, _ := winKernel.NewProc("GetCurrentThreadId").Call()
	hookThread.Store(uint32(thread))
	defer hookThread.Store(0)
	p := &physicalInput{handle: handler}
	mouseCallback := syscall.NewCallback(p.mouse)
	keyCallback := syscall.NewCallback(p.keyboard)
	onDesktop := syscall.NewCallback(func(_, _, _, _, _, _, _ uintptr) uintptr { p.stop(); return 0 })
	switchHook, _, _ := winUser.NewProc("SetWinEventHook").Call(desktopSwitch, desktopSwitch, 0, onDesktop, 0, 0, 0)
	if switchHook != 0 {
		defer winUser.NewProc("UnhookWinEvent").Call(switchHook)
	}
	module, _, _ := winKernel.NewProc("GetModuleHandleW").Call(0)
	install := winUser.NewProc("SetWindowsHookExW")
	remove := winUser.NewProc("UnhookWindowsHookEx")
	var mouse, keyboard uintptr
	cleanup := func() {
		hookReady.Store(false)
		if mouse != 0 {
			remove.Call(mouse)
			mouse = 0
		}
		if keyboard != 0 {
			remove.Call(keyboard)
			keyboard = 0
		}
	}
	defer cleanup()
	start := func() {
		mouse, _, _ = install.Call(14, mouseCallback, module, 0)  // WH_MOUSE_LL
		keyboard, _, _ = install.Call(13, keyCallback, module, 0) // WH_KEYBOARD_LL
		if mouse == 0 || keyboard == 0 {
			cleanup()
			return
		}
		hookReady.Store(true)
	}
	start()
	if trayCommand != nil {
		go runTray(module)
	}
	get := winUser.NewProc("GetMessageW")
	dispatch := winUser.NewProc("DispatchMessageW")
	for {
		ok, _, _ := get.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ok) <= 0 {
			p.stop()
			return
		}
		switch msg.ID {
		case displayMessage:
			p.stop()
		case reinstallMessage:
			p.stop()
			cleanup()
			start()
		default:
			dispatch.Call(uintptr(unsafe.Pointer(&msg)))
		}
	}
}
