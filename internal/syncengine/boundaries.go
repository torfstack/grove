package syncengine

import (
	"context"
	"io"
	"os"

	"github.com/torfstack/grove/internal/drive"
)

// Snapshots share nested storage. Copy slices and pointers before editing them.
func (e *executor) snapshot() State {
	if e.state == nil {
		return State{}
	}
	return *e.state
}

type mediaReader interface {
	Get(context.Context, string) (drive.File, error)
	Download(context.Context, string, io.Writer) error
}

type uploadSource struct {
	root        *os.Root
	profileDir  string
	requireFile func(context.Context, string, Completed) error
}

func (e *executor) source() uploadSource {
	return uploadSource{root: e.root, profileDir: e.profileDir, requireFile: e.requireFile}
}

type conflictHandler struct {
	root        *os.Root
	profileDir  string
	api         mediaReader
	snapshot    func() State
	source      uploadSource
	persist     func(State) error
	parentSync  func(string) error
	inspectFile func(context.Context, string, Completed) (bool, error)
	requireFile func(context.Context, string, Completed) error
	upload      func(context.Context, Operation) error
}

func (e *executor) conflicts() *conflictHandler {
	return &conflictHandler{
		root: e.root, profileDir: e.profileDir, api: e.api, snapshot: e.snapshot, source: e.source(),
		persist: e.persist, parentSync: e.parentSync, inspectFile: e.inspectFile, requireFile: e.requireFile,
		upload: e.uploads().upload,
	}
}

type uploadJournal interface {
	journal(Journal) error
	clearJournal() error
	commitJournal(Journal) error
	persist(State) error
}

type revisionStore interface {
	ListRevisions(context.Context, string) ([]drive.Revision, error)
	SetRevisionKeepForever(context.Context, string, string, bool) error
	DownloadRevision(context.Context, string, string, io.Writer) error
}

type uploadReplay struct {
	shared bool
	uploadJournal
	profileDir          string
	snapshot            func() State
	api                 mediaReader
	mutation            revisionStore
	resumeUploads       bool
	currentUploadRemote func(context.Context, Entry) error
	verifyWriteParent   func(context.Context, Entry) error
}

func (e *executor) replay() *uploadReplay {
	return &uploadReplay{shared: e.shared, uploadJournal: e, profileDir: e.profileDir, snapshot: e.snapshot,
		api: e.api, mutation: e.mutation, resumeUploads: e.resumeUploads,
		currentUploadRemote: e.currentUploadRemote, verifyWriteParent: e.verifyWriteParent}
}

type contentWriter interface {
	GenerateIDs(context.Context, int) ([]string, error)
	CreateWithID(context.Context, string, drive.Create, io.Reader, int64) (drive.File, error)
	UpdateContent(context.Context, string, drive.Update, io.Reader, int64) (drive.File, error)
}

type uploadWriter struct {
	*uploadReplay
	source     uploadSource
	remoteRoot string
	writes     contentWriter
}

func (e *executor) uploads() *uploadWriter {
	return &uploadWriter{uploadReplay: e.replay(), source: e.source(), remoteRoot: e.remoteRoot, writes: e.mutation}
}

type downloadSession struct {
	shared        bool
	reads         *mediaQueue
	anonymous     bool
	nextRead      *mediaBuffer
	completionDue bool
}

type downloadPublisher struct {
	*downloadSession
	root            *os.Root
	snapshot        func() State
	api             mediaReader
	persist         func(State) error
	finish          func(Entry, string) error
	flushCompletion func() error
	parentSync      func(string) error
	removeVerified  func(context.Context, string, Completed) error
}

func (e *executor) downloads() *downloadPublisher {
	return &downloadPublisher{downloadSession: &e.downloadSession, root: e.root, snapshot: e.snapshot, api: e.api,
		persist: e.persist, finish: e.finish, flushCompletion: e.flushCompletion, parentSync: e.parentSync, removeVerified: e.removeVerified}
}
