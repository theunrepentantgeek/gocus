# Proposal

## Why

gocus analyses a Go codebase by having independent providers post facts to a shared blackboard. Every later analysis step needs to know where the Git repository, Go modules, packages, `testdata` and `recordings` folders are, so the first provider to build is `DirectoryScanner`, which discovers that directory structure from one or more starting roots.

## What Changes

- Add a shared `internal/fact` package holding the directory facts (`RootDirectory`, `GitDirectory`, `ModuleDirectory`, `PackageDirectory`, `TestdataDirectory`, `RecordingDirectory`). Each fact is just a fully qualified folder path.
- Add a shared `fact.FatalError` fact (provider name and message) that any provider posts when it cannot produce a faithful result. A later provider will react to it by shutting down.
- Define well-known source-name constants in `internal/fact` for all directory and fatal-error fact types, so consumers can subscribe to their producers' completion boundaries.

- Add the `internal/providers/directoryscanner` provider, exposed as `directoryscanner.Register(board)`. It joins the blackboard as a participant, assesses every directory from each root up to the closest Git directory, and recursively assesses the root and its descendants. Each assessment publishes all applicable directory facts.
- Add a strict godog acceptance suite that runs the scanner against the gocus checkout itself, and gomega unit tests for edge cases on small temporary trees.
- Commit a `recordings/` fixture folder beside the feature files so the acceptance suite can check `RecordingDirectory` discovery.

## Capabilities

### New Capabilities

- `directory-discovery`: Discovering the Git, module, package, `testdata` and `recordings` directories that surround and lie beneath gocus scan roots, and publishing them as unique directory facts.
- `fatal-error-reporting`: How providers report conditions that prevent a faithful analysis, as facts on the blackboard rather than Go errors.

### Modified Capabilities

None.

## Impact

- New packages: `internal/fact`, `internal/providers/directoryscanner`.
- Updates `internal/providers/README.md` so it matches the agreed rules for scan boundaries, skipping and errors.
- Dependencies `blackboard`, `godog`, `godogext` and `gomega` move from indirect to direct use in `go.mod`.
- Acceptance tests depend on the layout of the gocus repository and assert found and not-found membership instead of exact sets, so they stay stable as the repo grows.
