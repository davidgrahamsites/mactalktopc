package platform

/*
#include <stdint.h>
#include <stdlib.h>
int64_t gpClipboardVersion(void);
int gpClipboardText(int64_t version, unsigned char *bytes, int capacity);
int gpSetClipboardText(char *text, char *origin, int64_t expected);
*/
import "C"
import "unsafe"

// Call from the clipboard worker without holding session or input locks.
func ClipboardVersion() int64 { return int64(C.gpClipboardVersion()) }

func ClipboardText(version int64) (string, bool) {
	if version < 0 {
		return "", false
	}
	var buf [clipboardLimit]byte
	n := int(C.gpClipboardText(C.int64_t(version), (*C.uchar)(unsafe.Pointer(&buf[0])), C.int(len(buf))))
	if n <= 0 || n > len(buf) {
		return "", false
	}
	s := string(buf[:n])
	if !plainTextAllowed(s) {
		return "", false
	}
	return s, true
}

// A single unknown flavor can mark protected or transient content. Permit
// common alternate text representations but read only NSPasteboardTypeString.
func textFlavor(typ string) bool {
	switch typ {
	case "public.url", "public.url-name", "Apple URL pasteboard type", "Apple URL name pasteboard type",
		"public.utf8-plain-text", "public.utf16-plain-text", "public.utf16-external-plain-text",
		"public.plain-text", "NSStringPboardType", "public.html", "NSHTMLPboardType",
		"public.rtf", "NSRTFPboardType", "public.utf8-tab-separated-values-text",
		"NeXT Rich Text Format v1.0 pasteboard type", "Apple HTML pasteboard type",
		"NeXT plain ascii pasteboard type", "WebSmartPastePboardType", "org.webkit.smart-paste":
		return true
	}
	return false
}

//export goGlideTextFlavor
func goGlideTextFlavor(typ *C.char) C.int {
	if textFlavor(C.GoString(typ)) {
		return 1
	}
	return 0
}

func SetClipboardText(text string, expected int64) bool {
	if expected < 0 || !plainTextAllowed(text) {
		return false
	}
	value, origin := C.CString(text), C.CString(clipboardOrigin)
	defer C.free(unsafe.Pointer(value))
	defer C.free(unsafe.Pointer(origin))
	return C.gpSetClipboardText(value, origin, C.int64_t(expected)) != 0
}
