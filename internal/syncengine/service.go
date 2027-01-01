package syncengine

import (
	"context"
	"errors"
	"github.com/torfstack/grove/internal/auth"
	"github.com/torfstack/grove/internal/drive"
	"github.com/torfstack/grove/internal/privatefs"
	"github.com/torfstack/grove/internal/userpaths"
	"os"
	"path/filepath"
	"slices"
)

type Service struct {
	SharedAccess             bool
	SkipUnsupportedDownloads bool
	Transfers                drive.TransferHooks
	Bandwidth                *drive.Bandwidth
	RecordActivity           bool
	Progress                 func(PendingTransfers)
	BeginTransfers           func(TransferPlan)
	RegistryDir              string
	OpenAPI                  func(context.Context, string, string) (drive.API, func() error, error)
}

func Run(ctx context.Context, opts Options) (Result, error) { return (Service{}).Run(ctx, opts) }
func (s Service) Run(ctx context.Context, opts Options) (Result, error) {
	return s.run(ctx, opts, false)
}

func (s Service) PrepareDownload(ctx context.Context, opts Options) error {
	if opts.TwoWay {
		return errors.New("profile preparation requires download mode")
	}
	_, err := s.run(ctx, opts, true)
	return err
}

func (s Service) run(ctx context.Context, opts Options, prepare bool) (Result, error) {
	registry := s.RegistryDir
	if registry == "" {
		var err error
		registry, err = registryPath()
		if err != nil {
			return Result{}, err
		}
	}
	open := s.OpenAPI
	if open == nil {
		open = s.defaultOpenAPI
	}
	access := "read-only"
	if opts.TwoWay {
		access = "read-write"
	}
	opts.sharedAccess = s.SharedAccess
	opts.recordActivity = s.RecordActivity
	opts.skipUnsupported = s.SkipUnsupportedDownloads && !opts.TwoWay
	return runProfile(ctx, opts, registry, prepare, func(ctx context.Context) (drive.API, func() error, error) { return open(ctx, opts.TokenFile, access) })
}

func (s Service) defaultOpenAPI(ctx context.Context, token, access string) (drive.API, func() error, error) {
	session, err := auth.OpenSession(ctx, token, access)
	if err != nil {
		return nil, nil, err
	}
	return drive.NewClient(session.HTTPClient, drive.ClientOptions{Transfers: s.Transfers, Bandwidth: s.Bandwidth}), session.Close, nil
}

func run(ctx context.Context, opts Options, registry string, open func(context.Context) (drive.API, func() error, error)) (result Result, err error) {
	return runProfile(ctx, opts, registry, false, open)
}

func runProfile(ctx context.Context, opts Options, registry string, prepare bool, open func(context.Context) (drive.API, func() error, error)) (result Result, err error) {
	opts, err = canonicalOptions(opts)
	if err != nil {
		return result, err
	}
	if prepare {
		if err := os.MkdirAll(opts.ProfileDir, 0700); err != nil {
			return result, errors.New("cannot create profile directory")
		}
		lease, err := privatefs.AcquireLease(filepath.Join(opts.ProfileDir, "daemon.lock"))
		if err != nil {
			return result, err
		}
		defer closeResult(lease.Close, &err)
	}
	profileLock, err := privatefs.Acquire(filepath.Join(opts.ProfileDir, "profile.lock"))
	if err != nil {
		return result, err
	}
	defer closeResult(profileLock.Close, &err)
	binding := Binding{RemoteRoot: opts.RemoteRoot, LocalDir: opts.LocalDir, TokenFile: opts.TokenFile}
	state, err := loadState(opts.ProfileDir, binding)
	if err != nil {
		return result, err
	}
	_, statErr := os.Lstat(filepath.Join(opts.ProfileDir, "state.json"))
	if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
		return result, errors.New("cannot inspect profile state")
	}
	isNew := errors.Is(statErr, os.ErrNotExist)
	if prepare && !isNew {
		partial := state.Selection != nil && state.Selection.Mode == "include"
		if partial != (opts.InitialFolderIDs != nil) || partial && !slices.Equal(state.Selection.FolderIDs, opts.InitialFolderIDs) {
			return result, errors.New("profile selection does not match setup")
		}
		if err := ctx.Err(); err != nil {
			return result, err
		}
		lease, err := registerDestination(registry, opts.ProfileDir, opts.LocalDir)
		if err != nil {
			return result, err
		}
		return result, lease.Close()
	}
	return runLocked(ctx, opts, registry, state, isNew, prepare, open)
}

