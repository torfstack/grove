package syncengine

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/torfstack/grove/internal/drive"
)

func nativeFile() drive.File {
	return drive.File{ID: "test_doc", Name: "Budget", Parents: []string{"folder"}, OwnedByMe: true, CanDownload: true, Version: "1", MIMEType: "application/vnd.google-apps.document"}
}

func TestDocumentLinkAndParentProtection(t *testing.T) {
	s, o, r := httpService(t)
	r.files["test_doc"] = nativeFile()
	if _, err := s.Run(t.Context(), o); err != nil {
		t.Fatal(err)
	}
	links, _ := filepath.Glob(filepath.Join(o.LocalDir, "Grove Documents", "*.html"))
	if len(links) != 1 {
		t.Fatal("expected shortcut")
	}
	data, err := os.ReadFile(links[0])
	if err != nil || !strings.Contains(string(data), "https://docs.google.com/document/d/test_doc/edit") {
		t.Fatal("wrong editor link")
	}
	if err = os.Remove(links[0]); err != nil {
		t.Fatal(err)
	}
	o.TwoWay = true
	if _, err = s.Run(t.Context(), o); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(links[0]); err != nil {
		t.Fatal(err)
	}
	if err = os.RemoveAll(filepath.Join(o.LocalDir, "old")); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Run(t.Context(), o); err == nil || r.mutations != 0 {
		t.Fatal("allowed parent trash")
	}
}

func withExport(t *testing.T, s Service, r *remoteHTTP, handler http.HandlerFunc) Service {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if strings.HasSuffix(q.URL.Path, "/export") {
			handler(w, q)
			return
		}
		r.serve(w, q)
	}))
	t.Cleanup(srv.Close)
	s.OpenAPI = func(context.Context, string, string) (drive.API, func() error, error) {
		return drive.NewClient(srv.Client(), drive.ClientOptions{BaseURL: srv.URL + "/drive/v3"}), func() error { return nil }, nil
	}
	return s
}

func collectionFiles(t *testing.T, o Options, pattern string, n int) []string {
	t.Helper()
	names, err := filepath.Glob(filepath.Join(o.LocalDir, documentDir, pattern))
	if err != nil || len(names) != n {
		t.Fatalf("expected %d matches for %s, got %d", n, pattern, len(names))
	}
	return names
}

func TestDocumentExports(t *testing.T) {
	for _, tc := range []struct{ kind, route, ext, mime string }{
		{"document", "document", "docx", "wordprocessingml.document"},
		{"spreadsheet", "spreadsheets", "xlsx", "spreadsheetml.sheet"},
		{"presentation", "presentation", "pptx", "presentationml.presentation"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			s, o, r := httpService(t)
			f := nativeFile()
			f.MIMEType = "application/vnd.google-apps." + tc.kind
			f.Name = "<script>alert(1)<"
			r.files[f.ID] = f
			var calls atomic.Int32
			s = withExport(t, s, r, func(w http.ResponseWriter, q *http.Request) {
				calls.Add(1)
				if q.Method != "GET" || q.URL.Path != "/drive/v3/files/test_doc/export" || q.URL.Query().Get("mimeType") != officePrefix+tc.mime {
					t.Error("wrong export request")
				}
				_, _ = w.Write([]byte("export"))
			})
			run := func() {
				t.Helper()
				if _, err := s.Run(t.Context(), o); err != nil {
					t.Fatal(err)
				}
			}
			run()
			data, err := os.ReadFile(collectionFiles(t, o, "*.html", 1)[0])
			if err != nil || strings.Contains(string(data), "<script>") || !strings.Contains(string(data), "https://docs.google.com/"+tc.route+"/d/test_doc/edit") || strings.Contains(string(data), "?") {
				t.Fatal("unsafe link")
			}
			if calls.Load() != 0 {
				t.Fatal("exported without opt-in")
			}
			if err = s.SetDocuments(t.Context(), o, "office"); err != nil {
				t.Fatal(err)
			}
			o.TwoWay = true
			run()
			path := collectionFiles(t, o, "*."+tc.ext, 1)[0]
			if b, err := os.ReadFile(path); err != nil || string(b) != "export" {
				t.Fatal("missing export bytes")
			}
			if err = os.WriteFile(path, []byte("edited"), 0600); err != nil {
				t.Fatal(err)
			}
			run()
			if calls.Load() != 1 {
				t.Fatal("unnecessary export")
			}
			f.Version = "2"
			f.Name = "Renamed"
			r.files[f.ID] = f
			run()
			collectionFiles(t, o, "Renamed* v2."+tc.ext, 1)
			if b, err := os.ReadFile(path); err != nil || string(b) != "edited" {
				t.Fatal("lost edit")
			}
			delete(r.files, f.ID)
			run()
			collectionFiles(t, o, "*."+tc.ext, 2)
			if r.mutations != 0 {
				t.Fatal("document became a Drive write")
			}
		})
	}
}

