package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/camalot/xget/internal/config"
	"github.com/camalot/xget/internal/engine"
)

func runSources(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	original := stdinIsTerminal
	defer func() { stdinIsTerminal = original }()
	stdinIsTerminal = func() bool { return true }
	cmd := newRootCommand()
	buf := &bytes.Buffer{}
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetIn(strings.NewReader(stdin))
	cmd.SetArgs(append([]string{"sources"}, args...))
	err := cmd.Execute()
	return buf.String(), err
}

func TestSourcesAddListRemove(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".xget.yml")
	if _, err := runSources(t, "", "add", "--config", path, "--name", "bit13", "--type", "gitea", "--host", "https://git.bit13.com/", "--token", "@~/.config/xget/.bit13"); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadQuiet(path)
	if err != nil {
		t.Fatal(err)
	}
	s := cfg.Sources["bit13"]
	if s.Type != "gitea" || s.Host != "git.bit13.com" || s.APIURL != "https://git.bit13.com/api/v1" || s.Token != "@~/.config/xget/.bit13" {
		t.Fatalf("unexpected source: %#v", s)
	}

	out, err := runSources(t, "", "list", "--config", path)
	if err != nil || !strings.Contains(out, "bit13") || !strings.Contains(out, "file") || !strings.Contains(out, "github") {
		t.Fatalf("list output = %q err = %v", out, err)
	}

	if _, err := runSources(t, "", "add", "--config", path, "--name", "bit13", "--type", "gitea", "--host", "x"); err == nil {
		t.Fatal("expected duplicate error")
	}
	if _, err := runSources(t, "", "update", "--config", path, "bit13", "--host", "git2.bit13.com", "--api-url", "https://git2.bit13.com/api/v1"); err != nil {
		t.Fatal(err)
	}
	if cfg, _ = config.LoadQuiet(path); cfg.Sources["bit13"].Host != "git2.bit13.com" {
		t.Fatalf("update not applied: %#v", cfg.Sources["bit13"])
	}
	if _, err := runSources(t, "", "update", "--config", path, "bit13"); err == nil {
		t.Fatal("expected nothing-to-update error")
	}
	if _, err := runSources(t, "", "remove", "--config", path, "bit13"); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(path); strings.Contains(string(raw), "bit13") { // #nosec G304
		t.Fatalf("source still present: %s", raw)
	}
	if _, err := runSources(t, "", "remove", "--config", path, "bit13"); err == nil {
		t.Fatal("expected missing error")
	}
}

func TestSourcesAddPrompts(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".xget.toml")
	out, err := runSources(t, "bit13\ngitea\ngit.bit13.com\n\n\nBIT13_TOKEN\n", "add", "--config", path)
	if err != nil {
		t.Fatalf("err = %v out = %s", err, out)
	}
	if !strings.Contains(out, "API URL [https://git.bit13.com/api/v1]") {
		t.Fatalf("expected default API URL in prompt, got: %s", out)
	}
	cfg, err := config.LoadQuiet(path)
	s := cfg.Sources["bit13"]
	if err != nil || s.Host != "git.bit13.com" || s.APIURL != "https://git.bit13.com/api/v1" || len(s.TokenEnv) != 1 || s.TokenEnv[0] != "BIT13_TOKEN" {
		t.Fatalf("cfg = %#v err = %v", s, err)
	}
	raw := readFileString(t, path)
	if !strings.Contains(raw, "api_url") {
		t.Fatalf("expected api_url to be written: %s", raw)
	}
}

func TestSourcesAddNonInteractiveRequiresFlags(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".xget.toml")
	original := stdinIsTerminal
	defer func() { stdinIsTerminal = original }()
	stdinIsTerminal = func() bool { return false }
	cmd := newRootCommand()
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"sources", "add", "--config", path, "--name", "x"})
	if err := cmd.Execute(); !errors.Is(err, engine.ErrNonInteractive) {
		t.Fatalf("err = %v", err)
	}
}

func TestSourcesAddRejectsGiteaWithoutHostAndBadType(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".xget.toml")
	if _, err := runSources(t, "", "add", "--config", path, "--name", "x", "--type", "gitea"); err == nil {
		t.Fatal("expected host required error")
	}
	if _, err := runSources(t, "", "add", "--config", path, "--name", "x", "--type", "svn", "--host", "h"); err == nil {
		t.Fatal("expected type error")
	}
}

func TestSourcesValidate(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".xget.toml")
	if _, err := runSources(t, "", "add", "--config", path, "--name", "bit13", "--type", "gitea", "--host", "git.bit13.com"); err != nil {
		t.Fatal(err)
	}
	original := validateSource
	defer func() { validateSource = original }()
	validateSource = func(s config.Source) (string, error) { return "1.22.0", nil }
	out, err := runSources(t, "", "validate", "--config", path)
	if err != nil || !strings.Contains(out, "OK") || !strings.Contains(out, "1.22.0") {
		t.Fatalf("out = %q err = %v", out, err)
	}
	validateSource = func(s config.Source) (string, error) { return "", errors.New("boom") }
	out, err = runSources(t, "", "validate", "--config", path, "bit13")
	if err == nil || !strings.Contains(out, "FAIL") {
		t.Fatalf("out = %q err = %v", out, err)
	}
}
