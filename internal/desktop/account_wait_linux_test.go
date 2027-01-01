package desktop

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/torfstack/grove/internal/privatefs"
)

func TestAccountCredentialWait(t *testing.T) {
	for _, situation := range []string{"released", "busy", "canceled", "replaced"} {
		t.Run(situation, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := connected(t)
				lock, err := privatefs.Acquire(f.token(f.saved) + ".lock")
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = lock.Close() }()
				ctx, cancel := context.WithCancel(f.ctx)
				defer cancel()
				start := time.Now()
				var account Account
				var lookupErr error
				done := make(chan struct{})
				go func() {
					defer close(done)
					account, lookupErr = f.Account(ctx)
				}()
				synctest.Wait()
				select {
				case <-done:
					t.Fatalf("lookup did not wait for the busy credential: %v", lookupErr)
				default:
				}
				switch situation {
				case "canceled":
					cancel()
				case "replaced":
					next := f.saved
					next.Generation = strings.Repeat("a", 32)
					if err := privatefs.WriteJSON(f.recordPath(), next); err != nil {
						t.Fatal(err)
					}
				case "released":
					if err := lock.Close(); err != nil {
						t.Fatal(err)
					}
				}
				<-done
				elapsed := time.Since(start)
				switch situation {
				case "released":
					if lookupErr != nil || account.Email != f.transport.email || account.ConnectionKey != connectionKey(f.saved) || elapsed > 250*time.Millisecond {
						t.Fatalf("lookup did not recover promptly: %v after %v", lookupErr, elapsed)
					}
				case "busy":
					if elapsed != 2*time.Second || lookupErr == nil || !strings.Contains(lookupErr.Error(), "try again") {
						t.Fatalf("expected a bounded wait and retry guidance, got %v after %v", lookupErr, elapsed)
					}
				case "canceled":
					if !errors.Is(lookupErr, context.Canceled) || elapsed != 0 {
						t.Fatalf("cancellation returned %v after %v", lookupErr, elapsed)
					}
				case "replaced":
					if lookupErr == nil || account != (Account{}) || elapsed > 250*time.Millisecond {
						t.Fatalf("lookup followed a replacement connection: %v after %v", lookupErr, elapsed)
					}
				}
			})
		})
	}
}
