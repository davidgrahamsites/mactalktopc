package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
	"unsafe"
)

var messageHost struct {
	sync.Mutex
	starting bool
	window   uintptr
}

// Track only a newly opened app window. In particular, an old window from a
// previous Glidepair session has an expired token and must not be reused.
func messageWindows() map[uintptr]bool {
	windows := make(map[uintptr]bool)
	class, title := winString("Chrome_WidgetWin_1"), winString("Glidepair Messages")
	find := winUser.NewProc("FindWindowExW")
	var w uintptr
	for {
		w, _, _ = find.Call(0, w, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)))
		if w == 0 || windows[w] {
			return windows
		}
		windows[w] = true
	}
}

func findNewWindow(before map[uintptr]bool) {
	var found uintptr
	defer func() {
		messageHost.Lock()
		messageHost.window, messageHost.starting = found, false
		messageHost.Unlock()
	}()
	for n := 0; n < 40; n++ {
		time.Sleep(150 * time.Millisecond)
		for w := range messageWindows() {
			if !before[w] {
				found = w
				return
			}
		}
	}
}

func openMessages(target string) error {
	messageHost.Lock()
	defer messageHost.Unlock()
	if messageHost.starting {
		return nil
	}
	before := messageWindows()
	if w := messageHost.window; before[w] {
		if minimized, _, _ := winUser.NewProc("IsIconic").Call(w); minimized != 0 {
			winUser.NewProc("ShowWindowAsync").Call(w, 9) // SW_RESTORE
		}
		winUser.NewProc("SetForegroundWindow").Call(w)
		return nil
	}
	// Use the installed system browser directly. Never search the working
	// directory, run a shell, or hand a message body to a command line.
	for _, name := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		root := os.Getenv(name)
		if !filepath.IsAbs(root) {
			continue
		}
		edge := filepath.Join(root, "Microsoft", "Edge", "Application", "msedge.exe")
		cmd := exec.Command(edge, "--app="+target, "--window-size=930,680")
		if err := cmd.Start(); err == nil {
			cmd.Process.Release()
			messageHost.starting = true
			go findNewWindow(before)
			return nil
		}
	}
	return Open(target)
}
