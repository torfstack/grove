//go:build darwin && cgo

package auth

/*
#cgo LDFLAGS: -framework Security -framework Foundation -framework LocalAuthentication
#include <stdlib.h>
#include <Security/Security.h>
OSStatus groveCredential(const char *, const void *, size_t, void **, size_t *);
*/
import "C"

import (
	"context"
	"unsafe"
)

type systemVault struct{ interactive bool }

func keychainError(code C.OSStatus) error {
	switch code {
	case C.errSecSuccess:
		return nil
	case C.errSecItemNotFound:
		return errMissing
	case C.errSecInteractionNotAllowed:
		return errLocked
	case C.errSecAuthFailed, C.errSecUserCanceled:
		return errDenied
	case C.errSecDuplicateItem:
		return errDuplicate
	default:
		return errUnavailable
	}
}

func (systemVault) read(ctx context.Context, id string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	name := C.CString(id)
	defer C.free(unsafe.Pointer(name))
	var data unsafe.Pointer
	var n C.size_t
	code := C.groveCredential(name, nil, 0, &data, &n)
	if err := keychainError(code); err != nil {
		return nil, err
	}
	defer C.free(data)
	return C.GoBytes(data, C.int(n)), nil
}

func (systemVault) write(ctx context.Context, id string, data []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	name := C.CString(id)
	defer C.free(unsafe.Pointer(name))
	return keychainError(C.groveCredential(name, unsafe.Pointer(&data[0]), C.size_t(len(data)), nil, nil))
}

func (systemVault) remove(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	name := C.CString(id)
	defer C.free(unsafe.Pointer(name))
	return keychainError(C.groveCredential(name, nil, 0, nil, nil))
}
