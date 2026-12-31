package directoryscanner_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/onsi/gomega"
	"github.com/rotisserie/eris"
	"github.com/theunrepentantgeek/blackboard"

	"github.com/theunrepentantgeek/gocus/internal/fact"
	"github.com/theunrepentantgeek/gocus/internal/providers/directoryscanner"
)

func TestOutputCompletion(t *testing.T) {
	t.Parallel()

	for _, withRoot := range []bool{false, true} {
		name := "no roots"
		if withRoot {
			name = "with roots"
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := gomega.NewWithT(t)
			board := blackboard.NewBlackBoard()
			g.Expect(directoryscanner.Register(board)).To(gomega.Succeed())
			completions, cancel := watchOutputs(board)
			t.Cleanup(cancel)

			roots, err := board.Open[fact.RootDirectory](fact.RootDirectorySource)
			g.Expect(err).NotTo(gomega.HaveOccurred())

			defer roots.Close()

			if withRoot {
				root := makeTree(t, ".git/", "go.mod")
				g.Expect(roots.Post(fact.RootDirectory{Path: root})).To(gomega.Succeed())
			}

			for _, output := range completions {
				g.Expect(output.done).NotTo(gomega.BeClosed(), output.name)
			}

			roots.Close()
			g.Expect(waitForOutputs(t.Context(), completions)).To(gomega.Succeed())
		})
	}
}

func TestRegistrationFailureClosesOpenedSources(t *testing.T) {
	t.Parallel()

	g := gomega.NewWithT(t)
	board := blackboard.NewBlackBoard()
	fatal, err := board.Open[fact.FatalError](fact.FatalErrorSource)
	g.Expect(err).NotTo(gomega.HaveOccurred())

	defer fatal.Close()

	outputs, cancel := watchOutputs(board)
	defer cancel()

	g.Expect(directoryscanner.Register(board)).NotTo(gomega.Succeed())
	g.Expect(waitForOutputs(t.Context(), outputs[:5])).To(gomega.Succeed())
}

func TestUpwardDiscovery(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		entries []string
		root    string
	}{
		{name: "repository root", entries: []string{".git/", "go.mod"}},
		{name: "below repository", entries: []string{".git/", "go.mod", "a/b/"}, root: "a/b"},
		{name: "git marker file", entries: []string{".git", "go.mod", "a/"}, root: "a"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			g := gomega.NewWithT(t)
			tree := makeTree(t, tt.entries...)
			root := filepath.Join(tree, tt.root)
			board := scanRoots(t, root)
			gits := board.Query[fact.GitDirectory](func(fact.GitDirectory) bool { return true })
			modules := board.Query[fact.ModuleDirectory](func(fact.ModuleDirectory) bool { return true })

			errors := board.Query[fact.FatalError](func(fact.FatalError) bool { return true })
			g.Expect(errors).To(gomega.BeEmpty())
			g.Expect(gits).To(gomega.ConsistOf(fact.GitDirectory{Path: tree}))

			g.Expect(modules).To(gomega.ConsistOf(fact.ModuleDirectory{Path: tree}))
		})
	}
}

func TestUpwardDiscoveryFailures(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		entries     []string
		root        string
		fatalGitDir string
	}{
		{
			name: "module above git ignored", entries: []string{"go.mod", "repo/.git/", "repo/a/"},
			root: "repo/a", fatalGitDir: "repo",
		},
		{name: "no module", entries: []string{".git/", "a/"}, root: "a", fatalGitDir: "."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			g := gomega.NewWithT(t)
			tree := makeTree(t, tt.entries...)
			root := filepath.Join(tree, tt.root)
			board := scanRoots(t, root)
			gits := board.Query[fact.GitDirectory](func(fact.GitDirectory) bool { return true })
			modules := board.Query[fact.ModuleDirectory](func(fact.ModuleDirectory) bool { return true })
			errors := board.Query[fact.FatalError](func(fact.FatalError) bool { return true })
			g.Expect(errors).To(gomega.HaveLen(1))
			g.Expect(errors[0].Provider).To(gomega.Equal("directoryscanner"))
			g.Expect(errors[0].Message).To(gomega.ContainSubstring(root))

			g.Expect(errors[0].Message).To(gomega.ContainSubstring(filepath.Join(tree, tt.fatalGitDir)))
			g.Expect(gits).To(gomega.ConsistOf(fact.GitDirectory{Path: filepath.Join(tree, tt.fatalGitDir)}))
			g.Expect(modules).To(gomega.BeEmpty())
		})
	}
}

