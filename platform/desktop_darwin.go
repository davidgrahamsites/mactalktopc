package platform

/*
#cgo LDFLAGS: -framework AppKit -framework ApplicationServices -framework Carbon -framework ScreenCaptureKit -framework ImageIO
#include <stdlib.h>
#include <stdint.h>
typedef struct { uint32_t id; int x,y,w,h,primary,scale; } GlideScreen;
enum { GPStop, GPMove, GPButton, GPWheel, GPKey };
typedef struct { int protectedSession, running, accessibility, monitoring, post; } GPInputAccess;
GPInputAccess gpInputAccess(void);
void gpRun(void);
int gpReady(void);
void gpRequest(void);
int gpUnlocked(void);
int gpDisplays(GlideScreen *out, int count);
int gpInject(int kind, int x, int y, int value, int down);
void *gpCapture(int *length);
*/
import "C"

import (
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
)

var onPhysical func(Event) bool

// Run belongs on the original locked OS thread. Only the main run loop calls back.
func Run(handler func(Event) bool) {
	onPhysical = handler
	C.gpRun()
}

func Ready() bool    { return C.gpReady() != 0 }
func Request()       { C.gpRequest() }
func Unlocked() bool { return C.gpUnlocked() != 0 }

func readInputAccess() inputAccess {
	a := C.gpInputAccess()
	return inputAccess{
		protected: a.protectedSession != 0, running: a.running != 0,
		needAccessibility: a.accessibility == 0, needMonitor: a.monitoring == 0, needPost: a.post == 0,
	}
}

func Displays() []Display {
	var screens [32]C.GlideScreen
	count := int(C.gpDisplays(&screens[0], C.int(len(screens))))
	if count <= 0 {
		return nil
	}
	out := make([]Display, 0, count)
	for _, d := range screens[:count] {
		out = append(out, Display{ID: strconv.FormatUint(uint64(d.id), 10), X: int(d.x), Y: int(d.y), W: int(d.w), H: int(d.h), Primary: d.primary != 0, Scale: int(d.scale)})
	}
	return out
}

//export goGlideEvent
func goGlideEvent(kind, x, y, dx, dy, value, down C.int) C.int {
	e := Event{X: int(x), Y: int(y), DX: int(dx), DY: int(dy), Down: down != 0}
	switch kind {
	case C.GPMove:
		e.Kind = "move"
	case C.GPButton:
		e.Kind = "button"
		e.Button = int(value)
	case C.GPWheel:
		e.Kind = "wheel"
	case C.GPKey:
		if value < 0 || int(value) >= len(macToUSB) || macToUSB[value] == 0 {
			return 0
		}
		e.Kind = "key"
		e.Key = int(macToUSB[value])
	default:
		e.Kind = "stop"
	}
	if onPhysical != nil && onPhysical(e) {
		return 1
	}
	return 0
}

var postMu sync.Mutex

func Inject(e Event) error {
	kind, value, down := 0, 0, 0
	if e.Down {
		down = 1
	}
	switch e.Kind {
	case "move":
		kind = C.GPMove
		if e.X < -1<<24 || e.X > 1<<24 || e.Y < -1<<24 || e.Y > 1<<24 {
			return errors.New("invalid pointer position")
		}
	case "button":
		if e.Button < 1 || e.Button > 3 {
			return errors.New("invalid mouse button")
		}
		kind, value = C.GPButton, e.Button
	case "wheel":
		kind, value = C.GPWheel, max(-120, min(e.DY, 120))
	case "key":
		code, ok := usbToMac[e.Key]
		if !ok {
			return errors.New("unsupported Mac key")
		}
		kind, value = C.GPKey, code
	default:
		return errors.New("invalid input type")
	}
	postMu.Lock()
	defer postMu.Unlock()
	if C.gpInject(C.int(kind), C.int(e.X), C.int(e.Y), C.int(value), C.int(down)) == 0 {
		return errors.New("Mac input unavailable. Check Accessibility and Input Monitoring")
	}
	return nil
}

// Capture is called only during an explicit primary display share.
func Capture() ([]byte, error) {
	var n C.int
	p := C.gpCapture(&n)
	if p == nil {
		return nil, errors.New("Mac capture unavailable. Check Screen Recording permission and unlock the display")
	}
	defer C.free(p)
	return C.GoBytes(p, n), nil
}

// Open accepts a locally generated panel URL or a local inbox directory.
func Open(target string) error {
	u, err := url.Parse(target)
	if err == nil && u.Scheme == "http" && u.Hostname() == "127.0.0.1" && u.User == nil {
		return exec.Command("/usr/bin/open", target).Run()
	}
	if filepath.IsAbs(target) {
		if info, err := os.Stat(target); err == nil && info.IsDir() {
			return exec.Command("/usr/bin/open", target).Run()
		}
	}
	return errors.New("expected a local panel address or inbox folder")
}