func runLocked(ctx context.Context, opts Options, registry string, state State, isNew, prepare bool, open func(context.Context) (drive.API, func() error, error)) (result Result, err error) {
	if err := validateRunSelection(opts, &state, isNew); err != nil {
		return result, err
	}
	if err = ctx.Err(); err != nil {
		return result, err
	}
	var lease *destinationLease
	if !prepare {
		lease, err = registerDestination(registry, opts.ProfileDir, opts.LocalDir)
		if err != nil {
			return result, err
		}
		defer closeResult(lease.Close, &err)
	}
	if isNew {
		if opts.TwoWay {
			return result, errors.New("two-way sync requires a populated profile")
		}
		if err = checkInitialDestination(opts.LocalDir); err != nil {
			return result, err
		}
	}
	if err = ctx.Err(); err != nil {
		return result, err
	}
	api, closeAPI, err := open(ctx)
	if err != nil {
		return result, err
	}
	defer closeResult(closeAPI, &err)
	if opts.TwoWay {
		if _, ok := api.(drive.SyncMutationAPI); !ok {
			return result, errors.New("two-way sync requires a mutation-capable Drive API")
		}
	}
	opts.registry = registry
	newDiscovery := opts.sharedAccess && !state.DesktopLinks
	state.DesktopLinks = opts.sharedAccess || state.DesktopLinks
	snapshot, err := state.scanForRun(ctx, api, opts.RemoteRoot, opts.skipUnsupported)
	if err != nil {
		return result, err
	}
	if state.DesktopLinks {
		changed, err := state.discoverShortcuts(snapshot.shortcuts)
		if err != nil {
			return result, err
		}
		snapshot.linksChanged = newDiscovery || changed
	}
	if prepare {
		state.SkippedFiles = snapshot.skipped
		return result, prepareDestination(ctx, registry, opts, state)
	}
	return runWithDestination(ctx, opts, lease, state, isNew, api, snapshot)
}

func validateRunSelection(opts Options, state *State, isNew bool) error {
	if opts.InitialFolderIDs != nil {
		if !isNew {
			return errors.New("initial folder selection requires a new profile")
		}
		state.Selection = initialSelection(opts.InitialFolderIDs)
		if _, err := validateState(*state, state.Binding); err != nil {
			return err
		}
	}
	partial := state.Selection != nil && state.Selection.Mode == "include"
	if opts.TwoWay || opts.deletionResolutionID != "" {
		if partial && ((!state.PopulationComplete && opts.deletionResolutionID == "") || state.Selection.Revision == 0) {
			return errors.New("two-way sync requires a populated selection")
		}
		if state.Selection.NeedsDownload() {
			return errors.New("run download-only sync to reconcile the selection before two-way sync")
		}
	}
	return nil
}

func prepareDestination(ctx context.Context, registry string, opts Options, state State) error {
	lease, err := reserveDestination(registry, opts.ProfileDir, opts.LocalDir, func(lease *destinationLease) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := checkInitialDestination(opts.LocalDir); err != nil {
			return err
		}
		if err := os.Mkdir(opts.LocalDir, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return errors.New("cannot create destination")
		}
		if err := lease.attachDirectory(opts.LocalDir); err != nil {
			return err
		}
		return saveState(opts.ProfileDir, state)
	})
	if err != nil {
		return err
	}
	return lease.Close()
}

func runWithDestination(ctx context.Context, opts Options, lease *destinationLease, state State, isNew bool, api drive.API, snapshot Snapshot) (result Result, err error) {
	if err = os.Mkdir(opts.LocalDir, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return result, errors.New("cannot create destination")
	}
	if err = lease.attachDirectory(opts.LocalDir); err != nil {
		return result, err
	}
	root, err := os.OpenRoot(opts.LocalDir)
	if err != nil {
		return result, errors.New("cannot open rooted destination")
	}
	defer closeResult(root.Close, &err)
	save := func() error { return saveState(opts.ProfileDir, state) }
	if isNew || snapshot.linksChanged {
		if err = save(); err != nil {
			return result, err
		}
	}
	if err = clearProbe(root, &state, save); err != nil {
		return result, err
	}
	ex := executor{root: root, profileDir: opts.ProfileDir, remoteRoot: opts.RemoteRoot, api: api, state: &state, save: save}
	ex.resumeUploads = opts.TwoWay
	if mutation, ok := api.(drive.SyncMutationAPI); ok {
		ex.mutation = mutation
	}
	activity := openActivity(opts.ProfileDir, opts.recordActivity)
	defer activity.flush()
	if err = ex.recoverRun(ctx, snapshot, activity, &result); err != nil {
		return result, err
	}
	r := syncRun{ex: &ex, opts: opts, activity: activity, snapshot: snapshot, save: save, result: &result}
	err = r.run(ctx)
	return result, err
}