func TestUpwardDiscoveryWithoutGit(t *testing.T) {
	t.Parallel()

	g := gomega.NewWithT(t)
	tree := makeTree(t, "go.mod", "a/")
	root := filepath.Join(tree, "a")
	board := scanRoots(t, root)
	errors := board.Query[fact.FatalError](func(fact.FatalError) bool { return true })
	modules := board.Query[fact.ModuleDirectory](func(fact.ModuleDirectory) bool { return true })

	g.Expect(errors).To(gomega.HaveLen(1))
	g.Expect(errors[0].Provider).To(gomega.Equal("directoryscanner"))
	g.Expect(errors[0].Message).To(gomega.ContainSubstring(root))
	g.Expect(modules).To(gomega.ContainElement(fact.ModuleDirectory{Path: tree}))
}

func TestUpwardAssessmentPublishesAllApplicableFacts(t *testing.T) {
	t.Parallel()

	g := gomega.NewWithT(t)
	root := makeTree(t, ".git/", "go.mod", "root.go", "testdata/", "recordings/",
		"nested/go.mod", "nested/nested.go", "nested/pkg/pkg.go")
	board := scanRoots(t, filepath.Join(root, "nested/pkg"))
	g.Expect(board.Query[fact.GitDirectory](func(fact.GitDirectory) bool { return true })).To(gomega.ConsistOf(
		fact.GitDirectory{Path: root}))
	g.Expect(board.Query[fact.ModuleDirectory](func(fact.ModuleDirectory) bool { return true })).To(gomega.ConsistOf(
		fact.ModuleDirectory{Path: root}, fact.ModuleDirectory{Path: filepath.Join(root, "nested")}))
	g.Expect(board.Query[fact.PackageDirectory](func(fact.PackageDirectory) bool { return true })).To(gomega.ConsistOf(
		fact.PackageDirectory{Path: root}, fact.PackageDirectory{Path: filepath.Join(root, "nested")},
		fact.PackageDirectory{Path: filepath.Join(root, "nested/pkg")}))
	g.Expect(board.Query[fact.TestdataDirectory](func(fact.TestdataDirectory) bool { return true })).
		To(gomega.ConsistOf(
			fact.TestdataDirectory{Path: filepath.Join(root, "testdata")}))
	g.Expect(board.Query[fact.RecordingDirectory](func(fact.RecordingDirectory) bool { return true })).
		To(gomega.ConsistOf(
			fact.RecordingDirectory{Path: filepath.Join(root, "recordings")}))
}

func TestInvalidRootsDoNotStopOtherRoots(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		path func(string) string
	}{
		{name: "relative", path: func(string) string { return "relative/path" }},
		{name: "missing", path: func(root string) string { return filepath.Join(root, "missing") }},
		{name: "file", path: func(root string) string { return filepath.Join(root, "go.mod") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			g := gomega.NewWithT(t)
			root := makeTree(t, ".git/", "go.mod")
			invalid := tt.path(root)
			board := scanRoots(t, invalid, root)
			errors := board.Query[fact.FatalError](func(fact.FatalError) bool { return true })
			g.Expect(errors).To(gomega.HaveLen(1))
			g.Expect(errors[0].Provider).To(gomega.Equal("directoryscanner"))
			g.Expect(errors[0].Message).To(gomega.ContainSubstring(invalid))
			g.Expect(board.Query[fact.GitDirectory](func(fact.GitDirectory) bool { return true })).
				To(gomega.ConsistOf(fact.GitDirectory{Path: root}))
		})
	}
}

