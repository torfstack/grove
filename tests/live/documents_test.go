package live

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/fixture"
	"github.com/torfstack/grove/internal/syncengine"
)

type nativeSeed struct{ drive.API }

// Keep the fixture journal and ownership tags, but create blank native files.
func (s nativeSeed) Create(ctx context.Context, in drive.Create, content io.Reader) (drive.File, error) {
	if in.ParentID != "" {
		in.MIMEType = "application/vnd.google-apps." + in.Name
		content = nil
	}
	return s.API.Create(ctx, in, content)
}

func TestDocumentsLive(t *testing.T) {
	if os.Getenv("GROVE_DOCUMENTS_LIVE_TEST") != "1" {
		t.Skip("requires explicit document gate")
	}
	cfg := testConfig(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	base, dir := privateFixture(t, cfg, "documents-")
	if err := os.WriteFile(filepath.Join(base, "empty"), nil, 0600); err != nil {
		t.Fatal("cannot create seed")
	}
	entries := []fixture.Entry{{ID: "root", Name: "grove-documents", Kind: "folder"}}
	routes := map[string]string{"document": "document", "presentation": "presentation", "spreadsheet": "spreadsheets"}
	for kind := range routes {
		entries = append(entries, fixture.Entry{ID: kind, Name: kind, Parent: "root", Kind: "file", Payload: "empty", SHA256: fmt.Sprintf("%x", sha256.Sum256(nil))})
	}
	var run fixture.Run
	err := fixtureAPI(ctx, cfg.Token, dir, "read-write", func(api drive.API) error {
		var err error
		run, err = fixture.Seed(ctx, nativeSeed{api}, fixture.Verified{Manifest: fixture.Manifest{Version: 1, Entries: entries}, BaseDir: base}, dir)
		return err
	})
	if err != nil {
		t.Fatal("native fixture creation failed")
	}
	ids := map[string]string{}
	for _, o := range run.Objects {
		ids[o.LogicalID] = o.RemoteID
	}
	opts := syncengine.Options{ProfileDir: filepath.Join(base, "profile"), LocalDir: filepath.Join(base, "local"), TokenFile: cfg.Token, RemoteRoot: ids["root"]}
	service := syncengine.Service{RegistryDir: filepath.Join(base, "registry")}
	syncMode := func(mode string) {
		t.Helper()
		if mode != "links" {
			if err := service.SetDocuments(ctx, opts, mode); err != nil {
				t.Fatal("cannot set document mode")
			}
		}
		for attempt := 1; attempt <= 3; attempt++ {
			_, err := service.Run(ctx, opts)
			if err == nil {
				return
			}
			if err.Error() != "cannot publish a Google document changed during export" || attempt == 3 {
				t.Fatalf("%s sync failed on attempt %d", mode, attempt)
			}
			t.Log("Drive changed a document during export, rescanning")
			time.Sleep(time.Second)
		}
	}
	files := func(pattern string, count int) []string {
		t.Helper()
		paths, err := filepath.Glob(filepath.Join(opts.LocalDir, "Grove Documents", pattern))
		if err != nil || len(paths) != count {
			t.Fatalf("expected %d matches for %s, got %d", count, pattern, len(paths))
		}
		return paths
	}
	syncMode("links")
	for kind, route := range routes {
		path := files(kind+"*.html", 1)[0]
		data, err := os.ReadFile(path)
		if err != nil || !bytes.Contains(data, []byte("0;url=https://docs.google.com/"+route+"/d/"+ids[kind]+"/edit\"")) {
			t.Fatal("unexpected editor link")
		}
	}
	t.Log("verified three editor links")
	syncMode("pdf")
	for kind := range routes {
		path := files(kind+"*.pdf", 1)[0]
		data, err := os.ReadFile(path)
		if err != nil || !bytes.HasPrefix(data, []byte("%PDF-")) {
			t.Fatal("invalid PDF")
		}
	}
	syncMode("office")
	for _, ext := range []string{"docx", "xlsx", "pptx"} {
		z, err := zip.OpenReader(files("*."+ext, 1)[0])
		if err != nil {
			t.Fatal("invalid Office archive")
		}
		part, err := z.Open("[Content_Types].xml")
		if err == nil {
			err = part.Close()
		}
		if z.Close() != nil || err != nil {
			t.Fatal("invalid Office contents")
		}
	}
	t.Log("verified PDF and Office exports")
	original := files("*.docx", 1)[0]
	if os.WriteFile(original, []byte("local edit"), 0600) != nil {
		t.Fatal("cannot edit local copy")
	}
	err = fixtureAPI(ctx, cfg.Token, dir, "read-write", func(api drive.API) error {
		f, err := api.Get(ctx, ids["document"])
		if err != nil || f.ID != ids["document"] || !f.OwnedByMe || f.Trashed || len(f.Parents) != 1 || f.Parents[0] != ids["root"] || f.Properties["grove_run"] != run.RunID || f.Properties["grove_entry"] != "document" || f.Name != "document" || f.MIMEType != "application/vnd.google-apps.document" {
			return errors.New("fixture changed")
		}
		mutation, ok := api.(drive.MutationAPI)
		if !ok {
			return errors.New("no metadata update")
		}
		updated, err := mutation.Update(ctx, f.ID, drive.Update{Name: f.Name}, nil)
		if err != nil || updated.Version == f.Version {
			return errors.New("no version change")
		}
		return nil
	})
	if err != nil {
		t.Fatal("cannot advance fixture metadata version")
	}
	syncMode("office")
	for _, path := range files("*.docx", 2) {
		if path != original {
			z, err := zip.OpenReader(path)
			if err != nil || z.Close() != nil {
				t.Fatal("invalid updated snapshot")
			}
		}
	}
	data, err := os.ReadFile(original)
	if err != nil || string(data) != "local edit" {
		t.Fatal("local edit lost")
	}
	t.Log("verified updated snapshot and retained local edit")
	if os.Getenv("GROVE_BROWSER_LIVE_TEST") == "1" {
		for _, link := range files("*.html", 3) {
			checkBrowser(t, ctx, link)
		}
	}
}

func checkBrowser(t *testing.T, ctx context.Context, path string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(ctx, 35*time.Second)
	defer cancel()
	input, commands, err := os.Pipe()
	if err != nil {
		t.Fatal("browser command pipe")
	}
	defer func() { _ = input.Close(); _ = commands.Close() }()
	events, output, err := os.Pipe()
	if err != nil {
		t.Fatal("browser event pipe")
	}
	defer func() { _ = events.Close(); _ = output.Close() }()
	cmd := exec.CommandContext(ctx, "chromium", "--headless", "--disable-background-networking", "--user-data-dir="+t.TempDir(), "--remote-debugging-pipe", (&url.URL{Scheme: "file", Path: path}).String())
	cmd.ExtraFiles = []*os.File{input, output}
	if cmd.Start() != nil {
		t.Fatal("cannot start headless Chromium")
	}
	defer func() { _, _ = io.WriteString(commands, `{"id":2,"method":"Browser.close"}`+"\x00"); _ = cmd.Wait() }()
	_ = output.Close()
	_ = input.Close()
	// Watch the top-level destination without exposing a debugging port or logging URLs.
	if _, err := io.WriteString(commands, `{"id":1,"method":"Target.setDiscoverTargets","params":{"discover":true}}`+"\x00"); err != nil {
		t.Fatal("browser discovery failed")
	}
	reader := bufio.NewReader(events)
	for {
		data, err := reader.ReadBytes(0)
		if err != nil {
			break
		}
		var event struct {
			Params struct{ TargetInfo struct{ Type, URL string } }
		}
		if json.Unmarshal(data[:len(data)-1], &event) != nil {
			continue
		}
		target := event.Params.TargetInfo
		dest, err := url.Parse(target.URL)
		if err == nil && target.Type == "page" && dest.Scheme == "https" && dest.Host == "accounts.google.com" {
			t.Log("Chromium reached Google Accounts")
			return
		}
	}
	t.Error("could not verify Google Accounts navigation")
}
