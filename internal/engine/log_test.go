package engine

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/camalot/xget/internal/options"
)

func TestRunWritesMessagesToLog(t *testing.T) {
	source := filepath.Join(t.TempDir(), "tool")
	if err := os.WriteFile(source, []byte("binary"), 0o600); err != nil {
		t.Fatal(err)
	}
	log := &bytes.Buffer{}
	opts := options.Flags{Output: filepath.Join(t.TempDir(), "installed"), Untracked: true, Hash: true, Log: log}
	if err := Run(source, opts); err != nil {
		t.Fatal(err)
	}
	// The source path, the show_hash digest, and the extraction notice.
	for _, want := range []string{source, "9a3a45d01531a20e89ac6ae10b0b0beb0492acd7216a368aa062d1a5fecaf9cd", "Extracted `"} {
		if !strings.Contains(log.String(), want) {
			t.Fatalf("log missing %q:\n%s", want, log)
		}
	}
}