func TestDownwardDiscovery(t *testing.T) {
	t.Parallel()

	g := gomega.NewWithT(t)
	root := makeTree(t, ".git/", "go.mod", "root.go",
		"empty/nested/pkg.go", "nestedmod/go.mod", "nestedmod/pkg.go",
		"testdata/hidden.go", "recordings/hidden.go",
		"empty/testdata/ordinary.go", "empty/recordings/ordinary.go")
	board := scanRoots(t, root)
	g.Expect(board.Query[fact.FatalError](func(fact.FatalError) bool { return true })).To(gomega.BeEmpty())
	g.Expect(board.Query[fact.ModuleDirectory](func(fact.ModuleDirectory) bool { return true })).To(gomega.ConsistOf(
		fact.ModuleDirectory{Path: root}, fact.ModuleDirectory{Path: filepath.Join(root, "nestedmod")}))
	g.Expect(board.Query[fact.PackageDirectory](func(fact.PackageDirectory) bool { return true })).To(gomega.ConsistOf(
		fact.PackageDirectory{Path: root},
		fact.PackageDirectory{Path: filepath.Join(root, "nestedmod")},
		fact.PackageDirectory{Path: filepath.Join(root, "empty/nested")},
		fact.PackageDirectory{Path: filepath.Join(root, "empty/testdata")},
		fact.PackageDirectory{Path: filepath.Join(root, "empty/recordings")}))
	g.Expect(board.Query[fact.TestdataDirectory](func(fact.TestdataDirectory) bool { return true })).
		To(gomega.ConsistOf(
			fact.TestdataDirectory{Path: filepath.Join(root, "testdata")}))
	g.Expect(board.Query[fact.RecordingDirectory](func(fact.RecordingDirectory) bool { return true })).
		To(gomega.ConsistOf(
			fact.RecordingDirectory{Path: filepath.Join(root, "recordings")}))
}

func TestExcludedDirectories(t *testing.T) {
	t.Parallel()

	g := gomega.NewWithT(t)
	root := makeTree(t, ".git/secret.go", "go.mod", "ok/ok.go",
		".hidden/hidden.go", "_scratch/scratch.go", "vendor/lib/lib.go",
		"nested-dir/.git/", "nested-dir/hidden.go",
		"nested-file/.git", "nested-file/hidden.go")
	outside := makeTree(t, "linked.go")
	g.Expect(os.Symlink(outside, filepath.Join(root, "link"))).To(gomega.Succeed())
	board := scanRoots(t, root)
	g.Expect(board.Query[fact.FatalError](func(fact.FatalError) bool { return true })).To(gomega.BeEmpty())
	g.Expect(board.Query[fact.PackageDirectory](func(fact.PackageDirectory) bool { return true })).To(gomega.ConsistOf(
		fact.PackageDirectory{Path: filepath.Join(root, "ok")}))
}

func TestUnreadableFolderAbortsOnlyItsRoot(t *testing.T) {
	t.Parallel()

	if os.Geteuid() == 0 {
		t.Skip("root can read directories without permissions")
	}

	g := gomega.NewWithT(t)
	root := makeTree(t, ".git/", "go.mod", "a-unreadable/", "z-after/pkg.go")
	other := makeTree(t, ".git/", "go.mod", "pkg/ok.go")
	unreadable := filepath.Join(root, "a-unreadable")
	g.Expect(os.Chmod(unreadable, 0)).To(gomega.Succeed())
	t.Cleanup(func() { _ = os.Chmod(unreadable, 0o755) })
	board := scanRoots(t, root, other)
	errors := board.Query[fact.FatalError](func(fact.FatalError) bool { return true })
	g.Expect(errors).To(gomega.HaveLen(1))
	g.Expect(errors[0].Message).To(gomega.ContainSubstring(unreadable))
	g.Expect(board.Query[fact.PackageDirectory](func(fact.PackageDirectory) bool { return true })).To(gomega.ConsistOf(
		fact.PackageDirectory{Path: filepath.Join(other, "pkg")}))
}

