package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/camalot/xget/internal/config"
	"github.com/camalot/xget/internal/engine"
	"github.com/camalot/xget/internal/installed"
	"github.com/spf13/cobra"
)

func printInstalledPackages(cmd *cobra.Command, packages []installed.Package) {
	printInstalledPackagesWithColor(cmd, packages, false)
}

func TestPrintInstalledPackagesUsesTableFormat(t *testing.T) {
	cmd := &cobra.Command{}
	buf := &bytes.Buffer{}
	cmd.SetOut(buf)

	printInstalledPackages(cmd, []installed.Package{
		{
			Name:            "nektos/act",
			InstallLocation: "~/.local/bin",
			InstalledAt:     time.Date(2026, 9, 1, 17, 10, 28, 0, time.UTC),
			RefreshedAt:     time.Date(2026, 9, 1, 17, 10, 28, 0, time.UTC),
			InstalledTag:    "v0.2.89",
			CurrentTag:      "v0.2.89",
			Source:          "GitHub",
		},
	})

	got := buf.String()
	if !strings.Contains(got, "PACKAGE") || !strings.Contains(got, "TAG/VERSION") || !strings.Contains(got, "LATEST") || !strings.Contains(got, "LOCATION") || !strings.Contains(got, "INSTALLED/UPDATED") {
		t.Fatalf("expected table header, got:\n%s", got)
	}
	if !strings.Contains(got, "github:nektos/act") || !strings.Contains(got, "v0.2.89") || !strings.Contains(got, "~/.local/bin") || !strings.Contains(got, "2026-09-01") {
		t.Fatalf("expected installed package row, got:\n%s", got)
	}
	if strings.Contains(got, "Installed at:") || strings.Contains(got, "Download URL:") {
		t.Fatalf("expected summary table, got detail output:\n%s", got)
	}
}

func TestListTargetPrintsReleaseSummariesAndPassesPrereleaseFlag(t *testing.T) {
	original := listReleases
	t.Cleanup(func() { listReleases = original })
	includePrereleases := false
	listReleases = func(target string, include bool, _ config.Source) ([]engine.Release, error) {
		if target != "eza-community/eza" {
			t.Errorf("target = %q", target)
		}
		includePrereleases = include
		return []engine.Release{{Name: "eza v0.23.5", Tag: "v0.23.5", PublishedAt: time.Date(2026, 9, 4, 0, 0, 0, 0, time.UTC)}}, nil
	}

	out, err := runCLI(t, "list", "eza-community/eza", "--pre-release")
	if err != nil {
		t.Fatal(err)
	}
	if !includePrereleases {
		t.Fatal("expected --pre-release to be passed to release lookup")
	}
	if !strings.Contains(collapseSpaces(out), "NAME TAG DATE") || !strings.Contains(collapseSpaces(out), "eza v0.23.5 v0.23.5 2026-09-04") {
		t.Fatalf("expected release table, got:\n%s", out)
	}
}

func TestPrintInstalledPackagesAlignsHeaderWithRows(t *testing.T) {
	cmd := &cobra.Command{}
	buf := &bytes.Buffer{}
	cmd.SetOut(buf)

	printInstalledPackages(cmd, []installed.Package{
		{Name: "bschaatsbergen/cidr", InstalledTag: "v2.3.0", CurrentTag: "v2.3.0", Source: "GitHub", InstallLocation: "/bin"},
		{Name: "a/b", InstalledTag: "v1.0.0", CurrentTag: "v1.1.0", Source: "GitHub", InstallLocation: "/bin"},
	})

	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) != 4 {
		t.Fatalf("expected header, separator, and 2 rows, got:\n%s", buf.String())
	}
	header, separator := lines[0], lines[1]
	if len(separator) != len(header) {
		t.Fatalf("separator width %d != header width %d:\n%s", len(separator), len(header), buf.String())
	}
	if strings.Trim(separator, "-") != "" {
		t.Fatalf("separator = %q", separator)
	}
	// Every row must start its version column at the header's column offset.
	column := strings.Index(header, "TAG/VERSION")
	for _, line := range lines[2:] {
		if !strings.HasPrefix(line[column:], "v") {
			t.Fatalf("column misaligned in %q (expected a version at offset %d)\n%s", line, column, buf.String())
		}
	}
}

