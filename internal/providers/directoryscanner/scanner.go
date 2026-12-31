// Package directoryscanner discovers directory facts from scan roots.
package directoryscanner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/rotisserie/eris"
	"github.com/theunrepentantgeek/blackboard"

	"github.com/theunrepentantgeek/gocus/internal/fact"
)

const (
	testdataDir   = "testdata"
	recordingsDir = "recordings"
)

type scanner struct {
	visited    map[string]*directoryState
	git        blackboard.Source[fact.GitDirectory]
	module     blackboard.Source[fact.ModuleDirectory]
	pkg        blackboard.Source[fact.PackageDirectory]
	testdata   blackboard.Source[fact.TestdataDirectory]
	recordings blackboard.Source[fact.RecordingDirectory]
	fatal      blackboard.Source[fact.FatalError]
}

type directoryState struct {
	childrenScanned bool
	git             bool
	module          bool
	pkg             bool
	entries         []os.DirEntry
}

// Register joins board as a provider. Call it before opening fact.RootDirectorySource.
func Register(board *blackboard.Blackboard) error {
	s := scanner{visited: make(map[string]*directoryState)}

	var err error
	if s.git, err = board.Open[fact.GitDirectory](fact.GitDirectorySource); err != nil {
		return eris.Wrap(err, "open Git directory source")
	}

	if s.module, err = board.Open[fact.ModuleDirectory](fact.ModuleDirectorySource); err != nil {
		s.git.Close()

		return eris.Wrap(err, "open module directory source")
	}

	if s.pkg, err = board.Open[fact.PackageDirectory](fact.PackageDirectorySource); err != nil {
		s.git.Close()
		s.module.Close()

		return eris.Wrap(err, "open package directory source")
	}

	if s.testdata, err = board.Open[fact.TestdataDirectory](fact.TestdataDirectorySource); err != nil {
		s.git.Close()
		s.module.Close()
		s.pkg.Close()

		return eris.Wrap(err, "open testdata directory source")
	}

	if s.recordings, err = board.Open[fact.RecordingDirectory](fact.RecordingDirectorySource); err != nil {
		s.git.Close()
		s.module.Close()
		s.pkg.Close()
		s.testdata.Close()

		return eris.Wrap(err, "open recording directory source")
	}

	if s.fatal, err = board.Open[fact.FatalError](fact.FatalErrorSource); err != nil {
		s.git.Close()
		s.module.Close()
		s.pkg.Close()
		s.testdata.Close()
		s.recordings.Close()

		return eris.Wrap(err, "open fatal error source")
	}

	registered := make(chan blackboard.Subscription, 1)

	sub := board.Subscribe(s.scan, blackboard.WhenAllSourcesComplete(func() {
		s.git.Close()
		s.module.Close()
		s.pkg.Close()
		s.testdata.Close()
		s.recordings.Close()
		s.fatal.Close()
		(<-registered).Cancel()
	}, fact.RootDirectorySource))
	registered <- sub

	return nil
}

func (s *scanner) scan(root fact.RootDirectory) error {
	if !filepath.IsAbs(root.Path) {
		return s.report("root %q is not an absolute path", root.Path)
	}

	path := filepath.Clean(root.Path)

	info, err := os.Stat(root.Path)
	if err != nil {
		return s.report("cannot inspect root %q: %v", root.Path, err)
	}

	if !info.IsDir() {
		return s.report("root %q is not a directory", root.Path)
	}

	if err := s.scanUp(path, root.Path); err != nil {
		return s.report("%v", err)
	}

	if err := s.walk(path); err != nil {
		return s.report("scan root %q: %v", root.Path, err)
	}

	return nil
}

func (s *scanner) scanUp(path, root string) error {
	hasModule := false
	dir := path

	for {
		state, err := s.assess(dir)
		if err != nil {
			return eris.Wrapf(err, "assess directory for root %q", root)
		}

		hasModule = hasModule || state.module
		if state.git {
			break
		}

		if filepath.Dir(dir) == dir {
			return eris.Errorf("no Git directory for root %q", root)
		}

		dir = filepath.Dir(dir)
	}

	if !hasModule {
		return eris.Errorf("no Go module for root %q within Git directory %q", root, dir)
	}

	return nil
}

