package daemon

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/syncengine"
)

func TestActiveTransfers(t *testing.T) {
	_, profile, _ := daemonFixture(t, "download")
	stamp := time.Now().UTC()
	record := Record{Version: 1, SessionID: "fixture", Mode: ModeTwoWay, Interval: time.Minute, Phase: "syncing", Outcome: "never", UpdatedAt: stamp, AttemptStartedAt: &stamp}
	record.Transfers = &TransferProgress{Downloads: TransferDirection{Files: 2, Bytes: 5, Total: 8, Rate: 2}}
	record.Pending = &syncengine.PendingTransfers{Downloads: 1}
	if err := SaveRecord(profile, record); err != nil {
		t.Fatal(err)
	}
	check := func(want string) {
		t.Helper()
		report, err := Inspect(t.Context(), profile, syncengine.Service{})
		if report.LastRecorded == nil {
			t.Fatal("missing status")
		}
		if report.Owner == "active" {
			if got := report.LastRecorded.Transfers; got == nil || *got != *record.Transfers {
				t.Fatalf("missing active progress: %+v", got)
			}
		} else if report.LastRecorded.Transfers != nil {
			t.Fatal("exposed stale transfer progress")
		}
		if err != nil || report.Transfer != want {
			t.Fatalf("transfer = %q, want %q (%v)", report.Transfer, want, err)
		}
	}
	hooks := transferHooks(profile)
	first := hooks.Download()
	check("")
	lease, err := privatefs.AcquireLease(filepath.Join(profile, "daemon.lock"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lease.Close() }()
	check("download")
	second := hooks.Download()
	first()
	check("download")
	upload := hooks.Upload()
	check("")
	second()
	check("upload")
	upload()
	check("")
	other := transferHooks(t.TempDir()).Download()
	check("")
	other()
	if err := os.Remove(filepath.Join(profile, "upload.lock")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(profile, "upload.lock"), 0700); err != nil {
		t.Fatal(err)
	}
	done := hooks.Download()
	check("")
	done()
}
