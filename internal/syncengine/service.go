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
	Bandwidth      *drive.Bandwidth
	RecordActivity bool
	Progress       func(PendingTransfers)
	RegistryDir    string
	OpenAPI        func(context.Context, string, string) (drive.API, func() error, error)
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
	opts.recordActivity = s.RecordActivity
	return runProfile(ctx, opts, registry, prepare, func(ctx context.Context) (drive.API, func() error, error) { return open(ctx, opts.TokenFile, access) })
}

func (s Service) defaultOpenAPI(ctx context.Context, token, access string) (drive.API, func() error, error) {
	session, err := auth.OpenSession(ctx, token, access)
	if err != nil {
		return nil, nil, err
	}
	return drive.NewClient(session.HTTPClient, drive.ClientOptions{Bandwidth: s.Bandwidth}), session.Close, nil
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
	if opts.InitialFolderIDs != nil {
		if !isNew {
			return result, errors.New("initial folder selection requires a new profile")
		}
		state.Selection = initialSelection(opts.InitialFolderIDs)
		if _, err := validateState(state, state.Binding); err != nil {
			return result, err
		}
	}
	partial := state.Selection != nil && state.Selection.Mode == "include"
	if opts.TwoWay || opts.deletionResolutionID != "" {
		if partial && ((!state.PopulationComplete && opts.deletionResolutionID == "") || state.Selection.Revision == 0) {
			return result, errors.New("two-way sync requires a populated selection")
		}
		if state.Selection.NeedsDownload() {
			return result, errors.New("run download-only sync to reconcile the selection before two-way sync")
		}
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
	snapshot, err := state.scan(ctx, api, opts.RemoteRoot)
	if err != nil {
		return result, err
	}
	if prepare {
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
			return result, err
		}
		return result, lease.Close()
	}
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
	if isNew {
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
	var recoveringTrash *Journal
	if state.Transaction != nil && state.Transaction.Operation.Kind == OpTrash {
		copy := *state.Transaction
		recoveringTrash = &copy
	}
	activity := openActivity(opts.ProfileDir, opts.recordActivity)
	defer activity.flush()
	recovery := activity.recovering(state)
	err = ex.recover(ctx, snapshot)
	if recovery != nil {
		recovery(err, false)
	}
	if err != nil {
		return result, err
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
	includes := state.folderScope(snapshot)
	rules := state.rules()
	local, err := scanLocalFiltered(ctx, root, nil, includes, rules, snapshot.ignorePathKinds)
	if err != nil {
		return result, err
	}
	if len(snapshot.documents) > 0 {
		names := make(map[string]bool, len(local))
		for _, item := range local {
			names[item.Path] = true
		}
		for _, doc := range snapshot.documents {
			if names[doc.Path] {
				return result, errDocumentCollision
			}
		}
	}
	if opts.TwoWay {
		if !state.PopulationComplete && opts.deletionResolutionID == "" {
			return result, errors.New("two-way sync requires a populated profile")
		}
		if state.Version == 1 {
			state, err = migrateState(opts.ProfileDir, state)
			if err != nil {
				return result, err
			}
		}
		state, err = migrateUploadState(opts.ProfileDir, state)
		if err != nil {
			return result, err
		}
	}
	restoring := restorationScope(state.Selection, snapshot)
	planningState := state
	if state.filtered() {
		planningState = scopedBaseline(state, snapshot, includes)
	}
	var plan Plan
	if opts.deletionResolutionID != "" {
		plan, err = BuildDeletionResolutionPlan(snapshot, local, planningState, opts.deletionResolutionID)
	} else if opts.TwoWay {
		plan, err = BuildTwoWayPlan(snapshot, local, planningState)
	} else if !state.PopulationComplete && len(state.Conflicts) > 0 {
		plan, err = BuildRestorationPlan(snapshot, local, planningState)
	} else {
		if restoring != nil {
			plan, err = buildSelectionRestorationPlan(snapshot, local, planningState, restoring)
		} else {
			plan, err = BuildPlan(snapshot, local, planningState)
		}
	}
	if err != nil {
		return result, err
	}
	work := false
	for _, op := range plan.Operations {
		if op.Kind != "skip" {
			work = true
			break
		}
	}
	if !opts.TwoWay && state.Version == 1 {
		state, err = migrateState(opts.ProfileDir, state)
		if err != nil {
			return result, err
		}
	}
	if !opts.TwoWay && appendOnlyInitial(state, plan) {
		_, ex.anonymous = api.(*drive.Client)
		writer := &initialWriter{profile: opts.ProfileDir}
		defer writer.close()
		state.probeChanges = make(map[string]FileIdentity)
		ex.save = func() error { return writer.save(state) }
	}
	if work {
		needsMove := false
		for _, op := range plan.Operations {
			if (state.filtered() || restoring != nil) && op.Kind == OpMove {
				return result, errors.New("selective sync needs reconciliation before moving local entries")
			}
			if op.Kind == OpMove || op.Kind == OpReplace {
				needsMove = true
			}
		}
		if needsMove {
			if err = probeMove(root, &state, save); err != nil {
				return result, err
			}
		}
		if err = probeDestination(root, probeSnapshot(snapshot, planningState.Completed, local), &state, ex.save); err != nil {
			return result, err
		}
	}
	var queue *mediaQueue
	if client, ok := api.(*drive.Client); ok && !state.PopulationComplete && !opts.TwoWay {
		reads, cancel := context.WithCancel(ctx)
		window := opts.InitialReadWindow
		if window <= 0 || window > maxMediaWindow {
			window = defaultMediaWindow
		}
		queue = &mediaQueue{window: window, client: client, ctx: reads, pending: make(map[string]*mediaBuffer)}
		defer queue.workers.Wait()
		defer cancel()
		ex.reads = queue
	}
	completed := trackTransfers(plan, state.Conflicts, opts.progress)
	for index := 0; index < len(plan.Operations); index++ {
		op := plan.Operations[index]
		if queue != nil {
			queue.fill(plan.Operations[index:])
		}
		if err = activity.execute(ctx, &ex, op); err != nil {
			return result, err
		}
		if completed != nil {
			completed(op)
		}
		cloudRestore := op.Kind == OpConflict && op.Conflict != nil && op.Conflict.Deletion && op.ResolutionSide == SideCloud
		partialLocalResolution := op.Kind == OpTrash && opts.deletionResolutionID != "" && !state.PopulationComplete
		if cloudRestore || partialLocalResolution {
			if partialLocalResolution {
				result.Trashed += len(op.RemoteSubtree)
			}
			snapshot, err = state.scan(ctx, api, opts.RemoteRoot)
			if err != nil {
				return result, err
			}
			planningState = state
			if state.filtered() {
				includes = state.folderScope(snapshot)
				planningState = scopedBaseline(state, snapshot, includes)
			}
			local, err = scanLocalFiltered(ctx, root, nil, includes, rules, snapshot.ignorePathKinds)
			if err != nil {
				return result, err
			}
			plan, err = BuildRestorationPlan(snapshot, local, planningState)
			if err != nil {
				return result, err
			}
			for _, restoreOp := range plan.Operations {
				if restoreOp.Kind == OpMove || restoreOp.Kind == OpReplace {
					if err = probeMove(root, &state, save); err != nil {
						return result, err
					}
					break
				}
			}
			if err = probeDestination(root, probeSnapshot(snapshot, planningState.Completed, local), &state, save); err != nil {
				return result, err
			}
			completed = trackTransfers(plan, state.Conflicts, opts.progress)
			index = -1
			continue
		}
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
	if !state.PopulationComplete || restoring != nil {
		next := state
		next.PopulationComplete = true
		if restoring != nil {
			next.Selection = completeSelection(state.Selection)
		}
		if err = ex.persist(next); err != nil {
			return result, err
		}
	}
	return result, syncDocuments(ctx, root, api, snapshot.documents, state.Documents)
}
func closeResult(close func() error, err *error) {
	if closeErr := close(); closeErr != nil {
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
