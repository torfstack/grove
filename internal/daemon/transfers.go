package daemon

import (
	"path/filepath"
	"sync"

	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
)

func transferHooks(profile string) drive.TransferHooks {
	return drive.TransferHooks{
		Download: transferSignal(filepath.Join(profile, "download.lock")),
		Upload:   transferSignal(filepath.Join(profile, "upload.lock")),
	}
}

// A lease disappears on process exit. Concurrent media reads share it until
// the last reader finishes. Missing indicators must never block sync.
func transferSignal(path string) func() func() {
	var mu sync.Mutex
	var lease *privatefs.Lock
	var active int
	finish := func() {
		mu.Lock()
		defer mu.Unlock()
		active--
		if active == 0 && lease != nil {
			_ = lease.Close()
			lease = nil
		}
	}
	return func() func() {
		mu.Lock()
		defer mu.Unlock()
		if lease == nil {
			lease, _ = privatefs.AcquireLease(path)
		}
		active++
		return finish
	}
}

func activeTransfer(profile string) string {
	downloading, readErr := privatefs.ProbeLease(filepath.Join(profile, "download.lock"))
	uploading, writeErr := privatefs.ProbeLease(filepath.Join(profile, "upload.lock"))
	if readErr != nil || writeErr != nil || downloading == uploading {
		return ""
	}
	if uploading {
		return "upload"
	}
	return "download"
}
