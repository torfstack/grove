//go:build !darwin

package daemon

func claimDesktopOwner(string) (func() error, error) { return func() error { return nil }, nil }
