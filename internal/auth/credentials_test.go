package auth

import (
	"bytes"
	"context"
	"errors"
	"golang.org/x/oauth2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/torfstack/grove/internal/privatefs"
)

type fakeVault struct {
	items      map[string][]byte
	fail       error
	afterWrite error
}

func (f fakeVault) read(_ context.Context, id string) ([]byte, error) {
	if f.items[id] == nil {
		return nil, errMissing
	}
	return f.items[id], nil
}
func (f fakeVault) write(_ context.Context, id string, data []byte) error {
	if f.fail != nil {
		return f.fail
	}
	f.items[id] = data
	return f.afterWrite
}
func (f fakeVault) remove(_ context.Context, id string) error { delete(f.items, id); return nil }

func TestNativeReplacement(t *testing.T) {
	v := fakeVault{items: map[string][]byte{}}
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "token.json")
	if err := saveNative(ctx, v, path, testRecord()); err != nil {
		t.Fatal(err)
	}
	prior, err := loadCredential(ctx, v, path)
	if err != nil {
		t.Fatal(err)
	}
	v.fail = errDenied
	next := testRecord()
	next.Token.AccessToken = "replacement"
	if err := saveNative(ctx, v, path, next); !errors.Is(err, errDenied) {
		t.Fatal(err)
	}
	current, err := loadCredential(ctx, v, path)
	if err != nil || current.Token.AccessToken != prior.Token.AccessToken {
		t.Fatal("lost prior grant")
	}
	data, err := os.ReadFile(path)
	if err != nil || bytes.Contains(data, []byte("SENTINEL")) {
		t.Fatal("secret in reference")
	}
	copyPath := filepath.Join(t.TempDir(), "token.json")
	if err = os.WriteFile(copyPath, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = loadCredential(ctx, v, copyPath); !errors.Is(err, errMissing) {
		t.Fatal("copied reference reached original account")
	}
	if err = os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err = ReplaceCredential(ctx, path, prior); !errors.Is(err, errChanged) {
		t.Fatal("lost reference fell back to file")
	}
}

func TestNativeSession(t *testing.T) {
	if os.Getenv("GROVE_ISOLATED_VAULT") != "1" {
		t.Skip("requires disposable credential service")
	}
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "token.json")
	other := filepath.Join(t.TempDir(), "token.json")
	for _, p := range []string{path, other} {
		f := newFlowFixture(t, goodToken, false)
		f.flow.OpenBrowser = f.open(t, func() {
			f.callback(t, url.Values{"state": {f.request.Get("state")}, "code": {"CODE_SENTINEL"}}, "/callback", "GET")
		})
		_, err := (Service{Flow: f.flow}).Authenticate(ctx, Options{ClientSecret: writeClient(t), Access: "read-only", Native: true, TokenFile: p})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := RemoveNative(context.Background(), p); err != nil {
				t.Error(err)
			}
		})
	}
	checkNativeReauthorization(t, path)
	session, err := OpenSession(ctx, path, "read-only")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = OpenSession(ctx, path, "read-only"); !errors.Is(err, privatefs.ErrLocked) {
		t.Fatal("second writer admitted")
	}
	if err = session.Close(); err != nil {
		t.Fatal(err)
	}
	r, err := LoadRecord(path)
	if err != nil {
		t.Fatal(err)
	}
	r.Token.Expiry = time.Now().Add(-time.Hour)
	if err = ReplaceCredential(ctx, path, r); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"replacement","refresh_token":"rotated","expires_in":3600,"token_type":"Bearer"}`))
	}))
	defer server.Close()
	refreshed, err := openSession(ctx, path, "read-only", oauth2.Endpoint{TokenURL: server.URL}, func(path string, r Record) error { return ReplaceCredential(ctx, path, r) })
	if err != nil {
		t.Fatal(err)
	}
	resp, err := refreshed.HTTPClient.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if err = refreshed.Close(); err != nil {
		t.Fatal(err)
	}
	child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestNativeReopen$")
	child.Env = append(os.Environ(), "GROVE_REOPEN_REFERENCE="+path)
	if err = child.Run(); err != nil {
		t.Fatal("child could not reopen refreshed credentials", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || bytes.Contains(data, []byte("SENTINEL")) || bytes.Contains(data, []byte("replacement")) {
		t.Fatal("secret in reference")
	}
	if err = RemoveNative(ctx, path); err != nil {
		t.Fatal(err)
	}
	if _, err = LoadRecord(path); !errors.Is(err, errMissing) {
		t.Fatal("deleted grant still readable")
	}
	got, err := LoadRecord(other)
	if err != nil || got.Token.AccessToken != "ACCESS_SENTINEL" {
		t.Fatal("second grant changed")
	}
}

func TestNativeReopen(t *testing.T) {
	path := os.Getenv("GROVE_REOPEN_REFERENCE")
	if path == "" {
		t.Skip("child only")
	}
	r, err := LoadRecord(path)
	if err != nil || r.Token.AccessToken != "replacement" || r.Token.RefreshToken != "rotated" {
		t.Fatal("refresh missing")
	}
}

func TestUncertainFirstWrite(t *testing.T) {
	v := fakeVault{items: map[string][]byte{}, afterWrite: context.DeadlineExceeded}
	path := filepath.Join(t.TempDir(), "token.json")
	if err := saveNative(t.Context(), v, path, testRecord()); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("provider failure hidden")
	}
	r, err := loadCredential(t.Context(), v, path)
	if err != nil || r.Token.AccessToken != "ACCESS_SENTINEL" {
		t.Fatal("published credential is unreachable")
	}
	v.afterWrite = nil
	if err = saveNative(t.Context(), v, path, r); err != nil || len(v.items) != 1 {
		t.Fatal("retry lost the original identity")
	}
}

func checkNativeReauthorization(t *testing.T, path string) {
	t.Helper()
	prior, err := LoadRecord(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, failure := range []string{"cancel", "denied"} {
		ctx, cancel := context.WithCancel(t.Context())
		f := newFlowFixture(t, goodToken, false)
		f.flow.OpenBrowser = f.open(t, func() {
			if failure == "cancel" {
				cancel()
				return
			}
			f.callback(t, url.Values{"state": {f.request.Get("state")}, "error": {"access_denied"}}, "/callback", "GET")
		})
		_, err := (Service{Flow: f.flow}).Authenticate(ctx, Options{ClientSecret: writeClient(t), Access: "read-write", Native: true, TokenFile: path})
		cancel()
		if err == nil || f.request == nil {
			t.Fatalf("%s did not interrupt reauthorization", failure)
		}
		got, err := LoadRecord(path)
		if err != nil || got.Token.AccessToken != prior.Token.AccessToken || got.Token.RefreshToken != prior.Token.RefreshToken || got.ClientID != prior.ClientID || got.native != prior.native {
			t.Fatalf("%s changed the previous credential", failure)
		}
	}
}
