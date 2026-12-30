// Package options defines the resolved install options.
package options

import (
	"io"

	"github.com/camalot/xget/internal/config"
)

// Flags holds the resolved options for a single install run.
type Flags struct {
	Tag        string
	Prerelease bool
	Source     bool
	Output     string
	// Binary renames a single extracted file, keeping its extension.
	Binary       string
	System       string
	ExtractFile  string
	All          bool
	Quiet        bool
	DLOnly       bool
	UpgradeOnly  bool
	Asset        []string
	Ignore       []string
	Hash         bool
	Verify       string
	Remove       bool
	DisableSSL   bool
	SourceType   string
	SourceConfig config.Source
	// Untracked skips recording this run in the installed package store.
	Untracked bool
	// Log, when set, receives the run's messages in place of the terminal and
	// disables the download progress bar, so parallel runs don't interleave.
	Log io.Writer
}
