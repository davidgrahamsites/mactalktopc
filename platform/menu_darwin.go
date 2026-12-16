package platform

/*
void gpMenuInstall(void);
void gpIndicator(int state);
void gpUnread(int count);
*/
import "C"

// Menu registers the local actions before Run starts the main thread event loop.
var menuHandler func(string)
var readMenuAddress func() string

func Menu(handler func(string)) { menuHandler = handler }

// MenuAddress registers a provider before Run. Query it on each menu opening
// so the displayed address follows the Mac when it changes networks.
func MenuAddress(read func() string) { readMenuAddress = read }

func menuAddressLabel() string {
	if readMenuAddress != nil {
		if addresses := readMenuAddress(); addresses != "" {
			return "Mac IPv4   " + addresses
		}
	}
	return "No private IPv4 address"
}

//export goGlideMenuAddress
func goGlideMenuAddress() *C.char {
	return C.CString(menuAddressLabel())
}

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
	runMenuCommand(int(action))
}

func runMenuCommand(action int) {
	actions := [...]string{"open", "messages", "stop", "update-check", "quit"}
	if menuHandler != nil && action >= 0 && action < len(actions) {
		go menuHandler(actions[action])
	}
}
