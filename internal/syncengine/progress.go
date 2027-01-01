package syncengine

import (
	"math"
	"time"
)

type TransferPlan struct {
	Files                      PendingTransfers
	DownloadBytes, UploadBytes int64
}

func addSize(total, size int64) int64 {
	if total < 0 || size < 0 || size > math.MaxInt64-total {
		return -1
	}
	return total + size
}

func (p *TransferPlan) include(op Operation, saved map[string]bool) {
	before := p.Files
	p.Files.count(op, 1, saved)
	if before.Downloads != p.Files.Downloads {
		if op.Kind == OpConflict || !op.Entry.Remote.HasSize {
			p.DownloadBytes = -1
		} else {
			p.DownloadBytes = addSize(p.DownloadBytes, op.Entry.Remote.Size)
		}
	}
	if before.Uploads != p.Files.Uploads {
		if op.Kind == OpConflict {
			p.UploadBytes = -1
		} else {
			p.UploadBytes = addSize(p.UploadBytes, op.Local.Size)
		}
	}
}

type PendingTransfers struct {
	Uploads   int `json:"uploads"`
	Downloads int `json:"downloads"`
}

func (p *PendingTransfers) count(op Operation, delta int, saved map[string]bool) {
	switch op.Kind {
	case OpConflict:
		c := op.Conflict
		if c == nil || c.Deletion {
			return
		}
		if !saved[c.ID] {
			p.Downloads += delta
		}
		if op.ResolutionSide == SideLocal && len(op.Before) == 1 && !unchangedCandidate(op.Before[0], *c) {
			p.Uploads += delta
		}
	case OpUpload, OpCreate:
		if op.Local.Kind != "folder" {
			p.Uploads += delta
		}
	case OpDownload, OpReplace:
		p.Downloads += delta
	}
}

func trackTransfers(plan Plan, conflicts []Conflict, report func(PendingTransfers), begin func(TransferPlan)) func(Operation) {
	if report == nil {
		return nil
	}
	saved := make(map[string]bool, len(conflicts))
	for i := range conflicts {
		saved[conflicts[i].ID] = true
	}
	var totals TransferPlan
	for _, op := range plan.Operations {
		totals.include(op, saved)
	}
	if begin != nil {
		begin(totals)
	}
	pending := totals.Files
	if pending == (PendingTransfers{}) {
		return nil
	}
	report(pending)
	last := time.Now()
	return func(op Operation) {
		before := pending
		pending.count(op, -1, saved)
		if before != pending && (begin != nil || pending == (PendingTransfers{}) || time.Since(last) >= time.Second) {
			report(pending)
			last = time.Now()
		}
	}
}