func TestDocumentExportRetry(t *testing.T) {
	s, o, r := httpService(t)
	f := nativeFile()
	r.files[f.ID] = f
	var calls atomic.Int32
	s = withExport(t, s, r, func(w http.ResponseWriter, q *http.Request) {
		if q.URL.Query().Get("mimeType") != "application/pdf" {
			t.Error("expected PDF")
		}
		switch calls.Add(1) {
		case 1:
			w.WriteHeader(403)
			return
		case 2:
			r.mu.Lock()
			changed := r.files["test_doc"]
			changed.Version = "2"
			r.files["test_doc"] = changed
			r.mu.Unlock()
		}
		_, _ = w.Write([]byte("%PDF-1.7"))
	})
	if _, err := s.Run(t.Context(), o); err != nil {
		t.Fatal(err)
	}
	if err := s.SetDocuments(t.Context(), o, "invalid"); err == nil {
		t.Fatal("accepted invalid format")
	}
	if err := s.SetDocuments(t.Context(), o, "pdf"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := s.Run(t.Context(), o); err == nil {
			t.Fatal("accepted unavailable or changing export")
		}
		collectionFiles(t, o, "*.pdf", 0)
		collectionFiles(t, o, "*.html", 1)
	}
	if _, err := s.Run(t.Context(), o); err != nil {
		t.Fatal(err)
	}
	path := collectionFiles(t, o, "* v2.pdf", 1)[0]
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	o.TwoWay = true
	if _, err := s.Run(t.Context(), o); err != nil || r.mutations != 0 || calls.Load() != 4 {
		t.Fatal("missing export did not recover safely", err)
	}
}

func TestDocumentExclusionsAndCollisions(t *testing.T) {
	s, o, r := httpService(t)
	f := nativeFile()
	r.files[f.ID] = f
	o.InitialFolderIDs = []string{}
	if _, err := s.Run(t.Context(), o); err != nil {
		t.Fatal(err)
	}
	collectionFiles(t, o, "*", 0)
	s, o, r = httpService(t)
	r.files[f.ID] = f
	if _, err := s.Run(t.Context(), o); err != nil {
		t.Fatal(err)
	}
	path := collectionFiles(t, o, "*.html", 1)[0]
	if err := os.WriteFile(path, []byte("mine"), 0600); err != nil {
		t.Fatal(err)
	}
	o.TwoWay = true
	if _, err := s.Run(t.Context(), o); err == nil {
		t.Fatal("accepted modified shortcut")
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "mine" {
		t.Fatal("overwrote modified shortcut")
	}
	if err := os.Rename(filepath.Dir(path), filepath.Join(o.LocalDir, "moved")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Run(t.Context(), o); err == nil || r.mutations != 0 {
		t.Fatal("uploaded renamed collection")
	}
	for _, bad := range []string{"bad?id", "../bad", "bad\""} {
		a := tree()
		f.ID = bad
		f.Parents = []string{"root"}
		a.children = []drive.File{f}
		if _, err := Scan(t.Context(), a, "root"); err == nil {
			t.Fatal("accepted unsafe link")
		}
	}
}

func TestDocumentCollectionRecovery(t *testing.T) {
	for _, mode := range []string{"empty", "occupied", "symlink", "remote", "local", "ignore"} {
		t.Run(mode, func(t *testing.T) {
			s, o, r := httpService(t)
			if _, err := s.Run(t.Context(), o); err != nil {
				t.Fatal(err)
			}
			f := nativeFile()
			r.files[f.ID] = f
			dir := filepath.Join(o.LocalDir, documentDir)
			switch mode {
			case "symlink":
				if err := os.Symlink(t.TempDir(), dir); err != nil {
					t.Fatal(err)
				}
			case "remote":
				r.put("other", documentDir, "root", "mine")
			case "local":
				if err := os.WriteFile(filepath.Join(o.LocalDir, "old", f.Name), []byte("mine"), 0600); err != nil {
					t.Fatal(err)
				}
			case "ignore":
				api, closeAPI, err := s.OpenAPI(t.Context(), "", "read-only")
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = closeAPI() }()
				rules, err := compileIgnore("old/Budget")
				if err != nil {
					t.Fatal(err)
				}
				snapshot, err := (State{}).scanWithFilter(t.Context(), api, "root", scanPolicy{ignore: rules.matches})
				if err != nil || len(snapshot.documents) != 0 {
					t.Fatal("ignored document included", err)
				}
				return
			default:
				if err := os.Mkdir(dir, 0700); err != nil {
					t.Fatal(err)
				}
				if mode == "occupied" {
					if err := os.WriteFile(filepath.Join(dir, "mine"), []byte("local"), 0600); err != nil {
						t.Fatal(err)
					}
				}
			}
			o.TwoWay = true
			_, err := s.Run(t.Context(), o)
			if mode == "empty" {
				if err != nil {
					t.Fatal(err)
				}
				collectionFiles(t, o, "*.html", 1)
			} else if err == nil {
				t.Fatal("collision not rejected")
			}
			if r.mutations != 0 {
				t.Fatal("unexpected Drive write")
			}
		})
	}
}

func TestDocumentCollectionNameInsideMovedFolder(t *testing.T) {
	for _, mode := range []string{"empty", "populated"} {
		t.Run(mode, func(t *testing.T) {
			s, o, r := httpService(t)
			folder := r.files["folder"]
			child := folder
			child.ID = "nested"
			child.Name = documentDir
			child.Parents = []string{folder.ID}
			r.files[child.ID] = child
			if mode == "populated" {
				r.put("inside", "notes", child.ID, "mine")
			}
			r.files["test_doc"] = nativeFile()
			if _, err := s.Run(t.Context(), o); err != nil {
				t.Fatal(err)
			}
			folder.Name = "new"
			r.files["folder"] = folder
			if _, err := s.Run(t.Context(), o); err != nil {
				t.Fatal(err)
			}
			nested := filepath.Join(o.LocalDir, "new", documentDir)
			if info, err := os.Stat(nested); err != nil || !info.IsDir() {
				t.Fatal("missing nested folder")
			}
			if mode == "populated" {
				if b, err := os.ReadFile(filepath.Join(nested, "notes")); err != nil || string(b) != "mine" {
					t.Fatal("nested content lost")
				}
			}
			collectionFiles(t, o, "*.html", 2)
		})
	}
}