func TestOverlappingAndDuplicateRootsProduceUniqueFacts(t *testing.T) {
	t.Parallel()

	g := gomega.NewWithT(t)
	root := makeTree(t, ".git/", "go.mod", "pkg/pkg.go", "pkg/testdata/", "pkg/recordings/")
	pkg := filepath.Join(root, "pkg")
	board := scanRoots(t, root, pkg, root)
	g.Expect(board.Query[fact.GitDirectory](func(fact.GitDirectory) bool { return true })).To(gomega.ConsistOf(
		fact.GitDirectory{Path: root}))
	g.Expect(board.Query[fact.ModuleDirectory](func(fact.ModuleDirectory) bool { return true })).To(gomega.ConsistOf(
		fact.ModuleDirectory{Path: root}))
	g.Expect(board.Query[fact.PackageDirectory](func(fact.PackageDirectory) bool { return true })).To(gomega.ConsistOf(
		fact.PackageDirectory{Path: pkg}))
	g.Expect(board.Query[fact.TestdataDirectory](func(fact.TestdataDirectory) bool { return true })).
		To(gomega.ConsistOf(
			fact.TestdataDirectory{Path: filepath.Join(pkg, "testdata")}))
	g.Expect(board.Query[fact.RecordingDirectory](func(fact.RecordingDirectory) bool { return true })).
		To(gomega.ConsistOf(
			fact.RecordingDirectory{Path: filepath.Join(pkg, "recordings")}))
}

func TestDuplicateRootDoesNotRescanDirectory(t *testing.T) {
	t.Parallel()

	g := gomega.NewWithT(t)
	root := makeTree(t, ".git/", "go.mod", "root.go")
	board := blackboard.NewBlackBoard()
	g.Expect(directoryscanner.Register(board)).To(gomega.Succeed())

	outputs, cancel := watchOutputs(board)
	defer cancel()

	discovered := make(chan struct{}, 1)

	sub := board.Subscribe[fact.PackageDirectory](func(pkg fact.PackageDirectory) error {
		if pkg.Path == root {
			select {
			case discovered <- struct{}{}:
			default:
			}
		}

		return nil
	})
	defer sub.Cancel()

	roots, err := board.Open[fact.RootDirectory](fact.RootDirectorySource)
	g.Expect(err).NotTo(gomega.HaveOccurred())

	defer roots.Close()

	g.Expect(roots.Post(fact.RootDirectory{Path: root})).To(gomega.Succeed())

	ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()

	select {
	case <-discovered:
	case <-ctx.Done():
		t.Fatal("timed out waiting for the first scan")
	}

	late := filepath.Join(root, "late")
	g.Expect(os.Mkdir(late, 0o755)).To(gomega.Succeed())
	g.Expect(os.WriteFile(filepath.Join(late, "late.go"), nil, 0o600)).To(gomega.Succeed())
	g.Expect(roots.Post(fact.RootDirectory{Path: root})).To(gomega.Succeed())
	roots.Close()
	g.Expect(waitForOutputs(t.Context(), outputs)).To(gomega.Succeed())
	g.Expect(board.Query[fact.PackageDirectory](func(fact.PackageDirectory) bool { return true })).To(gomega.ConsistOf(
		fact.PackageDirectory{Path: root}))
}

func TestParentRootDoesNotRescanPreviouslyVisitedChild(t *testing.T) {
	t.Parallel()

	g := gomega.NewWithT(t)
	root := makeTree(t, ".git/", "go.mod", "child/child.go")
	child := filepath.Join(root, "child")
	board := blackboard.NewBlackBoard()
	g.Expect(directoryscanner.Register(board)).To(gomega.Succeed())

	outputs, cancel := watchOutputs(board)
	defer cancel()

	discovered := make(chan struct{}, 1)

	sub := board.Subscribe[fact.PackageDirectory](func(pkg fact.PackageDirectory) error {
		if pkg.Path == child {
			select {
			case discovered <- struct{}{}:
			default:
			}
		}

		return nil
	})
	defer sub.Cancel()

	roots, err := board.Open[fact.RootDirectory](fact.RootDirectorySource)
	g.Expect(err).NotTo(gomega.HaveOccurred())

	defer roots.Close()

	g.Expect(roots.Post(fact.RootDirectory{Path: child})).To(gomega.Succeed())

	ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()

	select {
	case <-discovered:
	case <-ctx.Done():
		t.Fatal("timed out waiting for the first scan")
	}

	late := filepath.Join(child, "late")
	g.Expect(os.Mkdir(late, 0o755)).To(gomega.Succeed())
	g.Expect(os.WriteFile(filepath.Join(late, "late.go"), nil, 0o600)).To(gomega.Succeed())
	g.Expect(roots.Post(fact.RootDirectory{Path: root})).To(gomega.Succeed())
	roots.Close()
	g.Expect(waitForOutputs(t.Context(), outputs)).To(gomega.Succeed())
	g.Expect(board.Query[fact.PackageDirectory](func(fact.PackageDirectory) bool { return true })).To(gomega.ConsistOf(
		fact.PackageDirectory{Path: child}))
}

