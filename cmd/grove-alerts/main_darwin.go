package main

/*
#cgo LDFLAGS: -framework AppKit -framework UserNotifications
#include <stdlib.h>
void runAlerts(const char *identifier, const char *title, const char *body);
*/
import "C"

import (
	"os"
	"runtime"
	"strconv"
	"unsafe"
)

func init() { runtime.LockOSThread() }

func alertAccount(id string) int {
	switch id {
	case "1.failure", "1.conflicts":
		return 1
	case "2.failure", "2.conflicts":
		return 2
	}
	return 0
}

//export accountForAlert
func accountForAlert(id *C.char) C.int { return C.int(alertAccount(C.GoString(id))) }

func alertText(id, op string) (string, string, bool) {
	account := alertAccount(id)
	if account == 0 {
		return "", "", false
	}
	suffix := " · Account " + strconv.Itoa(account)
	switch op {
	case "clear":
		return "", "", true
	case "failure":
		if id[2:] == "failure" {
			return "Grove sync failed" + suffix, "Open Grove to check sync status and recovery.", true
		}
	case "authorization":
		if id[2:] == "failure" {
			return "Grove needs Google Drive access" + suffix, "Check your Google authorization in Grove.", true
		}
	case "conflicts":
		if id[2:] == "conflicts" {
			return "Grove found conflicting changes" + suffix, "Open Grove to review unresolved conflicts.", true
		}
	}
	return "", "", false
}

func main() {
	if len(os.Args) == 1 {
		// LaunchServices starts the helper without arguments for a notification click.
		C.runAlerts(nil, nil, nil)
		return
	}
	if len(os.Args) != 3 {
		os.Exit(2)
	}
	title, body, ok := alertText(os.Args[1], os.Args[2])
	if !ok {
		os.Exit(2)
	}
	id, t, b := C.CString(os.Args[1]), C.CString(title), C.CString(body)
	defer C.free(unsafe.Pointer(id))
	defer C.free(unsafe.Pointer(t))
	defer C.free(unsafe.Pointer(b))
	C.runAlerts(id, t, b)
}
