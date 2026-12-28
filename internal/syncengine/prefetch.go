package syncengine

import (
	"context"
	"io"
	"sync"

	"github.com/torfstack/grove/internal/drive"
)

const mediaWindow = 4
const maxBufferedFile = 1 << 20

type mediaBuffer struct {
	data  []byte
	err   error
	ready chan struct{}
}

func (b *mediaBuffer) Write(p []byte) (int, error) {
	if len(p) > cap(b.data)-len(b.data) {
		return 0, errDownloadMismatch
	}
	b.data = append(b.data, p...)
	return len(p), nil
}

// Only media reads overlap. The executor still verifies current metadata
// and owns all journal and filesystem operations in plan order.
type mediaQueue struct {
	drive.API
	ctx     context.Context
	workers sync.WaitGroup
	pending map[string]*mediaBuffer
}

func (q *mediaQueue) fill(ops []Operation) {
	for _, op := range ops[:min(len(ops), mediaWindow)] {
		f := op.Entry.Remote
		if op.Kind != OpDownload || f.Size < 0 || f.Size > maxBufferedFile || q.ctx.Err() != nil {
			break
		}
		if q.pending[f.ID] != nil {
			continue
		}
		b := &mediaBuffer{data: make([]byte, 0, f.Size), ready: make(chan struct{})}
		q.pending[f.ID] = b
		q.workers.Go(func() {
			defer close(b.ready)
			b.err = q.API.Download(q.ctx, f.ID, b)
		})
	}
}

func (q *mediaQueue) Download(ctx context.Context, id string, w io.Writer) error {
	b := q.pending[id]
	if b == nil {
		return q.API.Download(ctx, id, w)
	}
	delete(q.pending, id)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-b.ready:
	}
	if b.err != nil {
		return b.err
	}
	_, err := w.Write(b.data)
	return err
}
