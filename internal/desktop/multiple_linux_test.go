package desktop

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/syncengine"
)

func TestIndependentAccounts(t *testing.T) {
	root := t.TempDir()
	ctx := t.Context()
	open := func(number int, state string) *Setup {
		t.Helper()
		engine := syncengine.Service{OpenAPI: func(context.Context, string, string) (drive.API, func() error, error) {
			return &setupDrive{}, func() error { return nil }, nil
		}}
		s, err := NewAccount(filepath.Join(root, "config"), filepath.Join(root, state), filepath.Join(root, "groved"), number, auth.Service{}, engine)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	first, second := open(1, "state"), open(2, "state")
	a, b := first.manager.(*Systemd), second.manager.(*Systemd)
	if a.configPath == b.configPath || filepath.Base(b.unitPath) != "groved@desktop2.service" || first.token(record{}) == second.token(record{}) || first.defaultProfile(record{}) == second.defaultProfile(record{}) {
		t.Fatal("shared account resources")
	}
	if err := os.MkdirAll(first.dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(first.token(record{}), []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := second.SignIn(ctx, filepath.Join(root, "missing-client"), false); err == nil {
		t.Fatal("invalid grant accepted")
	}
	if data, err := os.ReadFile(first.token(record{})); err != nil || string(data) != "fixture" {
		t.Fatal("failed grant modified first token")
	}
	first.manager = &retryManager{}
	second.manager = &retryManager{}
	one := Request{RootID: "my-drive", Destination: filepath.Join(root, "one")}
	two := Request{RootID: "my-drive", Destination: filepath.Join(root, "two")}
	if err := first.Start(ctx, one); err == nil || err.Error() != "startup error" {
		t.Fatalf("first startup: %v", err)
	}
	if err := second.Start(ctx, one); err == nil {
		t.Fatal("accepted overlapping destination")
	}
	if err := second.Start(ctx, two); err == nil || err.Error() != "startup error" {
		t.Fatalf("second startup: %v", err)
	}
	results := make(chan error, 2)
	for _, n := range []int{1, 2} {
		s := open(n, "changed")
		s.manager = &retryManager{calls: 1}
		go func() {
			if err := s.Retry(ctx); err != nil {
				results <- err
				return
			}
			saved, err := s.readRecord()
			if err != nil {
				results <- err
				return
			}
			engine := s.engine
			engine.RegistryDir = saved.RegistryDir
			_, err = engine.Run(ctx, profileOptions(saved, s.token(saved)))
			results <- err
		}()
	}
	for range 2 {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	for _, req := range []Request{one, two} {
		if _, err := os.Stat(filepath.Join(req.Destination, "A", "child")); err != nil {
			t.Error(err)
		}
	}
}

func TestSecondAccountDisconnect(t *testing.T) {
	f := connected(t)
	m := f.managerFixture
	m.unitPath = filepath.Join(filepath.Dir(m.unitPath), "groved@desktop2.service")
	if err := installFile(m.unitPath, m.unitContent()); err != nil {
		t.Fatal(err)
	}
	account, err := f.Account(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Disconnect(f.ctx, account, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(account.Destination); err != nil {
		t.Fatal(err)
	}
}
