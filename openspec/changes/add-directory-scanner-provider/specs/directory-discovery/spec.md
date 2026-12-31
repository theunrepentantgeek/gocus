# Spec Delta

## Purpose

Discovers the Git repository, Go modules, packages, and `testdata` and `recordings` folders around and below each gocus scan root, and publishes them as directory facts for later analysis.

## ADDED Requirements

### Requirement: Directory facts identify folders by absolute path

Every directory fact SHALL carry exactly one fully qualified, cleaned folder path and no other data.

#### Scenario: Package fact path is absolute

- **WHEN** a package folder is discovered beneath a root
- **THEN** its package directory fact holds the absolute, cleaned path of that folder

### Requirement: Closest Git directory is discovered

For each root, the scanner SHALL report the closest folder at or above the root that contains a `.git` folder or a `.git` file as a Git directory. It SHALL NOT report Git directories further up.

#### Scenario: Root inside a repository

- **WHEN** the root is a subfolder of a Git repository
- **THEN** the repository's top folder is reported as a Git directory

#### Scenario: Root is the repository top folder

- **WHEN** the root itself contains `.git`
- **THEN** the root is reported as the Git directory

#### Scenario: Git worktree or submodule marker file

- **WHEN** the closest folder with a `.git` entry has `.git` as a file
- **THEN** that folder is reported as the Git directory

### Requirement: Modules on the upward path are discovered

For each root, the scanner SHALL report every folder from the root up to and including the closest Git directory that contains `go.mod` as a module directory. It SHALL NOT assess folders above that Git directory.

#### Scenario: Root inside a nested module

- **WHEN** a root lies inside a module that is nested inside another module in the same repository
- **THEN** both the nested module and its containing module are reported

#### Scenario: go.mod above the Git directory is ignored

- **WHEN** the only `go.mod` above the root is outside the Git directory
- **THEN** that folder is not reported as a module directory
- **AND** a fatal error naming the root is posted

### Requirement: Missing Git or module directory is fatal

When the upward scan from a root finds no Git directory, or no module directory between the root and the Git directory, the scanner SHALL post a fatal error that names the root.

#### Scenario: Root outside any repository

- **WHEN** no folder at or above the root contains `.git`
- **THEN** a fatal error naming the root is posted

#### Scenario: Repository without a module

- **WHEN** no folder from the root up to the Git directory contains `go.mod`
- **THEN** a fatal error naming the root and the Git directory is posted

### Requirement: Contained directories are discovered recursively

The scanner SHALL recursively scan each root and its subfolders. It SHALL report folders containing `go.mod` as module directories and folders containing `*.go` files as package directories. A folder may be both.

#### Scenario: Packages beneath a root

- **WHEN** a subfolder of the root contains `.go` files
- **THEN** it is reported as a package directory

#### Scenario: Module root with Go files

- **WHEN** a folder contains both `go.mod` and `.go` files
- **THEN** it is reported as both a module directory and a package directory

#### Scenario: Folder without Go files

- **WHEN** a folder contains no `.go` files and no `go.mod`
- **THEN** it is not reported, but its subfolders are still scanned

### Requirement: Every assessed directory publishes all applicable facts

The scanner SHALL assess directories both on the upward path and during recursive scanning. For every assessed directory it SHALL publish each applicable Git, module and package directory fact, and applicable direct-child testdata and recording facts.

#### Scenario: Package on the upward path

- **WHEN** a directory above a root and at or below its Git directory contains `.go` files
- **THEN** the directory is reported as a package directory
- **AND** its direct testdata and recordings directories are reported when present

#### Scenario: Git directory is also a module and package

- **WHEN** the Git directory contains both `go.mod` and `.go` files
- **THEN** it is reported as a Git, module and package directory

### Requirement: Testdata and recordings folders are discovered

The scanner SHALL report a folder named `testdata` directly inside a package directory as a testdata directory, and a folder named `recordings` directly inside a package directory as a recording directory. It SHALL NOT scan inside either.

#### Scenario: Testdata inside a package

- **WHEN** a package directory contains a `testdata` folder
- **THEN** that folder is reported as a testdata directory
- **AND** no folders inside it are reported

#### Scenario: Recordings inside a package

- **WHEN** a package directory contains a `recordings` folder
- **THEN** that folder is reported as a recording directory
- **AND** no folders inside it are reported

#### Scenario: Testdata outside a package

- **WHEN** a folder named `testdata` or `recordings` is inside a folder with no `.go` files
- **THEN** it is not reported as a testdata or recording directory
- **AND** it is scanned as an ordinary folder

### Requirement: Excluded folders are not scanned

The recursive scan SHALL NOT enter `.git`, folders whose names start with `.` or `_`, folders named `vendor`, subfolders that are the top of a nested Git repository, or symbolic links to directories.

#### Scenario: Hidden and underscore folders

- **WHEN** a root contains `.github/x.go` and `_scratch/y.go`
- **THEN** neither `.github` nor `_scratch` is reported

#### Scenario: Vendor folder

- **WHEN** a root contains `vendor/example.com/lib/lib.go`
- **THEN** no folder under `vendor` is reported

#### Scenario: Nested repository

- **WHEN** a subfolder of the root contains its own `.git` folder or file
- **THEN** neither that subfolder nor anything beneath it is reported by the recursive scan

#### Scenario: Symlinked directory

- **WHEN** a root contains a symbolic link to a directory holding `.go` files
- **THEN** the link is not followed and nothing is reported through it

### Requirement: Facts are unique

The scanner SHALL post each distinct directory fact at most once, even when roots overlap or the same root is posted more than once.

#### Scenario: Overlapping roots

- **WHEN** both a folder and one of its subfolders are posted as roots
- **THEN** each discovered directory is reported exactly once

### Requirement: Assessment and child traversal are each performed once

For each directory, the scanner SHALL assess its type at most once and scan its children at most once across all roots. An upward assessment SHALL NOT prevent a later root from scanning that directory's children.

#### Scenario: Parent root follows child root

- **WHEN** a child root is followed by its containing directory as another root
- **THEN** the containing directory's other children are scanned
- **AND** previously assessed directories are not assessed again

### Requirement: Invalid roots and unreadable folders are fatal

The scanner SHALL post a fatal error that names the path when a root is not absolute, does not exist, or is not a directory, or when a folder within a root cannot be read. It SHALL stop scanning that root and continue with other roots.

#### Scenario: Missing root

- **WHEN** a root path does not exist
- **THEN** a fatal error naming that path is posted

#### Scenario: Root is a file

- **WHEN** a root path names a regular file
- **THEN** a fatal error naming that path is posted

#### Scenario: Relative root

- **WHEN** a root path is not absolute
- **THEN** a fatal error naming that path is posted

#### Scenario: Unreadable subfolder

- **WHEN** a folder beneath a root cannot be read
- **THEN** a fatal error naming that folder is posted

#### Scenario: Other roots still scanned

- **WHEN** one root fails and another root is valid
- **THEN** directories under the valid root are still reported

### Requirement: Directory discovery signals completion

The `internal/fact` package SHALL define a well-known source-name constant for each directory fact type. The scanner SHALL treat roots posted through the well-known root directory source as its input and publish each directory output through the source named by its corresponding constant. After the root source closes and every root posted through it has been processed, the scanner SHALL close each of its output sources, including the one for fatal errors.

#### Scenario: Consumers observe completion

- **WHEN** the root directory source is closed after roots are posted
- **THEN** consumers of every scanner output fact type, including fatal errors, observe its completion boundary after all of its facts for those roots
