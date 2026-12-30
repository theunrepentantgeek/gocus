# Tasks

## 1. Facts

- [ ] 1.1 Create `internal/fact` with `RootDirectory`, `GitDirectory`, `ModuleDirectory`, `PackageDirectory`, `TestdataDirectory` and `RecordingDirectory` (each `{Path string}`), `FatalError{Provider, Message string}` and the `RootDirectorySource`, `GitDirectorySource`, `ModuleDirectorySource`, `PackageDirectorySource`, `TestdataDirectorySource`, `RecordingDirectorySource` and `FatalErrorSource` constants. Write doc comments that state the absolute-path convention and source contracts. Verify with `./dev.sh -c "go build ./... && go vet ./..."`.

## 2. Provider registration and upward scan

- [ ] 2.1 Write failing gomega unit tests in `internal/providers/directoryscanner/scanner_test.go` for registration and completion: outputs identified by their `fact` source constants close after `fact.RootDirectorySource` closes, with no roots and with roots. Include a small temp-tree helper.
- [ ] 2.2 Implement `directoryscanner.Register(board) error`: output sources named by the corresponding `fact` constants, a `RootDirectory` subscription, closing outputs and cancelling on completion. Verify the 2.1 tests pass.
- [ ] 2.3 Write failing unit tests for the upward scan: root is the Git top, root below it, `.git` as a file, closest nested module, `go.mod` above the Git root ignored, no Git directory is fatal, no module directory is fatal.
- [ ] 2.4 Implement the upward scan, posting `GitDirectory` and `ModuleDirectory` or a `FatalError`. Verify the 2.3 tests pass.
- [ ] 2.5 Write failing unit tests for invalid roots (relative, missing, regular file) and for continuing with other roots after a failure. Implement root validation and verify the tests pass.

## 3. Downward scan

- [ ] 3.1 Write failing unit tests for discovery: packages, a module root with `.go` files reported as both, folders without `.go` files still scanned, `testdata`/`recordings` inside a package reported and not entered, `testdata`/`recordings` outside a package scanned as ordinary folders.
- [ ] 3.2 Implement the recursive downward scan for module, package, testdata and recording directories. Verify the 3.1 tests pass.
- [ ] 3.3 Write failing unit tests for exclusions (`.git`, `.`/`_` folders, `vendor`, nested repositories via `.git` folder and `.git` file, directory symlinks) and for an unreadable subfolder (skipped when running as root). Implement them and verify the tests pass.
- [ ] 3.4 Write failing unit tests for uniqueness with overlapping roots and duplicate roots. Implement per-type deduplication and verify the tests pass.

## 4. Acceptance suite

- [ ] 4.1 Add the committed fixture `internal/providers/directoryscanner/recordings/.gitkeep`. Verify `git ls-files` lists it.
- [ ] 4.2 Add a strict godog suite in `internal/providers/directoryscanner/acceptance_test.go` with a godogext driver. The driver locates the gocus checkout, turns repo-relative paths into absolute ones, registers the scanner, posts roots through `fact.RootDirectorySource`, waits directly for each output's completion boundary using its source constant, and has found, not-found and uniqueness steps.

- [ ] 4.3 Write feature files under `internal/providers/directoryscanner/testdata/features/` covering: scanning from the repo root (Git, module and package directories found; `openspec` and `.git` not found), scanning from a subfolder (closest Git and module found upward), the scanner's own `testdata` and `recordings` folders found, overlapping roots reporting each fact once, and a missing root reporting a fatal error naming it. Verify with `./dev.sh -c "task test"`.

## 5. Documentation and integration

- [ ] 5.1 Update `internal/providers/README.md` to describe `Register`, the root source contract, `FatalError` reporting, scan boundaries and exclusions. Verify that it agrees with the `directory-discovery` spec.
- [ ] 5.2 Run `go mod tidy` so `blackboard`, `godog`, `godogext` and `gomega` become direct dependencies. Verify `./dev.sh -c "task ci"` passes (format, vet, lint and all tests).
