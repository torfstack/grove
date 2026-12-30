//go:build !linux && (!darwin || !cgo)

package auth

import (
	"context"
	"errors"
)

type systemVault struct{ interactive bool }

var errUnsupportedStore = errors.New("native storage unavailable in this build, use a supported build or explicitly choose --token-file")

func (systemVault) read(context.Context, string) ([]byte, error) { return nil, errUnsupportedStore }
func (systemVault) write(context.Context, string, []byte) error  { return errUnsupportedStore }
func (systemVault) remove(context.Context, string) error         { return errUnsupportedStore }