func TestChildRootBeforeParentProducesUniqueFacts(t *testing.T) {
	t.Parallel()

	g := gomega.NewWithT(t)
	root := makeTree(t, ".git/", "go.mod", "nested/go.mod", "nested/pkg/pkg.go")
	board := scanRoots(t, filepath.Join(root, "nested/pkg"), root)
	g.Expect(board.Query[fact.GitDirectory](func(fact.GitDirectory) bool { return true })).To(gomega.ConsistOf(
		fact.GitDirectory{Path: root}))
	g.Expect(board.Query[fact.ModuleDirectory](func(fact.ModuleDirectory) bool { return true })).To(gomega.ConsistOf(
		fact.ModuleDirectory{Path: root}, fact.ModuleDirectory{Path: filepath.Join(root, "nested")}))
	g.Expect(board.Query[fact.PackageDirectory](func(fact.PackageDirectory) bool { return true })).To(gomega.ConsistOf(
		fact.PackageDirectory{Path: filepath.Join(root, "nested/pkg")}))
}

func TestParentRootAfterChildDoesNotRepeatContainingModule(t *testing.T) {
	t.Parallel()

	g := gomega.NewWithT(t)
	root := makeTree(t, ".git/", "go.mod", "child/pkg.go")
	board := scanRoots(t, filepath.Join(root, "child"), root)
	g.Expect(board.Query[fact.ModuleDirectory](func(fact.ModuleDirectory) bool { return true })).To(gomega.ConsistOf(
		fact.ModuleDirectory{Path: root}))
}

func TestUpwardAssessmentDoesNotPreventLaterChildTraversal(t *testing.T) {
	t.Parallel()

	g := gomega.NewWithT(t)
	root := makeTree(t, ".git/", "go.mod", "child/child.go", "sibling/sibling.go")
	board := blackboard.NewBlackBoard()
	g.Expect(directoryscanner.Register(board)).To(gomega.Succeed())

	outputs, cancel := watchOutputs(board)
	defer cancel()

	discovered := make(chan struct{}, 1)

	sub := board.Subscribe[fact.GitDirectory](func(git fact.GitDirectory) error {
		if git.Path == root {
			select {
			case discovered <- struct{}{}:
			default:
			}
		}

		return nil
	})
	defer sub.Cancel()

	roots, err := board.Open[fact.RootDirectory](fact.RootDirectorySource)
	g.Expect(err).NotTo(gomega.HaveOccurred())

	defer roots.Close()

	g.Expect(roots.Post(fact.RootDirectory{Path: filepath.Join(root, "child")})).To(gomega.Succeed())

	ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()

	select {
	case <-discovered:
	case <-ctx.Done():
		t.Fatal("timed out waiting for the ancestor assessment")
	}

	g.Expect(os.WriteFile(filepath.Join(root, "late.go"), nil, 0o600)).To(gomega.Succeed())
	g.Expect(roots.Post(fact.RootDirectory{Path: root})).To(gomega.Succeed())
	roots.Close()
	g.Expect(waitForOutputs(t.Context(), outputs)).To(gomega.Succeed())
	g.Expect(board.Query[fact.PackageDirectory](func(fact.PackageDirectory) bool { return true })).To(gomega.ConsistOf(
		fact.PackageDirectory{Path: filepath.Join(root, "child")},
		fact.PackageDirectory{Path: filepath.Join(root, "sibling")}))
}