func TestInstalledLocationUsesDirectoryForLegacyFileRecord(t *testing.T) {
	pkg := installed.Package{
		InstallLocation: filepath.Join("home", "user", ".local", "bin", "eza.exe"),
		ExtractedFiles:  []string{filepath.Join("home", "user", ".local", "bin", "eza.exe")},
	}
	if got, want := installedLocation(pkg), filepath.Join("home", "user", ".local", "bin"); got != want {
		t.Fatalf("installedLocation() = %q, want %q", got, want)
	}
}

func TestListInstalledCheckRefreshesAndPersistsLatestTag(t *testing.T) {
	storePath := useTempInstalledStore(t, samplePackage("bschaatsbergen/cidr", "v2.2.0"))
	stubRefresh(t, map[string]string{"bschaatsbergen/cidr": "v2.3.0"})

	out, err := runCLI(t, "list", "--installed", "--check")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(collapseSpaces(out), "github:bschaatsbergen/cidr v2.2.0 v2.3.0") {
		t.Fatalf("expected refreshed latest tag in output:\n%s", out)
	}

	if got := storedPackage(t, storePath, "github:bschaatsbergen/cidr").CurrentTag; got != "v2.3.0" {
		t.Fatalf("current_tag = %q, want v2.3.0", got)
	}
}

func TestListInstalledWithoutCheckDoesNotRefreshAndPrintsHint(t *testing.T) {
	storePath := useTempInstalledStore(t, samplePackage("bschaatsbergen/cidr", "v2.2.0"))
	seen := stubRefresh(t, map[string]string{"bschaatsbergen/cidr": "v2.3.0"})

	cmd := newRootCommand()
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	cmd.SetArgs([]string{"list", "--installed"})
	err := cmd.Execute()
	if err != nil {
		t.Fatal(err)
	}
	if len(*seen) != 0 {
		t.Fatalf("refresh called %d times, want 0", len(*seen))
	}
	if !strings.Contains(collapseSpaces(stdout.String()), "github:bschaatsbergen/cidr v2.2.0 v2.2.0") {
		t.Fatalf("expected stored package metadata in stdout:\n%s", stdout.String())
	}
	if strings.Contains(stdout.String(), "xget list --installed --check") {
		t.Fatalf("unexpected update-check hint in stdout:\n%s", stdout.String())
	}
	if !strings.Contains(stderr.String(), "xget list --installed --check") || !strings.Contains(stderr.String(), "xget update") {
		t.Fatalf("expected update-check hint in stderr:\n%s", stderr.String())
	}
	if got := storedPackage(t, storePath, "github:bschaatsbergen/cidr").CurrentTag; got != "v2.2.0" {
		t.Fatalf("current_tag = %q, want v2.2.0", got)
	}
}

func TestListInstalledShowsEveryInstallLocation(t *testing.T) {
	useTempInstalledStore(t,
		samplePackageAt("jgm/pandoc", "3.11", "/mnt/test/bin"),
		samplePackageAt("jgm/pandoc", "3.11", "/opt/local/bin"),
	)
	stubRefresh(t, map[string]string{"jgm/pandoc": "3.11"})

	out, err := runCLI(t, "list", "--installed")
	if err != nil {
		t.Fatal(err)
	}
	collapsed := collapseSpaces(out)
	if !strings.Contains(collapsed, "github:jgm/pandoc 3.11 3.11 /mnt/test/bin") ||
		!strings.Contains(collapsed, "github:jgm/pandoc 3.11 3.11 /opt/local/bin") {
		t.Fatalf("expected one row per location:\n%s", out)
	}
}

