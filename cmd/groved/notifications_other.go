//go:build !linux && !darwin

package main

import (
	"context"
	"github.com/torfstack/grove/internal/daemon"
)

func notificationSink(context.Context, string) func(daemon.Problems) { return nil }
