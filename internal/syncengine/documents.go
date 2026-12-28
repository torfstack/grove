package syncengine

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/torfstack/grove/internal/drive"
)

const documentDir = "Grove Documents"
const documentMarker = ".grove-local-documents"
const officePrefix = "application/vnd.openxmlformats-officedocument."

var errDocumentCollision = errors.New("conflicting Google document path or identity")
var documentID = regexp.MustCompile("^[A-Za-z0-9_-]+$")
var documentVersion = regexp.MustCompile("^[0-9]{1,20}$")

type editor struct{ route, ext, mime string }

var editors = map[string]editor{
	"application/vnd.google-apps.document":     {"document", ".docx", officePrefix + "wordprocessingml.document"},
	"application/vnd.google-apps.spreadsheet":  {"spreadsheets", ".xlsx", officePrefix + "spreadsheetml.sheet"},
	"application/vnd.google-apps.presentation": {"presentation", ".pptx", officePrefix + "presentationml.presentation"},
}

func validDocuments(mode string) bool { return mode == "links" || mode == "pdf" || mode == "office" }

func (s Service) SetDocuments(ctx context.Context, opts Options, mode string) (err error) {
	if !validDocuments(mode) {
		return errors.New("choose links, pdf or office for documents")
	}
	canonical, state, lock, err := s.lockedState(opts)
	if err != nil {
		return err
	}
	defer closeResult(lock.Close, &err)
	if err = ctx.Err(); err != nil {
		return err
	}
	state.Documents = mode
	return saveState(canonical.ProfileDir, state)
}

func documentPath(path string) bool {
	first, _, _ := strings.Cut(path, string(filepath.Separator))
	return strings.EqualFold(first, documentDir)
}

func checkCollection(root *os.Root) error {
	marker := filepath.Join(documentDir, documentMarker)
	if err := rootPath(root, marker); err != nil {
		return err
	}
	info, err := root.Lstat(marker)
	if errors.Is(err, os.ErrNotExist) {
		// A process exit between mkdir and marker creation leaves an empty directory.
		dir, openErr := root.Open(documentDir)
		if openErr != nil {
			return errDocumentCollision
		}
		defer func() { _ = dir.Close() }()
		if _, readErr := dir.Readdirnames(1); errors.Is(readErr, io.EOF) {
			return nil
		}
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() != 0 {
		return errDocumentCollision
	}
	return nil
}

func openCollection(root *os.Root) (*os.Root, error) {
	if err := root.Mkdir(documentDir, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return nil, errors.New("cannot create Google document collection")
	}
	if err := checkCollection(root); err != nil {
		return nil, err
	}
	dir, err := root.OpenRoot(documentDir)
	if err != nil {
		return nil, errors.New("cannot open Google document collection")
	}
	marker, err := dir.OpenFile(documentMarker, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err == nil {
		err = marker.Close()
	}
	if err != nil && !errors.Is(err, os.ErrExist) {
		_ = dir.Close()
		return nil, errors.New("cannot mark Google document collection")
	}
	return dir, nil
}

func publishDocument(root *os.Root, name string, data []byte) error {
	tmp := ".grove-stage-" + rand.Text()
	f, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return errors.New("cannot stage Google document")
	}
	defer func() { _ = root.Remove(tmp) }()
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil || closeErr != nil || root.Link(tmp, name) != nil {
		return errors.New("cannot publish Google document without replacement")
	}
	return nil
}

func documentBase(doc Entry) string {
	title := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return '_'
		}
		return r
	}, doc.Remote.Name)
	title = strings.TrimLeft(title, ". ")
	if title == "" {
		title = "Document"
	}
	runes := []rune(title)
	key := sha256.Sum256([]byte(doc.Remote.ID + "\x00" + doc.Path))
	return fmt.Sprintf("%s [%x]", string(runes[:min(len(runes), 48)]), key[:8])
}

func ensureLink(root *os.Root, name, link string) error {
	data := []byte(`<!doctype html><meta charset="utf-8"><meta name="referrer" content="no-referrer"><meta http-equiv="refresh" content="0;url=` + link + `"><a href="` + link + `">Open in Google Drive</a>`)
	info, err := root.Lstat(name)
	if errors.Is(err, os.ErrNotExist) {
		return publishDocument(root, name, data)
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() != int64(len(data)) {
		return errDocumentCollision
	}
	current, err := root.ReadFile(name)
	if err != nil || !bytes.Equal(current, data) {
		return errDocumentCollision
	}
	return nil
}

type documentExporter interface {
	Export(context.Context, string, string) ([]byte, error)
}

func exportDocument(ctx context.Context, root *os.Root, api drive.API, f drive.File, name, mime string) error {
	info, err := root.Lstat(name)
	if err == nil && info.Mode().IsRegular() {
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return errDocumentCollision
	}
	exporter, ok := api.(documentExporter)
	if !ok || !f.CanDownload {
		return errors.New("cannot export Google document")
	}
	data, err := exporter.Export(ctx, f.ID, mime)
	if err != nil {
		return err
	}
	current, err := api.Get(ctx, f.ID)
	if err != nil {
		return err
	}
	if current.ID != f.ID || current.Name != f.Name || current.MIMEType != f.MIMEType || current.Version != f.Version || !slices.Equal(current.Parents, f.Parents) || !current.CanDownload || !current.OwnedByMe || current.Trashed || current.ExplicitlyTrashed || current.DriveID != "" {
		return errors.New("cannot publish a Google document changed during export")
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return publishDocument(root, name, data)
}

func syncDocuments(ctx context.Context, root *os.Root, api drive.API, docs []Entry, mode string) (err error) {
	if len(docs) == 0 {
		return nil
	}
	dir, err := openCollection(root)
	if err != nil {
		return err
	}
	defer closeResult(dir.Close, &err)
	var first error
	for _, doc := range docs {
		if err = ctx.Err(); err != nil {
			return err
		}
		f := doc.Remote
		kind := editors[f.MIMEType]
		base := documentBase(doc)
		link := "https://docs.google.com/" + kind.route + "/d/" + f.ID + "/edit"
		if err = ensureLink(dir, base+".html", link); err != nil {
			return err
		}
		if mode == "" || mode == "links" {
			continue
		}
		ext, mime := kind.ext, kind.mime
		if mode == "pdf" {
			ext, mime = ".pdf", "application/pdf"
		}
		if err = exportDocument(ctx, dir, api, f, base+" v"+f.Version+ext, mime); err != nil && first == nil {
			first = err
		}
	}
	return first
}
