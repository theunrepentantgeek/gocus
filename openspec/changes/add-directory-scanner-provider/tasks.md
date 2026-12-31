# Tasks

## 1. Facts

- [x] 1.1 Create `internal/fact` with `RootDirectory`, `GitDirectory`, `ModuleDirectory`, `PackageDirectory`, `TestdataDirectory` and `RecordingDirectory` (each `{Path string}`), `FatalError{Provider, Message string}` and the `RootDirectorySource`, `GitDirectorySource`, `ModuleDirectorySource`, `PackageDirectorySource`, `TestdataDirectorySource`, `RecordingDirectorySource` and `FatalErrorSource` constants. Write doc comments that state the absolute-path convention and source contracts. Verify with `./dev.sh -c "go build ./... && go vet ./..."`.

## 2. Provider registration and upward scan

- [x] 2.1 Write failing gomega unit tests in `internal/providers/directoryscanner/scanner_test.go` for registration and completion: outputs identified by their `fact` source constants close after `fact.RootDirectorySource` closes, with no roots and with roots. Include a small temp-tree helper.
- [x] 2.2 Implement `directoryscanner.Register(board) error`: output sources named by the corresponding `fact` constants, a `RootDirectory` subscription, closing outputs and cancelling on completion. Verify the 2.1 tests pass.
- [x] 2.3 Write failing unit tests for the upward scan: root is the Git top, root below it, `.git` as a file, all nested and containing modules and other applicable ancestor facts, `go.mod` above the Git root ignored, no Git directory is fatal, no module directory is fatal.
- [x] 2.4 Implement upward assessment through the closest Git directory, publishing all applicable facts or a `FatalError`. Verify the 2.3 tests pass.
- [x] 2.5 Write failing unit tests for invalid roots (relative, missing, regular file) and for continuing with other roots after a failure. Implement root validation and verify the tests pass.

## 3. Downward scan

- [x] 3.1 Write failing unit tests for discovery: packages, a module root with `.go` files reported as both, folders without `.go` files still scanned, `testdata`/`recordings` inside a package reported and not entered, `testdata`/`recordings` outside a package scanned as ordinary folders.
- [x] 3.2 Implement the recursive downward scan using the shared per-directory assessment and child-traversal state. Verify the 3.1 tests pass.
- [x] 3.3 Write failing unit tests for exclusions (`.git`, `.`/`_` folders, `vendor`, nested repositories via `.git` folder and `.git` file, directory symlinks) and for an unreadable subfolder (skipped when running as root). Implement them and verify the tests pass.
- [x] 3.4 Write failing unit tests for unique facts and single assessment and child traversal with overlapping and duplicate roots in both orders. Implement one path-keyed map for assessment and child-traversal state and verify the tests pass.

## 4. Acceptance suite

- [x] 4.1 Add the committed fixture `internal/providers/directoryscanner/recordings/.gitkeep`. Verify `git ls-files` lists it.
- [x] 4.2 Add a strict godog suite in `internal/providers/directoryscanner/acceptance_test.go` with a godogext driver. The driver locates the gocus checkout, turns repo-relative paths into absolute ones, registers the scanner, posts roots through `fact.RootDirectorySource`, waits directly for each output's completion boundary using its source constant, and has found, not-found and uniqueness steps.

- [x] 4.3 Write feature files under `internal/providers/directoryscanner/testdata/features/` covering scanning from the repo root, upward ancestor assessment, the scanner's `testdata` and `recordings`, overlapping roots in both orders, and a missing root. Verify with `./dev.sh -c "task test"`.

## 5. Documentation and integration

- [x] 5.1 Update `internal/providers/README.md` to describe `Register`, the root source contract, `FatalError` reporting, assessment and scan boundaries, and exclusions. Verify that it agrees with the `directory-discovery` spec.
- [x] 5.2 Verify `./dev.sh -c "task ci"` passes (format, vet, lint and all tests).
