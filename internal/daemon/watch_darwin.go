package daemon

/*
#cgo LDFLAGS: -framework CoreServices -framework CoreFoundation
#include <CoreServices/CoreServices.h>
#include <stdlib.h>
struct grove_stream *grove_open(const char *, uintptr_t);
void grove_close(struct grove_stream *);
*/
import "C"

import (
	"context"
	"errors"
	"os"
	"runtime/cgo"
	"sync"
	"time"
	"unsafe"

	"github.com/torfstack/grove/internal/privatefs"
)

type macWatcher struct {
	root      string
	info      os.FileInfo
	clock     Clock
	mailbox   *watchMailbox
	stream    *C.struct_grove_stream
	handle    cgo.Handle
	closeOnce sync.Once
	lastTick  time.Time
}

func localWatchSupported(desktop bool) bool { return desktop }

func openWatcher(ctx context.Context, root string, clock Clock) (Watcher, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	info, err := os.Lstat(root)
	if err != nil || !info.IsDir() || privatefs.NoSymlinks(root) != nil {
		return nil, errors.New("cannot verify watch directory")
	}
	w := &macWatcher{root: root, info: info, clock: clock, mailbox: newWatchMailbox(), lastTick: clock.Now()}
	path := C.CString(root)
	defer C.free(unsafe.Pointer(path))
	w.handle = cgo.NewHandle(w)
	w.stream = C.grove_open(path, C.uintptr_t(w.handle))
	if w.stream == nil {
		w.handle.Delete()
		return nil, errors.New("cannot start filesystem event stream")
	}
	if err := w.Reconcile(ctx); err != nil {
		return nil, errors.Join(err, w.Close())
	}
	return w, nil
}

//export groveEvents
func groveEvents(handle C.uintptr_t, flags C.uint32_t) {
	w := cgo.Handle(handle).Value().(*macWatcher)
	w.receive(uint32(flags))
}

func (w *macWatcher) receive(flags uint32) {
	if flags&C.kFSEventStreamEventFlagRootChanged != 0 {
		w.mailbox.fail(errors.New("watched directory changed"))
		return
	}
	// Dropped and coalesced batches request the same full scan as a single edit.
	w.mailbox.hint(w.clock.Now())
}

func (w *macWatcher) Ready() <-chan struct{} { return w.mailbox.ready }

func (w *macWatcher) Take() WatchBatch {
	now := w.clock.Now()
	return w.takeAt(now, now.Sub(w.lastTick))
}

func (w *macWatcher) takeAt(now time.Time, awake time.Duration) WatchBatch {
	// The desktop scheduler polls once a second. Darwin's monotonic clock
	// pauses during sleep, so compare wall time with elapsed awake time.
	if now.UTC().Sub(w.lastTick.UTC())-awake > time.Second {
		w.mailbox.hint(now)
	}
	w.lastTick = now
	return w.mailbox.take()
}

func (w *macWatcher) Reconcile(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	current, err := os.Lstat(w.root)
	if err != nil || !os.SameFile(w.info, current) || privatefs.NoSymlinks(w.root) != nil {
		return errors.New("watched directory changed")
	}
	return nil
}

func (w *macWatcher) Close() error {
	w.closeOnce.Do(func() { C.grove_close(w.stream); w.handle.Delete() })
	return nil
}
