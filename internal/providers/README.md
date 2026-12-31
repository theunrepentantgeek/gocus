# Providers

Providers consume immutable facts from a shared blackboard and publish new
facts through their own named sources.

## Directory scanner

`directoryscanner.Register(board)` registers a scanner on a board it does not
own. Register it before opening `fact.RootDirectorySource`, then post absolute
`fact.RootDirectory` paths and close that source. After processing every root,
the scanner closes each output source, including `fact.FatalErrorSource`.
Consumers can wait on the source constants in `internal/fact`.

For each root, the scanner assesses every directory from the root up to and
including the closest Git directory (identified by a `.git` file or directory),
then recursively assesses the root and its descendants. Every assessment
reports all applicable facts: Git directories, module directories containing
`go.mod`, package directories containing `.go` files, and a package's direct
`testdata` and `recordings` children. A directory can be both a module and a
package. The upward scan does not assess directories above the Git directory.
Across overlapping roots, each directory is assessed at most once and its
children are scanned at most once. Published paths are cleaned and absolute,
and each directory fact is published at most once.

Within a package, direct children named `testdata` and `recordings` are
published as their respective directory facts and are not traversed. Outside
packages they are ordinary directories. The recursive scan skips hidden and
underscore-prefixed directories, `vendor`, nested Git repositories, and
directory symlinks. These exclusions apply to children, not the root itself.

Invalid roots, missing Git or module directories, and unreadable folders produce
`fact.FatalError` facts naming the affected path. A failure stops that root's
scan but does not stop other roots. Previously published facts remain available;
the error indicates the result is incomplete.