func (ex *executor) recoverRun(ctx context.Context, snapshot Snapshot, activity *activityLog, result *Result) error {
	state := ex.state
	var recoveringTrash *Journal
	if state.Transaction != nil && state.Transaction.Operation.Kind == OpTrash {
		pending := *state.Transaction
		recoveringTrash = &pending
	}
	recovery := activity.recovering(*state)
	err := ex.recover(ctx, snapshot)
	if recovery != nil {
		recovery(err, false)
	}
	if err != nil {
		return err
	}
	if recoveringTrash != nil && state.Transaction == nil {
		stillTracked := false
		for _, completed := range state.Completed {
			stillTracked = stillTracked || completed.RemoteID == recoveringTrash.Operation.Entry.Remote.ID
		}
		if !stillTracked {
			result.Trashed += len(recoveringTrash.Operation.RemoteSubtree)
		}
	}
	return nil
}

type syncRun struct {
	sharedRoots   map[string]drive.File
	ex            *executor
	opts          Options
	activity      *activityLog
	snapshot      Snapshot
	save          func() error
	result        *Result
	includes      func(string) bool
	rules         ignoreRules
	local         []LocalEntry
	planningState State
	restoring     func(string) bool
	plan          Plan
}

func (r *syncRun) run(ctx context.Context) error {
	state := r.ex.state
	api := r.ex.api
	if err := r.buildPlan(ctx); err != nil {
		return err
	}
	if !r.opts.TwoWay && appendOnlyInitial(*state, r.plan) {
		_, r.ex.anonymous = api.(*drive.Client)
		writer := &initialWriter{profile: r.opts.ProfileDir}
		defer writer.close()
		state.probeChanges = make(map[string]FileIdentity)
		r.ex.save = func() error { return writer.save(*state) }
	}
	if err := r.probe(); err != nil {
		return err
	}
	if client, ok := api.(*drive.Client); ok && !state.PopulationComplete && !r.opts.TwoWay {
		r.ex.reads = startMediaQueue(ctx, client, r.opts.InitialReadWindow)
		defer r.ex.reads.close()
	}
	if err := r.transfer(ctx); err != nil {
		return err
	}
	if len(state.Shared) > 0 {
		r.ex.save = r.save
		if err := r.syncShared(ctx); err != nil {
			return err
		}
	}
	if !state.PopulationComplete || r.restoring != nil || !slices.Equal(state.SkippedFiles, r.snapshot.skipped) {
		next := *state
		next.SkippedFiles = r.snapshot.skipped
		next.PopulationComplete = true
		if r.restoring != nil {
			next.Selection = completeSelection(state.Selection)
		}
		if err := r.ex.persist(next); err != nil {
			return err
		}
	}
	return syncDocuments(ctx, r.ex.root, api, r.snapshot.documents, state.Documents)
}

func (r *syncRun) buildPlan(ctx context.Context) error {
	state := r.ex.state
	root := r.ex.root
	var err error
	r.includes = state.folderScope(r.snapshot)
	r.rules = state.rules()
	r.local, err = scanLocalFiltered(ctx, root, nil, r.includes, r.rules, r.snapshot.ignorePathKinds)
	if err != nil {
		return err
	}
	if err := checkDocumentPaths(r.snapshot, r.local); err != nil {
		return err
	}
	if r.opts.TwoWay {
		if !state.PopulationComplete && r.opts.deletionResolutionID == "" {
			return errors.New("two-way sync requires a populated profile")
		}
		*state, err = migrateUploadState(r.opts.ProfileDir, *state)
		if err != nil {
			return err
		}
	}
	r.restoring = restorationScope(state.Selection, r.snapshot)
	r.planningState = *state
	if state.filtered() {
		r.planningState = scopedBaseline(*state, r.snapshot, r.includes)
	}
	if r.opts.deletionResolutionID != "" {
		r.plan, err = BuildDeletionResolutionPlan(r.snapshot, r.local, r.planningState, r.opts.deletionResolutionID)
	} else if r.opts.TwoWay {
		r.plan, err = BuildTwoWayPlan(r.snapshot, r.local, r.planningState)
	} else if !state.PopulationComplete && len(state.Conflicts) > 0 {
		r.plan, err = BuildRestorationPlan(r.snapshot, r.local, r.planningState)
	} else {
		if r.restoring != nil {
			r.plan, err = buildSelectionRestorationPlan(r.snapshot, r.local, r.planningState, r.restoring)
		} else {
			r.plan, err = BuildPlan(r.snapshot, r.local, r.planningState)
		}
	}
	if err != nil {
		return err
	}
	return nil
}

