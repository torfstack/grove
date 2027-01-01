package syncengine

import (
	"context"
	"io"
	"sync"
	"time"

	"github.com/torfstack/grove/internal/drive"
)

const defaultMediaWindow = 16
const maxMediaWindow = 32
const maxBufferedBytes = 4 << 20
const verificationWindow = 12
const maxVerificationWait = time.Second
const maxBufferedFile = 1 << 20

type mediaBuffer struct {
	data      []byte
	fresh     drive.File
	observed  time.Time
	refreshed bool
	err       error
	verify    chan struct{}
	ready     chan struct{}
}

func (b *mediaBuffer) readyAndFresh() bool {
	if b == nil {
		return false
	}
	select {
	case <-b.ready:
		return b.err == nil && time.Since(b.observed) < maxVerificationWait
	default:
		return false
	}
}

func (b *mediaBuffer) Write(p []byte) (int, error) {
	if len(p) > cap(b.data)-len(b.data) {
		return 0, errDownloadMismatch
	}
	b.data = append(b.data, p...)
	return len(p), nil
}

// Each worker reads one file and then its metadata. Only the executor
// touches the pending map, journal and filesystem.
type mediaQueue struct {
	cancel    context.CancelFunc
	client    *drive.Client
	ctx       context.Context
	workers   sync.WaitGroup
	window    int
	buffered  int64
	pending   map[string]*mediaBuffer
	mediaTail <-chan struct{}
}

func startMediaQueue(ctx context.Context, client *drive.Client, window int) *mediaQueue {
	if window <= 0 || window > maxMediaWindow {
		window = defaultMediaWindow
	}
	reads, cancel := context.WithCancel(ctx)
	return &mediaQueue{window: window, client: client, ctx: reads, cancel: cancel, pending: make(map[string]*mediaBuffer)}
}

func (q *mediaQueue) close() {
	q.cancel()
	q.workers.Wait()
}

func (q *mediaQueue) fill(ops []Operation) {
	for i, op := range ops[:min(len(ops), q.window)] {
		f := op.Entry.Remote
		if op.Kind != OpDownload || f.Size < 0 || f.Size > maxBufferedFile || q.ctx.Err() != nil {
			break
		}
		b := q.pending[f.ID]
		if b == nil {
			if q.buffered+f.Size > maxBufferedBytes {
				break
			}
			b = q.start(f)
		}
		// Fetch bytes farther ahead than metadata so a slow early transfer
		// doesn't age every verification in a large window.
		if i < verificationWindow {
			q.verify(b, f)
		}
	}
}

func (q *mediaQueue) verify(b *mediaBuffer, f drive.File) {
	if b.verify != nil {
		close(b.verify)
		b.verify = nil
		return
	}
	// Refresh expired observations together after a stall. Never replace
	// evidence of an error or a revision change with a later success.
	select {
	case <-b.ready:
		if !b.refreshed && b.err == nil && time.Since(b.observed) >= maxVerificationWait && validateDownloadRemote(f, b.fresh) == nil {
			b.refreshed = true
			b.ready = make(chan struct{})
			q.workers.Go(func() {
				defer close(b.ready)
				b.fresh, b.err = q.client.Get(q.ctx, f.ID)
				b.observed = time.Now()
			})
		}
	default:
	}
}

func (q *mediaQueue) start(f drive.File) *mediaBuffer {
	verify := make(chan struct{})
	b := &mediaBuffer{data: make([]byte, 0, f.Size), verify: verify, ready: make(chan struct{})}
	q.buffered += f.Size
	q.pending[f.ID] = b
	previous := q.mediaTail
	transferred := make(chan struct{})
	q.mediaTail = transferred
	q.workers.Go(func() {
		defer close(b.ready)
		b.err = q.client.Download(q.ctx, f.ID, b)
		// A stalled earlier transfer would age later observations before
		// publication. Release the next worker before starting our own GET.
		if previous != nil {
			select {
			case <-previous:
			case <-q.ctx.Done():
				b.err = q.ctx.Err()
			}
		}
		close(transferred)
		if b.err != nil {
			return
		}
		select {
		case <-q.ctx.Done():
			b.err = q.ctx.Err()
		case <-verify:
			if b.err = q.ctx.Err(); b.err != nil {
				return
			}
			b.fresh, b.err = q.client.Get(q.ctx, f.ID)
			b.observed = time.Now()
		}
	})
	return b
}

func (e *downloadPublisher) readMedia(ctx context.Context, id string, w io.Writer) (*mediaBuffer, error) {
	q := e.reads
	if q == nil || q.pending[id] == nil {
		return nil, e.api.Download(ctx, id, w)
	}
	b := q.pending[id]
	delete(q.pending, id)
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-b.ready:
	}
	q.buffered -= int64(cap(b.data))
	if b.err != nil {
		return nil, b.err
	}
	_, err := w.Write(b.data)
	return b, err
}

func (e *downloadPublisher) verifyMedia(ctx context.Context, expected drive.File, b *mediaBuffer) error {
	if b != nil {
		if err := validateDownloadRemote(expected, b.fresh); err != nil {
			return err
		}
		// A slow predecessor or filesystem stall can leave a completed read waiting.
		if time.Since(b.observed) < maxVerificationWait {
			return nil
		}
	}
	if err := e.flushCompletion(); err != nil {
		return err
	}
	fresh, err := e.api.Get(ctx, expected.ID)
	if err != nil {
		return err
	}
	return validateMedia(expected, fresh, e.shared)
}
