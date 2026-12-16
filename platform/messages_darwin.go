package platform

/*
#cgo LDFLAGS: -framework WebKit
#include <stdlib.h>
void gpShowMessages(const char *url);
*/
import "C"

import "unsafe"

func openMessages(target string) error {
	p := C.CString(target)
	defer C.free(unsafe.Pointer(p))
	C.gpShowMessages(p)
	return nil
}