func checkDocumentPaths(snapshot Snapshot, local []LocalEntry) error {
	if len(snapshot.documents) > 0 {
		names := make(map[string]bool, len(local))
		for _, item := range local {
			names[item.Path] = true
		}
		for _, doc := range snapshot.documents {
			if names[doc.Path] {
				return errDocumentCollision
			}
		}
	}
	return nil
}

func (r *syncRun) probe() error {
	state := r.ex.state
	root := r.ex.root
	work, needsMove := false, false
	for _, op := range r.plan.Operations {
		if op.Kind == OpSkip {
			continue
		}
		work = true
		if op.Kind == OpMove && (state.filtered() || r.restoring != nil) {
			return errors.New("selective sync needs reconciliation before moving local entries")
		}
		if op.Kind == OpMove || op.Kind == OpReplace {
			needsMove = true
		}
	}
	if !work {
		return nil
	}
	if needsMove {
		if err := probeMove(root, state, r.save); err != nil {
			return err
		}
	}
	return probeDestination(root, probeSnapshot(r.snapshot, r.planningState.Completed, r.local), state, r.ex.save)
}

func (r *syncRun) transfer(ctx context.Context) error {
	state := r.ex.state
	var err error
	completed := trackTransfers(r.plan, state.Conflicts, r.opts.progress, r.opts.beginTransfers)
	for index := 0; index < len(r.plan.Operations); index++ {
		op := r.plan.Operations[index]
		if err = state.checkSharedOperation(op); err != nil {
			return err
		}
		if err = r.ex.executeNext(ctx, r.activity, r.plan.Operations[index:]); err != nil {
			return err
		}
		if completed != nil {
			completed(op)
		}
		cloudRestore := op.Kind == OpConflict && op.Conflict != nil && op.Conflict.Deletion && op.ResolutionSide == SideCloud
		partialLocalResolution := op.Kind == OpTrash && r.opts.deletionResolutionID != "" && !state.PopulationComplete
		if cloudRestore || partialLocalResolution {
			if partialLocalResolution {
				r.result.Trashed += len(op.RemoteSubtree)
			}
			if err := r.replanRestoration(ctx); err != nil {
				return err
			}
			completed = trackTransfers(r.plan, state.Conflicts, r.opts.progress, r.opts.beginTransfers)
			index = -1
			continue
		}
		r.result.recordOperation(op)
	}
	return nil
}

func (r *syncRun) replanRestoration(ctx context.Context) error {
	state := r.ex.state
	root, api := r.ex.root, r.ex.api
	var err error
	r.snapshot, err = state.scan(ctx, api, r.opts.RemoteRoot)
	if err != nil {
		return err
	}
	r.planningState = *state
	if state.filtered() {
		r.includes = state.folderScope(r.snapshot)
		r.planningState = scopedBaseline(*state, r.snapshot, r.includes)
	}
	r.local, err = scanLocalFiltered(ctx, root, nil, r.includes, r.rules, r.snapshot.ignorePathKinds)
	if err != nil {
		return err
	}
	r.plan, err = BuildRestorationPlan(r.snapshot, r.local, r.planningState)
	if err != nil {
		return err
	}
	for _, restoreOp := range r.plan.Operations {
		if restoreOp.Kind == OpMove || restoreOp.Kind == OpReplace {
			if err = probeMove(root, state, r.save); err != nil {
				return err
			}
			break
		}
	}
	if err = probeDestination(root, probeSnapshot(r.snapshot, r.planningState.Completed, r.local), state, r.save); err != nil {
		return err
	}
	return nil
}

func (result *Result) recordOperation(op Operation) {
	switch op.Kind {
	case "download":
		result.Downloaded++
	case OpReplace:
		result.Downloaded++
		result.Updated++
	case OpMove:
		result.Moved++
	case "mkdir":
		result.CreatedDirectories++
	case "skip":
		if entryKind(op.Entry) == "file" {
			result.Skipped++
		}
	case OpUpload:
		result.Updated++
	case OpCreate:
		if op.Local.Kind == "folder" {
			result.CreatedDirectories++
		} else {
			result.Uploaded++
		}
	case OpTrash:
		result.Trashed += len(op.RemoteSubtree)
	}
}

func closeResult(closeFn func() error, err *error) {
	if closeErr := closeFn(); closeErr != nil {
		*err = errors.Join(*err, errors.New("cannot close sync resource"))
	}
}
func registryPath() (string, error) {
	base, err := userpaths.StateHome()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "grove", "destinations"), nil
}
