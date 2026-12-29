# Sync architecture audit

Historical baseline. [Decision 0054](decisions/0054-state-commit.md) records the subsequent fixes.

[GROV-107](https://torfstack.atlassian.net/browse/GROV-107) · [Source baseline 5246653](https://github.com/torfstack/grove/tree/5246653) · Linux amd64

**Fix conflict rollback before decomposing the executor.** A rejected save can leave two copies of the same conflict in memory. The package graph is currently clean. Shared mutable state across operations deserves attention first. This audit describes existing behavior and recommends follow-ups. It changes no production code or enforcement policy.

## Reproduced failure

In [forgetConflict](https://github.com/torfstack/grove/blob/5246653/internal/syncengine/upload_execute.go#L709), copying the state copies the slice header. Filtering into `next.Conflicts[:0]` reuses the original array. Removing A from [A, B] overwrites A with B before [persist](../internal/syncengine/journal.go#L14) captures the previous state. On failure it restores the old length and the already changed contents.

A temporary Go test overlay called the real method with two synthetic conflicts and a save callback returning an error without writing. It returned that error and left [B, B] in memory. The transfer loop returns on error. This probe demonstrates a failed in-memory rollback. It does not show a later save of those entries, loss of a real file or corruption on disk.

[GROV-131](https://torfstack.atlassian.net/browse/GROV-131) contains the reproducer. Start by testing first and middle removals, successful removal and stage cleanup. Compare the existing [withoutConflict](../internal/syncengine/resolution_recovery.go) helper, which builds a separate slice. Test a write followed by an error separately and reopen the profile to see which version is visible.

## Dependencies and concentration

The production graph below uses `go list -deps ./...` at the module root, excluding tests and the hidden CI tooling. An edge is one ordered pair of local packages with a direct import.

| Linux build | Local packages | Local edges | Direct importers of syncengine | Forbidden paths from engine |
| --- | ---: | ---: | ---: | ---: |
| Default | 18 | 40 | 6 | 0 |
| grove_desktop | 19 | 46 | 7 | 0 |

In both builds the engine directly imports auth, drive, privatefs and userpaths. No other local package is reachable from it. Its callers are cmd/grove, cmd/grove-files, cli, daemon, desktop and tray, plus cmd/grove-desktop in the tagged build. Neither graph reaches the four forbidden internal packages, Cobra or Wails **from the engine**. [Depguard](../.golangci.yml) already checks direct imports. Indirect paths remain a review responsibility.

The source tree contains 89 executor method declarations in 18 production files. Linux builds select 88 in 17 files because anonymous download has a non-Linux fallback. Upload execution (22), upload recovery (13) and journaling (10) together account for 45 of 88. The 844 lines of [upload_execute.go](https://github.com/torfstack/grove/blob/5246653/internal/syncengine/upload_execute.go) cover staging, revision capture, conflict resolution and publication as well as sending bytes.

The [executor](../internal/syncengine/execute.go) holds 12 fields. File counts here are textual references through e or ex, including reads. They indicate where to review changes, not how many writers exist.

| Current responsibility | Fields | Example reach |
| --- | --- | --- |
| Destination and profile | root, profileDir, remoteRoot | root in 11 files |
| Remote reads and writes | api, mutation, resumeUploads | mutation in 4 |
| Prefetch and publication | reads, anonymous, nextRead, completionDue | completionDue in 2 |
| State and persistence | state, save | state in 15, save in 5, persist calls in 6 |

## Write ownership and failure semantics

[runProfile and runLocked](../internal/syncengine/service.go) acquire the profile lock before loading state and hold the destination lease for ordinary sync. Preparation also takes the daemon lease and has its own destination path. A scan error stops the run before planning. An incomplete listing must never authorize deletion. [Explicit upload recovery](../internal/syncengine/recovery_service.go) also loads locked state and reserves the destination. Preserve these scopes across recovery, planning, publication and cleanup.

The service binds the save callback to the run's state. An append-only initial run can switch the executor to [initialWriter](../internal/syncengine/initial_state.go), which can store a synced history prefix and stops accepting saves after failure. The [ordinary writer](../internal/syncengine/state.go) calls [writeRecord](../internal/privatefs/record.go#L66). It syncs the temporary file, renames it and then syncs the directory. A directory error can follow a successful rename. A returned error alone cannot identify the visible revision.

The seven direct executor save calls fall into these groups. Service setup, destination probes and other profile writers are outside this count.

| Caller | State at the save boundary | On failure |
| --- | --- | --- |
| journal.go · persist | Install proposed state and clear completionDue | Restore previous top-level state. Shared backing storage may already have changed. |
| execute.go · flushCompletion | Clear the outstanding completion flag | Return error without a second flush. |
| execute.go · populate, publishDownload | Set intent before creation, then mark verified before publication | Stop before the corresponding filesystem action. In-memory pending state has changed. |
| recover.go · recover | Clear pending after temporary cleanup on the missing destination path | Return the error. Check the visible record on restart. |
| upload_execute.go · recordConflict | Append a staged conflict before resolution | Abort resolution. The append remains in memory. Deletion conflicts instead build a fresh list and call persist. |
| upload_execute.go · commitCloudCandidate | Apply the baseline before forgetting the conflict | Return before forgetting it. Test reopening after each of the two saves. |

The different save paths alone do not prove a defect. In particular, [combined completion](decisions/0050-combined-journal.md) deliberately lets memory advance by one file while the previous verified record remains recoverable. The next verified save can commit both transitions. Never retry a failed combined save on exit. Preserve the separate flush before fallback or waiting for stale media.

## Proposed sequence

1. [GROV-111](https://torfstack.atlassian.net/browse/GROV-111) adds failure tests. Start with rejected and visible-but-reported-failed saves during resolution and upload cleanup. Reopen with two conflicts, verify stage ownership and preserve unrelated edits. Exercise named download intent and publication, Drive backoff cancellation and service ownership changes. Reuse existing combined-save and exclusion tests.
2. [GROV-115](https://torfstack.atlassian.net/browse/GROV-115) fixes the demonstrated aliasing and defines which updates need independent storage. Keep durable write order explicit. Test journal write counts and lock release before changing other save paths.
3. [GROV-119](https://torfstack.atlassian.net/browse/GROV-119) separates candidate verification and conflict handling first, then remote upload and replay, then download publication and queue lifetime. Pass only needed dependencies. Keep a single owner of ordered state commits and leases. Compare failure traces before and after each extraction.
4. [GROV-124](https://torfstack.atlassian.net/browse/GROV-124) reviews the [four short duplicate pairs](decisions/0053-maintainability-limits.md) individually. Keep the 150-token gate unchanged.
5. [GROV-127](https://torfstack.atlassian.net/browse/GROV-127) trials a transitive import check with an intentionally forbidden indirect path and a permitted control. Compare a Go graph check and dedicated tooling. Keep size, coupling, parameters, results, dead code and shorter clone reports advisory during evaluation. Check build variants before treating any declaration as unused.

## Reproduction

Run from the root of the baseline with the pinned tools. The declaration pattern matches this revision's receiver syntax. It includes the unnamed non-Linux receiver. This is a snapshot, not a general Go parser.

```sh
mise exec -- python3 - <<'PY'
import collections, pathlib, re, subprocess

prefix = "github.com/torfstack/grove/"
engine = prefix + "internal/syncengine"
blocked = [prefix + "internal/" + p for p in ("cli", "desktop", "tray", "daemon")]
blocked += ["github.com/wailsapp/wails", "github.com/spf13/cobra"]
root = pathlib.Path("internal/syncengine")
sources = {p.name: p.read_text() for p in root.glob("*.go")
           if not p.name.endswith("_test.go")}

def inventory(files):
    counts = collections.Counter()
    for f in files:
        for declaration in re.findall(r"^func \((?:\w+ )?\*executor\) (\w+)\(", sources[f], re.M):
            counts[f] += 1
    print(sum(counts.values()), len(counts), counts.most_common(3))

inventory(sorted(sources))
for field in ("state", "save", "persist", "completionDue", "mutation", "root"):
    pattern = r"\b(?:e|ex)\." + field + r"\b"
    hits = [name for name, src in sources.items() if re.search(pattern, src)]
    print(field, len(hits), sorted(hits))
for tags in ("", "grove_desktop"):
    fmt = '{{.ImportPath}}|{{join .Imports " "}}|{{join .GoFiles " "}}'
    rows = subprocess.check_output(["go", "list", "-deps", "-tags="+tags,
                                    "-f", fmt, "./..."], text=True).splitlines()
    graph, local = {}, {}
    for row in rows:
        name, imports, files = row.split("|")
        graph[name] = set(imports.split())
        if name.startswith(prefix):
            local[name] = {i for i in graph[name] if i.startswith(prefix)}
        if name == engine:
            inventory(files.split())
    seen, todo = set(), [engine]
    while todo:
        node = todo.pop()
        if node not in seen:
            seen.add(node)
            todo.extend(graph.get(node, set()) - seen)
    print(tags or "default", len(local), sum(map(len, local.values())))
    print("direct", sorted(local[engine]))
    print("indirect only", sorted((seen & local.keys()) - local[engine] - {engine}))
    print("importers", sorted(k for k in local if engine in local[k]))
    print("forbidden", sorted(k for k in seen if any(k == b or k.startswith(b+"/") for b in blocked)))
PY
wc -l internal/syncengine/upload_execute.go
rg -n 'e\.save\(' internal/syncengine -g '*.go' -g '!*_test.go'
```

These four existing offline tests passed with the race detector. They cover combined publication, ambiguous saves, recovery exclusion and resource lifetime. The separate failing overlay is attached as source in [GROV-131](https://torfstack.atlassian.net/browse/GROV-131).

```sh
mise exec -- go test -race -count=1 -run '^Test(CombinedPublicationCrash|CombinedCompletion|InspectRecoveryExclusionAndCancellation|RetryRecoveryResourceBoundaries)$' ./internal/syncengine
```
