package drive

import (
	"context"
	"io"
	"sync"
	"time"
)

// Limits are KiB/s of file content. Zero leaves that direction unlimited.
type Limits struct {
	UploadKiB   int64
	DownloadKiB int64
}

func (l Limits) Valid() bool {
	const maximum = 1 << 20
	return l.UploadKiB >= 0 && l.UploadKiB <= maximum && l.DownloadKiB >= 0 && l.DownloadKiB <= maximum
}

// Bandwidth is shared by the profile's clients, including retries and revision transfers.
type Bandwidth struct {
	mu               sync.Mutex
	upload, download allowance
	reload           func() (Limits, error)
	nextCheck        time.Time
}

type allowance struct {
	rate   int64
	last   time.Time
	credit int64
}

func NewBandwidth(limits Limits, reload func() (Limits, error)) *Bandwidth {
	b := &Bandwidth{reload: reload}
	b.Set(limits)
	return b
}

func (b *Bandwidth) Set(limits Limits) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.update(limits, time.Now())
}

func (b *Bandwidth) update(limits Limits, now time.Time) {
	b.nextCheck = now.Add(time.Second)
	if !limits.Valid() {
		return
	}
	b.upload.set(limits.UploadKiB*1024, now)
	b.download.set(limits.DownloadKiB*1024, now)
}

func (a *allowance) set(rate int64, now time.Time) {
	if rate != a.rate {
		*a = allowance{rate: rate, last: now}
	}
}

type pacedReader struct {
	ctx       context.Context
	src       io.Reader
	bandwidth *Bandwidth
	bucket    *allowance
}

func (b *Bandwidth) reader(ctx context.Context, src io.Reader, upload bool) io.Reader {
	if b == nil {
		return src
	}
	bucket := &b.download
	if upload {
		bucket = &b.upload
	}
	return &pacedReader{ctx: ctx, src: src, bandwidth: b, bucket: bucket}
}

func (b *Bandwidth) refresh(now time.Time) {
	if b.reload != nil && !now.Before(b.nextCheck) {
		b.nextCheck = now.Add(time.Second)
		if limits, err := b.reload(); err == nil {
			b.update(limits, now)
		}
	}
}

// Charge actual bytes, including short reads. Limit accumulated credit to
// 100 ms so idle time cannot fund a large burst on the next file.
func (r *pacedReader) budget(bytes int64) (int64, time.Duration) {
	b, a := r.bandwidth, r.bucket
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	b.refresh(now)
	if a.rate == 0 {
		return bytes, 0
	}
	elapsed := min(now.Sub(a.last), 100*time.Millisecond)
	a.last = now
	a.credit = min(a.credit+int64(elapsed)*a.rate, int64(100*time.Millisecond)*a.rate)
	const unit = int64(time.Second)
	count := min(bytes, a.rate/20)
	cost := count * unit
	if cost > a.credit {
		return 0, time.Duration((cost - a.credit + a.rate - 1) / a.rate)
	}
	a.credit -= cost
	return count, 0
}

func (r *pacedReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	r.bandwidth.mu.Lock()
	r.bandwidth.refresh(time.Now())
	size := min(int64(len(p)), 32<<10)
	if rate := r.bucket.rate; rate > 0 {
		size = min(size, rate/20)
	}
	r.bandwidth.mu.Unlock()
	n, err := r.src.Read(p[:size])
	for remaining := int64(n); remaining > 0; {
		if cause := r.ctx.Err(); cause != nil {
			return 0, cause
		}
		paid, wait := r.budget(remaining)
		remaining -= paid
		if wait > 0 {
			select {
			case <-r.ctx.Done():
				return 0, r.ctx.Err()
			case <-time.After(wait):
			}
		}
	}
	return n, err
}
