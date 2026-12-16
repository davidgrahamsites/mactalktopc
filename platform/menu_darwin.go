package platform

/*
void gpMenuInstall(void);
void gpIndicator(int state);
void gpUnread(int count);
*/
import "C"

// Menu registers the local actions before Run starts the main thread event loop.
var menuHandler func(string)

func Menu(handler func(string)) { menuHandler = handler }

// Indicator can run on any goroutine. AppKit updates are confined to the main thread.
func Indicator(armed, sharing bool) {
	var state C.int
	if armed {
		state |= 1
	}
	if sharing {
		state |= 2
	}
	C.gpIndicator(state)
}

func Unread(count int) {
	C.gpUnread(C.int(unreadCount(count)))
}

//export goGlideMenu
func goGlideMenu(action C.int) {
	actions := [...]string{"open", "messages", "stop", "quit"}
	if menuHandler != nil && action >= 0 && int(action) < len(actions) {
		go menuHandler(actions[action])
	}
}
