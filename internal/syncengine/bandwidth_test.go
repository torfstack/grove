package syncengine

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/drive"
	"golang.org/x/oauth2"
)

type bandwidthTransport struct{ remote *remoteHTTP }

func (tr bandwidthTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	recorder := httptest.NewRecorder()
	tr.remote.serve(recorder, req)
	return recorder.Result(), nil
}

func TestBandwidthInterruptedDownload(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		opts, registry := options(t)
		client := filepath.Join(filepath.Dir(opts.TokenFile), "client.json")
		if err := os.WriteFile(client, []byte(`{"installed":{"client_id":"test","client_secret":"fixture"}}`), 0600); err != nil {
			t.Fatal(err)
		}
		scope, _ := auth.Scope("read-only")
		if err := auth.SaveRecord(opts.TokenFile, auth.Record{Version: 1, ClientID: "test", ClientSecretPath: client, Scopes: []string{scope}, Token: &oauth2.Token{AccessToken: "fixture", RefreshToken: "fixture"}}); err != nil {
			t.Fatal(err)
		}
		remote := &remoteHTTP{files: map[string]drive.File{"root": {ID: "root", Name: "root", MIMEType: drive.FolderMIME, OwnedByMe: true}}, data: map[string]string{}}
		contents := strings.Repeat("x", 1024)
		remote.put("doc", "doc", "root", contents)
		ctx := context.WithValue(t.Context(), oauth2.HTTPClient, &http.Client{Transport: bandwidthTransport{remote}})
		s := Service{RegistryDir: registry, Bandwidth: drive.NewBandwidth(drive.Limits{DownloadKiB: 1}, nil)}
		if err := s.PrepareDownload(ctx, opts); err != nil {
			t.Fatal(err)
		}
		binding := testProfileState(t, opts).Binding
		timed, cancel := context.WithTimeout(ctx, 250*time.Millisecond)
		defer cancel()
		if _, err := s.RunExisting(timed, opts.ProfileDir, binding, false); err == nil || timed.Err() == nil {
			t.Fatal("paced transfer did not stop")
		}
		path := filepath.Join(opts.LocalDir, "doc")
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("partial file published")
		}
		s.Bandwidth = drive.NewBandwidth(drive.Limits{DownloadKiB: 2}, nil)
		start := time.Now()
		if _, err := s.RunExisting(ctx, opts.ProfileDir, binding, false); err != nil {
			t.Fatal(err)
		}
		if remote.downloads != 2 || time.Since(start) != 500*time.Millisecond {
			t.Fatalf("downloads %d, recovery time %v", remote.downloads, time.Since(start))
		}
		if data, err := os.ReadFile(path); err != nil || string(data) != contents {
			t.Fatal("incorrect recovered file")
		}
	})
}
