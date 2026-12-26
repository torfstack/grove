package syncengine

import "time"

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

func trackTransfers(plan Plan, conflicts []Conflict, report func(PendingTransfers)) func(Operation) {
	if report == nil {
		return nil
	}
	saved := make(map[string]bool, len(conflicts))
	for i := range conflicts {
		saved[conflicts[i].ID] = true
	}
	var pending PendingTransfers
	for _, op := range plan.Operations {
		pending.count(op, 1, saved)
	}
	if pending == (PendingTransfers{}) {
		return nil
	}
	report(pending)
	last := time.Now()
	return func(op Operation) {
		before := pending
		pending.count(op, -1, saved)
		if before != pending && (pending == (PendingTransfers{}) || time.Since(last) >= time.Second) {
			report(pending)
			last = time.Now()
		}
	}
}