func TestPreviouslyPublishedFactsDoNotSuppressScannerFacts(t *testing.T) {
	t.Parallel()

	g := gomega.NewWithT(t)
	root := makeTree(t, ".git/", "go.mod")
	board := blackboard.NewBlackBoard()
	otherGit, err := board.Open[fact.GitDirectory]("other")
	g.Expect(err).NotTo(gomega.HaveOccurred())
	g.Expect(otherGit.Post(fact.GitDirectory{Path: root})).To(gomega.Succeed())
	otherGit.Close()

	otherModule, err := board.Open[fact.ModuleDirectory]("other")
	g.Expect(err).NotTo(gomega.HaveOccurred())
	g.Expect(otherModule.Post(fact.ModuleDirectory{Path: root})).To(gomega.Succeed())
	otherModule.Close()

	g.Expect(directoryscanner.Register(board)).To(gomega.Succeed())

	outputs, cancel := watchOutputs(board)
	defer cancel()

	roots, err := board.Open[fact.RootDirectory](fact.RootDirectorySource)
	g.Expect(err).NotTo(gomega.HaveOccurred())

	defer roots.Close()

	g.Expect(roots.Post(fact.RootDirectory{Path: root})).To(gomega.Succeed())
	roots.Close()
	g.Expect(waitForOutputs(t.Context(), outputs)).To(gomega.Succeed())
	g.Expect(board.Query[fact.GitDirectory](func(fact.GitDirectory) bool { return true })).To(gomega.ConsistOf(
		fact.GitDirectory{Path: root}, fact.GitDirectory{Path: root}))
	g.Expect(board.Query[fact.ModuleDirectory](func(fact.ModuleDirectory) bool { return true })).To(gomega.ConsistOf(
		fact.ModuleDirectory{Path: root}, fact.ModuleDirectory{Path: root}))
}

func scanRoots(t *testing.T, paths ...string) *blackboard.Blackboard {
	t.Helper()
	g := gomega.NewWithT(t)
	board := blackboard.NewBlackBoard()
	g.Expect(directoryscanner.Register(board)).To(gomega.Succeed())

	outputs, cancel := watchOutputs(board)
	defer cancel()

	roots, err := board.Open[fact.RootDirectory](fact.RootDirectorySource)
	g.Expect(err).NotTo(gomega.HaveOccurred())

	defer roots.Close()

	for _, path := range paths {
		g.Expect(roots.Post(fact.RootDirectory{Path: path})).To(gomega.Succeed())
	}

	roots.Close()
	g.Expect(waitForOutputs(t.Context(), outputs)).To(gomega.Succeed())

	return board
}

type outputCompletion struct {
	name   string
	done   <-chan struct{}
	cancel func()
}

func watchOutputs(board *blackboard.Blackboard) ([]outputCompletion, func()) {
	outputs := []outputCompletion{
		watchOutput[fact.GitDirectory](board, fact.GitDirectorySource),
		watchOutput[fact.ModuleDirectory](board, fact.ModuleDirectorySource),
		watchOutput[fact.PackageDirectory](board, fact.PackageDirectorySource),
		watchOutput[fact.TestdataDirectory](board, fact.TestdataDirectorySource),
		watchOutput[fact.RecordingDirectory](board, fact.RecordingDirectorySource),
		watchOutput[fact.FatalError](board, fact.FatalErrorSource),
	}

	return outputs, func() {
		for _, output := range outputs {
			output.cancel()
		}
	}
}

func watchOutput[F any](board *blackboard.Blackboard, source string) outputCompletion {
	done := make(chan struct{})
	sub := board.Subscribe[F](func(F) error { return nil },
		blackboard.WhenAllSourcesComplete(func() { close(done) }, source))

	return outputCompletion{name: fmt.Sprintf("%T", *new(F)), done: done, cancel: sub.Cancel}
}

func waitForOutputs(ctx context.Context, outputs []outputCompletion) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	for _, output := range outputs {
		select {
		case <-output.done:
		case <-ctx.Done():
			return eris.Wrapf(ctx.Err(), "waiting for %s to complete", output.name)
		}
	}

	return nil
}

func makeTree(t *testing.T, entries ...string) string {
	t.Helper()
	g := gomega.NewWithT(t)

	root := t.TempDir()
	for _, entry := range entries {
		path := filepath.Join(root, entry)
		if strings.HasSuffix(entry, "/") {
			g.Expect(os.MkdirAll(path, 0o755)).To(gomega.Succeed())
		} else {
			g.Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(gomega.Succeed())
			g.Expect(os.WriteFile(path, nil, 0o600)).To(gomega.Succeed())
		}
	}

	return root
}
