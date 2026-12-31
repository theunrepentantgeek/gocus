# Design

## Context

There is no Go code in the repository yet. Providers work together through `github.com/theunrepentantgeek/blackboard`, which keeps a separate history for each exact Go type. Producers post through named `Source[F]` handles. Consumers learn that producers have finished from source completion boundaries (`WhenComplete` / `WhenAllSourcesComplete`). Acceptance steps are written with `godogext.Register`, which turns driver method names into step text. It supports only scalar parameters and has no data tables. See `proposal.md` for motivation and the `directory-discovery` and `fatal-error-reporting` specs for the required behavior.

## Goals / Non-Goals

**Goals:**
- Set up the participant pattern that later providers will copy. The provider registers itself on a board it doesn't own, keeps its sources and subscriptions private, and signals completion through source boundaries.
- Keep facts small, comparable value types that can be used directly as map keys and index keys.

**Non-Goals:**
- Orchestration, a CLI, or reacting to `FatalError` (a later provider shuts things down).
- Relationships between facts, such as package to module. Consumers work these out from paths.
- Parallel scanning within one root.

## Decisions

### Facts live in `internal/fact`

Each directory fact is its own struct with a single `Path string` field (`fact.RootDirectory`, `fact.GitDirectory`, `fact.ModuleDirectory`, `fact.PackageDirectory`, `fact.TestdataDirectory`, `fact.RecordingDirectory`). `fact.FatalError{Provider, Message string}` is shared. Source-name constants in `fact` identify the source for each type: `RootDirectorySource`, `GitDirectorySource`, `ModuleDirectorySource`, `PackageDirectorySource`, `TestdataDirectorySource`, `RecordingDirectorySource` and `FatalErrorSource`.

The scanner's output constants have the value `directoryscanner`; source names are scoped to a fact type. `FatalErrorSource` identifies the scanner's fatal-error source, not a source shared by all providers. Future producers of `FatalError` need distinct source names and constants.

- *Why a shared package:* putting facts in provider packages would make every consumer import the provider that produces them, which couples providers to each other. The name `fact` makes call sites read naturally, e.g. `fact.PackageDirectory`.
- *Why path only:* owner fields would make the scanner decide ownership questions (e.g. nested modules) that no consumer needs yet. Adding a field later is cheap.
- *Alternative rejected:* a single `Directory{Kind, Path}` type. Blackboard routes by exact type, so a single type would force every consumer to filter.

### `directoryscanner.Register(board *blackboard.Blackboard) error`

`Register` opens one output source for each fact type it posts (five directory types plus `FatalError`), using the corresponding `fact` source-name constant, and subscribes to `fact.RootDirectory` with `WhenAllSourcesComplete(..., fact.RootDirectorySource)`. The completion callback closes all output sources and cancels the subscription. The only result is an error if a source can't be opened, wrapped with `eris`.

- *Why no returned handles:* the scanner takes part in the run but doesn't control it, so whoever runs the board has nothing to manage on the scanner's behalf.
- *Why a well-known source name:* blackboard can't report "no open sources remain". A shared constant gives an explicit, documented contract. The alternatives (close at the first boundary, or never close) would either lose roots or leave downstream consumers unable to tell when directory facts are complete.
- Callers must call `Register` before opening `fact.RootDirectorySource`. That matches the coding standard of registering consumers before publishing, although blackboard's replay would also tolerate late registration.

### Avoiding repeated directory scans

Each subscription callback runs serially on its own goroutine, so a single
provider-local map keyed by directory path needs no locking. It distinguishes
type assessment from scanning children: an upward assessment does not prevent
a later root from scanning that directory's children. Assessment records the
Git and module marker results used by subsequent upward scans and publishes
all applicable facts once.

### Upward scan

Start at the cleaned root and assess each directory, moving up with
`filepath.Dir` until the first `.git` file or directory. Publish all
applicable facts for each assessed directory, including every module up to
that Git boundary. If there's no Git directory, or no module at or below it,
post a `FatalError`. This uses plain filesystem calls rather than `go-git` or
`go env GOMOD`.

### Downward scan

This is a recursive walk with `os.ReadDir`, not `filepath.WalkDir`, because classifying a folder's children needs that folder's own package status first:

1. If not previously assessed, read the folder's entries and publish all applicable directory facts. If any regular file ends in `.go`, the folder is a package. A `go.mod` file makes it a module.
2. Then look at each child directory entry:
   - Skip symlinks. `DirEntry.Type()` reports `ModeSymlink` for these.
   - Skip `.git`, names starting with `.` or `_`, and `vendor`.
   - Skip any child that contains its own `.git` entry (a nested repository).
   - If the current folder is a package, report a child named `testdata` or `recordings` and don't descend into it.
   - Otherwise, descend.

The exclusion rules apply only to subfolders, never to the root itself. A later
downward walk can scan the children of an ancestor assessed earlier on the
upward path without assessing it again. If any read fails, report a
`FatalError` naming that folder and abandon the rest of that root. Facts
already posted remain; the `FatalError` tells consumers the picture is
incomplete.

### Acceptance suite against the gocus checkout

`internal/providers/directoryscanner/acceptance_test.go` runs a strict godog suite (`Strict: true`) over `testdata/features/*.feature`. The driver finds the gocus root by walking up from the test's working directory to the first `.git`. Feature text uses paths relative to that root, which the driver turns into absolute paths. For each scenario the driver:

1. creates a new board and calls `Register`;
2. subscribes to every output type, waiting on its well-known source's completion;
3. opens `fact.RootDirectorySource`, posts the roots, and closes it;
4. waits for every output's completion boundary, then queries the board for assertions.

Steps check membership and uniqueness, never exact sets, because godogext has no tables and the repository will keep growing. Example method:
`ThenAFolderIsReportedAsPackageDirectory(path string)` becomes `Then folder "internal/fact" is reported as package directory`.

A committed `internal/providers/directoryscanner/recordings/.gitkeep` sits beside `testdata/` so the scanner's own package provides both a `TestdataDirectory` and a `RecordingDirectory`. Behaviors that would require changing the real repository (missing root, unreadable folder, symlinks, nested repositories, vendor) are covered by unit tests.

### Unit tests

`scanner_test.go` uses gomega with small `t.TempDir()` trees, built by a short helper that takes the relative paths of files and folders. Each requirement's edge cases get named subtests. The unreadable-folder test uses `chmod 000` and is skipped when running as root.

## Risks / Trade-offs

- [Acceptance results change as the repository changes] → Assertions cover only stable, intentional paths (`internal/fact`, the scanner package and its `testdata`/`recordings`) plus not-found checks for folders like `openspec` and `.git`.
- [Generated or tool folders such as `tools/` or `out/` gain `.go` files] → They would be reported as packages, which is accurate. Tests don't assert their absence.
- [A leaked or never-closed root source stops completion] → The source owner must close it; this contract is documented on `fact.RootDirectorySource`.
- [Partial facts posted before an unreadable folder is found] → Accepted, because facts are immutable and the accompanying `FatalError` marks the run as untrustworthy.
- [Very large trees scan serially] → Acceptable for now. Parallelism can be added later without changing the specs.
