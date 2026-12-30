# Providers

Subpackages contains a distinct fact provider, used to populate the gocus blackboard as gocus runs the analysis.

A provider consumes one or more facts from a common Blackboard, generating one or more result facts.

Facts are immutable by convention - once constructed by one provider, they are never modified.

## DirectoryScanner

`DirectoryScanner` consumes `RootDirectory` facts and scans the directory structure for key directories.

Each `RootDirectory` and its parent directories are scanned to find the closest containing `GitDirectory` and `ModuleDirectory`.

Each `RootDirectory` and it's child subdirectory structure are recursively scanned to find contained folders, generating `ModuleDirectory`, `PackageDirectory`, `TestdataDirectory` and `RecordingDirectory` facts.

| Fact               | Definition                                                                                     |
| ------------------ | ---------------------------------------------------------------------------------------------- |
| RootDirectory      | A single directory specifying the start of a gocus scan                                        |
| GitDirectory       | The root folder of the Git repo, recognized by having either a `.git` folder or a `.git` file. |
| ModuleDirectory    | A folder containing a `go.mod` file.                                                           |
| PackageDirectory   | A folder containing `*.go` files.                                                              |
| TestdataDirectory  | A folder called `testdata` directly within a `PackageDirectory`                                |
| RecordingDirectory | A folder called `recordings` directly within a `PackageDirectory`                              |

Every folder path is fully qualified.

Recursive scanning does not scan within any `TestdataDirectory` or `RecordingDirectory`.

Every fact generated is unique, even if `RootDirectory` facts overlap.
