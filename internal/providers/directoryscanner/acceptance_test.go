package directoryscanner_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cucumber/godog"
	"github.com/rotisserie/eris"
	"github.com/theunrepentantgeek/blackboard"
	"github.com/theunrepentantgeek/godogext"

	"github.com/theunrepentantgeek/gocus/internal/fact"
	"github.com/theunrepentantgeek/gocus/internal/providers/directoryscanner"
)

func TestDirectoryDiscoveryAcceptance(t *testing.T) {
	t.Parallel()

	suite := godog.TestSuite{
		Name: "directory discovery",
		ScenarioInitializer: func(ctx *godog.ScenarioContext) {
			driver := &directoryDriver{ctx: t.Context()}
			ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
				driver.roots = nil
				driver.board = nil

				return ctx, nil
			})

			if err := godogext.Register(ctx, driver); err != nil {
				t.Fatal(err)
			}
		},
		Options: &godog.Options{Format: "progress", Paths: []string{"testdata/features"}, Strict: true, TestingT: t},
	}
	if suite.Run() != 0 {
		t.Fatal("directory discovery acceptance suite failed")
	}
}

type directoryDriver struct {
	ctx   context.Context
	roots []string
	board *blackboard.Blackboard
}

func (d *directoryDriver) GivenARoot(path string) error {
	root, err := checkoutPath(path)
	if err != nil {
		return err
	}

	d.roots = append(d.roots, root)

	return nil
}

func (d *directoryDriver) WhenTheRootsAreScanned() error {
	d.board = blackboard.NewBlackBoard()
	if err := directoryscanner.Register(d.board); err != nil {
		return eris.Wrap(err, "register directory scanner")
	}

	outputs, cancel := watchOutputs(d.board)
	defer cancel()

	roots, err := d.board.Open[fact.RootDirectory](fact.RootDirectorySource)
	if err != nil {
		return eris.Wrap(err, "open root source")
	}
	defer roots.Close()

	for _, root := range d.roots {
		if err := roots.Post(fact.RootDirectory{Path: root}); err != nil {
			return eris.Wrapf(err, "post root %q", root)
		}
	}

	roots.Close()

	return waitForOutputs(d.ctx, outputs)
}

func (d *directoryDriver) ThenAFolderIsReportedAsAKind(path, kind string) error {
	count, err := d.count(path, kind)
	if err != nil {
		return err
	}

	if count == 0 {
		return eris.Errorf("folder %q was not reported as %s", path, kind)
	}

	return nil
}

func (d *directoryDriver) ThenAFolderIsNotReportedAsAKind(path, kind string) error {
	count, err := d.count(path, kind)
	if err != nil {
		return err
	}

	if count != 0 {
		return eris.Errorf("folder %q was unexpectedly reported as %s", path, kind)
	}

	return nil
}

func (d *directoryDriver) ThenAFolderIsReportedOnceAsAKind(path, kind string) error {
	count, err := d.count(path, kind)
	if err != nil {
		return err
	}

	if count != 1 {
		return eris.Errorf("folder %q reported %d times as %s; expected once", path, count, kind)
	}

	return nil
}

func (d *directoryDriver) ThenTheFatalErrorNamesARoot(path string) error {
	root, err := checkoutPath(path)
	if err != nil {
		return err
	}

	errors := d.board.Query[fact.FatalError](func(f fact.FatalError) bool {
		return f.Provider == "directoryscanner" && strings.Contains(f.Message, root)
	})
	if len(errors) == 0 {
		return eris.Errorf("no directoryscanner fatal error names root %q", root)
	}

	return nil
}

func (d *directoryDriver) count(path, kind string) (int, error) {
	absolute, err := checkoutPath(path)
	if err != nil {
		return 0, err
	}

	switch kind {
	case "git":
		return len(d.board.Query[fact.GitDirectory](func(f fact.GitDirectory) bool { return f.Path == absolute })), nil
	case "module":
		matches := d.board.Query[fact.ModuleDirectory](func(f fact.ModuleDirectory) bool { return f.Path == absolute })

		return len(matches), nil
	case "package":
		matches := d.board.Query[fact.PackageDirectory](
			func(f fact.PackageDirectory) bool { return f.Path == absolute })

		return len(matches), nil
	case "testdata":
		matches := d.board.Query[fact.TestdataDirectory](
			func(f fact.TestdataDirectory) bool { return f.Path == absolute })

		return len(matches), nil
	case "recordings":
		matches := d.board.Query[fact.RecordingDirectory](
			func(f fact.RecordingDirectory) bool { return f.Path == absolute })

		return len(matches), nil
	default:
		return 0, eris.Errorf("unknown directory kind %q", kind)
	}
}

func checkoutPath(path string) (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", eris.Wrap(err, "find checkout from working directory")
	}

	for {
		if _, err := os.Lstat(filepath.Join(dir, ".git")); err == nil {
			return filepath.Join(dir, path), nil
		} else if !os.IsNotExist(err) {
			return "", eris.Wrapf(err, "inspect Git marker in %q", dir)
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", eris.New("cannot find gocus checkout")
		}

		dir = parent
	}
}
