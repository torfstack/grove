package syncengine

import (
	"context"
	"testing"
)

func TestQueueShutdownStopsWorkers(t *testing.T) {
	q := startMediaQueue(t.Context(), nil, 0)
	if q.window != defaultMediaWindow {
		t.Fatal("missing default window")
	}
	stopped := make(chan struct{})
	q.workers.Go(func() { <-q.ctx.Done(); close(stopped) })
	q.close()
	select {
	case <-stopped:
	default:
		t.Fatal("queue returned before workers stopped")
	}
	if q.ctx.Err() != context.Canceled {
		t.Fatal("queue still active")
	}
}

func TestUploadReplayNeedsNoContentWriter(t *testing.T) {
	_, _, state, ex, api := recoveryFixture(t, OpCreate)
	setRecoveredHead(t, ex, api, OpCreate)
	replay := ex.replay()
	replay.api = struct{ mediaReader }{api}
	replay.mutation = struct{ revisionStore }{api}
	if err := replay.recoverUpload(t.Context()); err != nil {
		t.Fatal(err)
	}
	if state.Transaction != nil || len(state.Completed) != 1 || state.Completed[0].SHA256 != hashText("edit") {
		t.Fatal("create was not reconciled")
	}
}
