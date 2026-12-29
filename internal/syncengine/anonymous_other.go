//go:build !linux

package syncengine

import "context"

func (*downloadPublisher) anonymousDownload(context.Context, Entry) (bool, error) {
	return false, nil
}
