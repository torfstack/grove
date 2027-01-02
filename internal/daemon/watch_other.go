//go:build !linux && (!darwin || !cgo)

package daemon

import "context"

func localWatchSupported(_ bool) bool { return false }

func openWatcher(context.Context, string, Clock) (Watcher, error) {
	return nil, failed("watch_unavailable", nil)
}
