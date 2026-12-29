//go:build !linux

package syncengine

import "context"

func (*executor) anonymousDownload(context.Context, Entry) (bool, error) {
	return false, nil
}
