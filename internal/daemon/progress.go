package daemon

import (
	"context"
	"sync"
	"time"

	"github.com/torfstack/grove/internal/syncengine"
)

type TransferDirection struct {
	Files int   `json:"files"`
	Bytes int64 `json:"bytes"`
	Total int64 `json:"total"` // -1 when the plan has no reliable byte total.
	Rate  int64 `json:"rate"`
}

type TransferProgress struct {
	Downloads TransferDirection `json:"downloads"`
	Uploads   TransferDirection `json:"uploads"`
}

func (d TransferDirection) valid(left int) bool {
	return d.Files >= left && d.Bytes >= 0 && d.Total >= -1 && d.Rate >= 0
}

type transferSnapshot struct {
	TransferProgress
	Pending syncengine.PendingTransfers
}

type transferMeter struct {
	mu             sync.Mutex
	current        transferSnapshot
	last           time.Time
	received, sent int64
}

func (m *transferMeter) attach(s *syncengine.Service) {
	s.BeginTransfers = func(plan syncengine.TransferPlan) {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.last = time.Now()
		m.sent, m.received = 0, 0
		m.current = transferSnapshot{Pending: plan.Files, TransferProgress: TransferProgress{
			Downloads: TransferDirection{Files: plan.Files.Downloads, Total: plan.DownloadBytes},
			Uploads:   TransferDirection{Files: plan.Files.Uploads, Total: plan.UploadBytes},
		}}
	}
	s.Progress = func(left syncengine.PendingTransfers) {
		m.mu.Lock()
		m.current.Pending = left
		m.mu.Unlock()
	}
	s.Transfers.DownloadBytes = func(n int64) {
		m.mu.Lock()
		m.received += n
		m.mu.Unlock()
	}
	s.Transfers.UploadBytes = func(n int64) {
		m.mu.Lock()
		m.sent += n
		m.mu.Unlock()
	}
}

func (m *transferMeter) snapshot(now time.Time) transferSnapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.last.IsZero() || !now.After(m.last) {
		return m.current
	}
	elapsed := now.Sub(m.last).Seconds()
	m.current.Downloads.Rate = int64(float64(m.received) / elapsed)
	m.current.Uploads.Rate = int64(float64(m.sent) / elapsed)
	m.current.Downloads.Bytes += m.received
	m.current.Uploads.Bytes += m.sent
	m.sent, m.received, m.last = 0, 0, now
	return m.current
}

// The scheduler remains the only status writer. Media workers only update
// memory, even when several initial downloads are reading concurrently.
func (j *scheduledJob) runSync(ctx context.Context) (syncengine.Result, error) {
	dir, twoWay := j.cfg.ProfileDir, j.cfg.Mode == ModeTwoWay
	if j.deps.RunExisting != nil {
		return j.deps.RunExisting(ctx, dir, j.binding, twoWay)
	}
	service := j.service
	service.SharedAccess = j.cfg.Desktop
	service.SkipUnsupportedDownloads = !twoWay
	var meter transferMeter
	meter.attach(&service)
	var result syncengine.Result
	var err error
	done := make(chan struct{})
	go func() {
		defer close(done)
		result, err = service.RunExisting(ctx, dir, j.binding, twoWay)
	}()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	var published transferSnapshot
	for {
		select {
		case <-done:
			return result, err
		case <-ticker.C:
			sample := meter.snapshot(time.Now())
			if published != sample {
				j.r.Pending = &sample.Pending
				j.r.Transfers = &sample.TransferProgress
				if j.save("syncing") == nil {
					published = sample
				}
			}
		}
	}
}