func (s *scanner) assess(path string) (*directoryState, error) {
	if state := s.visited[path]; state != nil {
		return state, nil
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, eris.Wrapf(err, "cannot read directory %q", path)
	}

	state := classifyDirectory(entries)

	var testdata, recordings string

	if state.pkg {
		testdata, recordings, err = packageDirectories(path, entries)
		if err != nil {
			return nil, err
		}
	}

	if err := s.publishDirectory(path, state); err != nil {
		return nil, err
	}

	if err := s.publishPackageDirectories(testdata, recordings); err != nil {
		return nil, err
	}

	s.visited[path] = state

	return state, nil
}

func classifyDirectory(entries []os.DirEntry) *directoryState {
	state := &directoryState{entries: entries}
	for _, entry := range entries {
		if entry.Name() == ".git" && (entry.IsDir() || entry.Type().IsRegular()) {
			state.git = true
		}

		if !entry.Type().IsRegular() {
			continue
		}

		state.pkg = state.pkg || strings.HasSuffix(entry.Name(), ".go")
		state.module = state.module || entry.Name() == "go.mod"
	}

	return state
}

func packageDirectories(path string, entries []os.DirEntry) (testdata, recordings string, err error) {
	for _, entry := range entries {
		if !entry.IsDir() || !isPackageDataDir(entry.Name()) {
			continue
		}

		child := filepath.Join(path, entry.Name())

		_, markerErr := os.Lstat(filepath.Join(child, ".git"))
		if markerErr == nil {
			continue
		}

		if !os.IsNotExist(markerErr) {
			return "", "", eris.Wrapf(markerErr, "cannot inspect Git marker in %q", child)
		}

		switch entry.Name() {
		case testdataDir:
			testdata = child
		default:
			recordings = child
		}
	}

	return testdata, recordings, nil
}

func (s *scanner) publishDirectory(path string, state *directoryState) error {
	if state.git {
		if err := s.git.Post(fact.GitDirectory{Path: path}); err != nil {
			return eris.Wrapf(err, "post Git directory %q", path)
		}
	}

	if state.module {
		if err := s.module.Post(fact.ModuleDirectory{Path: path}); err != nil {
			return eris.Wrapf(err, "post module directory %q", path)
		}
	}

	if state.pkg {
		if err := s.pkg.Post(fact.PackageDirectory{Path: path}); err != nil {
			return eris.Wrapf(err, "post package directory %q", path)
		}
	}

	return nil
}

func (s *scanner) publishPackageDirectories(testdata, recordings string) error {
	if testdata != "" {
		if err := s.testdata.Post(fact.TestdataDirectory{Path: testdata}); err != nil {
			return eris.Wrapf(err, "post testdata directory %q", testdata)
		}
	}

	if recordings != "" {
		if err := s.recordings.Post(fact.RecordingDirectory{Path: recordings}); err != nil {
			return eris.Wrapf(err, "post recording directory %q", recordings)
		}
	}

	return nil
}

func (s *scanner) walk(path string) error {
	state, err := s.assess(path)
	if err != nil {
		return err
	}

	if state.childrenScanned {
		return nil
	}

	for _, entry := range state.entries {
		name := entry.Name()
		if excludedChild(entry, state.pkg) {
			continue
		}

		child := filepath.Join(path, name)

		if err := s.walkChild(child); err != nil {
			return err
		}
	}

	state.childrenScanned = true
	state.entries = nil

	return nil
}

func (s *scanner) walkChild(path string) error {
	_, err := os.Lstat(filepath.Join(path, ".git"))
	if err == nil {
		return nil
	}

	if !os.IsNotExist(err) {
		return eris.Wrapf(err, "cannot inspect Git marker in %q", path)
	}

	return s.walk(path)
}

func excludedChild(entry os.DirEntry, isPackage bool) bool {
	name := entry.Name()

	return !entry.IsDir() || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "vendor" ||
		(isPackage && isPackageDataDir(name))
}

func isPackageDataDir(name string) bool {
	return name == testdataDir || name == recordingsDir
}

func (s *scanner) report(format string, args ...any) error {
	fatal := fact.FatalError{Provider: "directoryscanner", Message: fmt.Sprintf(format, args...)}
	if err := s.fatal.Post(fatal); err != nil {
		return eris.Wrap(err, "post fatal error")
	}

	return nil
}
