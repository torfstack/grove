package syncengine

import "time"

type PendingTransfers struct {
	Uploads   int `json:"uploads"`
	Downloads int `json:"downloads"`
}

func (p *PendingTransfers) count(op Operation, delta int) {
	switch op.Kind {
	case OpUpload, OpCreate:
		if op.Local.Kind != "folder" {
			p.Uploads += delta
		}
	case OpDownload, OpReplace:
		p.Downloads += delta
	}
}

func trackTransfers(plan Plan, report func(PendingTransfers)) func(Operation) {
	if report == nil {
		return nil
	}
	var pending PendingTransfers
	for _, op := range plan.Operations {
		pending.count(op, 1)
	}
	if pending == (PendingTransfers{}) {
		return nil
	}
	report(pending)
	last := time.Now()
	return func(op Operation) {
		before := pending
		pending.count(op, -1)
		if before != pending && (pending == (PendingTransfers{}) || time.Since(last) >= time.Second) {
			report(pending)
			last = time.Now()
		}
	}
}