func TestListInstalledTargetShowsEveryInstallLocation(t *testing.T) {
	useTempInstalledStore(t,
		samplePackageAt("jgm/pandoc", "3.11", "/mnt/test/bin"),
		samplePackageAt("jgm/pandoc", "3.11", "/opt/local/bin"),
		samplePackage("a/one", "v1.0.0"),
	)
	stubRefresh(t, nil)

	out, err := runCLI(t, "list", "jgm/pandoc", "--installed")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(out, "github:jgm/pandoc") != 2 {
		t.Fatalf("expected both locations:\n%s", out)
	}
	if strings.Contains(out, "a/one") {
		t.Fatalf("unrelated package listed:\n%s", out)
	}
}

func TestListInstalledColorsAvailableUpgradeUnlessNoColor(t *testing.T) {
	useTempInstalledStore(t, samplePackage("a/one", "v1.0.0"))
	stubRefresh(t, map[string]string{"a/one": "v1.1.0"})

	colored, err := runCLI(t, "list", "--installed", "--check")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(colored, "\x1b[33mgithub:a/one") {
		t.Fatalf("expected yellow installed row, got:\n%s", colored)
	}

	plain, err := runCLI(t, "list", "--installed", "--no-color")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(plain, "\x1b[") {
		t.Fatalf("expected no ANSI color codes, got:\n%s", plain)
	}
}

func runListConfigured(t *testing.T, cfg *config.Config) string {
	t.Helper()
	cmd := &cobra.Command{}
	buf := &bytes.Buffer{}
	cmd.SetOut(buf)
	if err := listConfigured(cmd, cfg); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestListConfiguredWithoutConfigFilePointsAtInstalled(t *testing.T) {
	got := runListConfigured(t, config.Default())
	if !strings.Contains(got, "no config file found") {
		t.Fatalf("expected missing-config message, got %q", got)
	}
	if !strings.Contains(got, "xget list --installed") {
		t.Fatalf("expected a pointer to --installed, got %q", got)
	}
}

func TestListConfiguredWithEmptyConfigFileNamesThePath(t *testing.T) {
	cfg := config.Default()
	cfg.Path = "/home/user/.config/xget/.xget.yml"

	got := runListConfigured(t, cfg)
	if !strings.Contains(got, cfg.Path) {
		t.Fatalf("expected the config path in the message, got %q", got)
	}
	if !strings.Contains(got, "xget list --installed") {
		t.Fatalf("expected a pointer to --installed, got %q", got)
	}
}

func TestListConfiguredPrintsSortedRepositories(t *testing.T) {
	cfg := config.Default()
	cfg.Path = "/tmp/.xget.yml"
	cfg.Repositories["zyedidia/micro"] = config.Repository{Name: "zyedidia/micro"}
	cfg.Repositories["a/b"] = config.Repository{Name: "a/b"}

	got := runListConfigured(t, cfg)
	if got != "a/b\nzyedidia/micro\n" {
		t.Fatalf("output = %q", got)
	}
}

func TestListTargetUsesProviderShorthandAndFlag(t *testing.T) {
	original := listReleases
	t.Cleanup(func() { listReleases = original })
	var gotRepo string
	var gotSource config.Source
	listReleases = func(target string, _ bool, source config.Source) ([]engine.Release, error) {
		gotRepo, gotSource = target, source
		return nil, nil
	}
	path := filepath.Join(t.TempDir(), ".xget.yml")
	if _, err := runSources(t, "", "add", "--config", path, "--name", "bit13", "--type", "gitea", "--host", "git.bit13.com"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XGET_CONFIG", path)
	for _, args := range [][]string{{"list", "bit13:camalot/workflow-test"}, {"list", "camalot/workflow-test", "--provider", "bit13"}} {
		gotRepo, gotSource = "", config.Source{}
		if _, err := runCLI(t, args...); err != nil {
			t.Fatal(err)
		}
		if gotRepo != "camalot/workflow-test" || gotSource.Type != "gitea" || gotSource.APIURL != "https://git.bit13.com/api/v1" {
			t.Fatalf("%v: repo = %q source = %#v", args, gotRepo, gotSource)
		}
	}
}
