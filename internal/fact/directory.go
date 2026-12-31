// Package fact defines the values exchanged by gocus providers.
package fact

// RootDirectory identifies a scan's starting folder by absolute path.
type RootDirectory struct{ Path string }

// GitDirectory identifies a repository's top folder by cleaned absolute path.
type GitDirectory struct{ Path string }

// ModuleDirectory identifies a Go module folder by cleaned absolute path.
type ModuleDirectory struct{ Path string }

// PackageDirectory identifies a Go package folder by cleaned absolute path.
type PackageDirectory struct{ Path string }

const (
	// RootDirectorySource names the scanner's input. Callers register the
	// scanner before opening this source and close it after posting all roots.
	RootDirectorySource = "root"

	// GitDirectorySource names the scanner's GitDirectory output.
	GitDirectorySource = "directoryscanner"
	// ModuleDirectorySource names the scanner's ModuleDirectory output.
	ModuleDirectorySource = "directoryscanner"
	// PackageDirectorySource names the scanner's PackageDirectory output.
	PackageDirectorySource = "directoryscanner"
	// TestdataDirectorySource names the scanner's TestdataDirectory output.
	TestdataDirectorySource = "directoryscanner"
	// RecordingDirectorySource names the scanner's RecordingDirectory output.
	RecordingDirectorySource = "directoryscanner"
)
