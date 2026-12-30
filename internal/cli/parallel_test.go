package cli

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/camalot/xget/internal/engine"
	"github.com/camalot/xget/internal/installed"
	"github.com/camalot/xget/internal/options"
)

// concurrencyProbe records the peak number of overlapping calls. Each call
// waits for want callers to be in flight, so a run that is able to overlap
// them does so deterministically.
type concurrencyProbe struct {
	mu           sync.Mutex
	active, peak int
	want         int
	reached      chan struct{}
}

func newConcurrencyProbe(want int) *concurrencyProbe {
	return &concurrencyProbe{want: want, reached: make(chan struct{})}
}

func (p *concurrencyProbe) enter() func() {
	p.mu.Lock()
	p.active++
	p.peak = max(p.peak, p.active)
	if p.active == p.want {
		select {
		case <-p.reached:
		default:
			close(p.reached)
		}
	}
	p.mu.Unlock()
	if p.want > 1 {
		select {
		case <-p.reached:
		case <-time.After(2 * time.Second):
		}
	}
	return func() {
		p.mu.Lock()
		p.active--
		p.mu.Unlock()
	}
}

func parallelPackages() []installed.Package {
	return []installed.Package{
		samplePackageAt("owner/one", "v1.0.0", "/bin/one"),
		samplePackageAt("owner/three", "v1.0.0", "/bin/three"),
		samplePackageAt("owner/two", "v1.0.0", "/bin/two"),
	}
}

func probeRefresh(t *testing.T, probe *concurrencyProbe) {
	t.Helper()
	original := refreshPackage
	t.Cleanup(func() { refreshPackage = original })
	refreshPackage = func(pkg installed.Package, _ options.Flags) (installed.Package, error) {
		defer probe.enter()()
		pkg.CurrentTag = "v2.0.0"
		pkg.RefreshedAt = time.Now().UTC()
		return pkg, nil
	}
}

func TestParallelFlagAndConfig(t *testing.T) {
	cases := []struct {
		name   string
		config string
		args   []string
		want   int
	}{
		{name: "default is sequential", want: 1},
		{name: "config", config: "global:\n  parallel: 3\n", want: 3},
		{name: "flag", args: []string{"--parallel=3"}, want: 3},
		{name: "alias", args: []string{"--batch=2"}, want: 2},
		{name: "flag overrides config", config: "global:\n  parallel: 3\n", args: []string{"--parallel=2"}, want: 2},
		{name: "zero flag", config: "global:\n  parallel: 3\n", args: []string{"--parallel=0"}, want: 1},
		{name: "negative flag", args: []string{"--batch=-4"}, want: 1},
		{name: "negative config", config: "global:\n  parallel: -2\n", want: 1},
	}
	commands := [][]string{{"list", "--installed", "--check"}, {"upgrade"}, {"update"}}
	for _, command := range commands {
		for _, tc := range cases {
			t.Run(command[0]+"/"+tc.name, func(t *testing.T) {
				useTempInstalledStore(t, parallelPackages()...)
				if tc.config != "" {
					t.Setenv("XGET_CONFIG", writeUpgradeConfig(t, tc.config))
				}
				probe := newConcurrencyProbe(tc.want)
				probeRefresh(t, probe)
				args := append(append([]string{}, command...), tc.args...)
				if out, err := runCLI(t, args...); err != nil {
					t.Fatalf("%v: %v\n%s", args, err, out)
				}
				if probe.peak != tc.want {
					t.Fatalf("peak concurrency = %d, want %d", probe.peak, tc.want)
				}
			})
		}
	}
}

func TestParallelCheckPersistsEveryPackage(t *testing.T) {
	storePath := useTempInstalledStore(t, parallelPackages()...)
	probeRefresh(t, newConcurrencyProbe(3))
	if out, err := runCLI(t, "list", "--installed", "--check", "--parallel=3"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, name := range []string{"one", "two", "three"} {
		if got := storedPackage(t, storePath, "github:owner/"+name).CurrentTag; got != "v2.0.0" {
			t.Fatalf("%s current tag = %q", name, got)
		}
	}
}

func TestForEachLimitStopsAfterFailureAndReturnsIt(t *testing.T) {
	want := errors.New("boom")
	var calls atomic.Int32
	err := forEachLimit(5, 1, func(index int) error {
		calls.Add(1)
		if index == 1 {
			return want
		}
		return nil
	})
	if !errors.Is(err, want) || calls.Load() != 2 {
		t.Fatalf("err=%v calls=%d", err, calls.Load())
	}
}

// stubParallelEngine installs like the engine does: through installed.Update.
func stubParallelEngine(t *testing.T, storePath string, run func(target string, opts options.Flags) error) {
	t.Helper()
	original := runEngine
	t.Cleanup(func() { runEngine = original })
	runEngine = func(target string, opts options.Flags) error {
		if err := run(target, opts); err != nil {
			return err
		}
		return installed.Update(storePath, func(store *installed.Store) bool {
			for _, pkg := range installed.SortedPackages(store) {
				if pkg.Name == target {
					pkg.InstalledTag = opts.Tag
					store.Set(pkg)
				}
			}
			return true
		})
	}
}

func TestParallelUpgradeAll(t *testing.T) {
	storePath := useTempInstalledStore(t, parallelPackages()...)
	probeRefresh(t, newConcurrencyProbe(1))
	probe := newConcurrencyProbe(3)
	stubParallelEngine(t, storePath, func(target string, opts options.Flags) error {
		defer probe.enter()()
		_, _ = fmt.Fprintf(opts.Log, "log from %s\n", target)
		if target == "owner/two" {
			return errors.New("download failed")
		}
		return nil
	})

	out, err := runCLI(t, "upgrade", "--all", "--parallel=3")
	if err == nil || err.Error() != "failed to upgrade: owner/two" {
		t.Fatalf("err = %v\n%s", err, out)
	}
	if probe.peak != 3 {
		t.Fatalf("peak concurrency = %d, want 3", probe.peak)
	}
	for _, want := range []string{"log from owner/one", "Upgraded owner/three to v2.0.0", "failed to upgrade owner/two: download failed"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}
	for name, want := range map[string]string{"one": "v2.0.0", "three": "v2.0.0", "two": "v1.0.0"} {
		if got := storedPackage(t, storePath, "github:owner/"+name).InstalledTag; got != want {
			t.Fatalf("%s installed tag = %q, want %q", name, got, want)
		}
	}
}

func TestParallelUpgradeRetriesPromptingPackageAlone(t *testing.T) {
	storePath := useTempInstalledStore(t, parallelPackages()...)
	probeRefresh(t, newConcurrencyProbe(1))
	var mu sync.Mutex
	var order []string
	var retryPrompted bool
	stubParallelEngine(t, storePath, func(target string, opts options.Flags) error {
		mu.Lock()
		defer mu.Unlock()
		order = append(order, target)
		if target == "owner/one" {
			if engine.NonInteractive() {
				return engine.ErrNonInteractive
			}
			retryPrompted = opts.Log == nil
		}
		return nil
	})

	out, err := runCLI(t, "upgrade", "--all", "--parallel=3")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if len(order) != 4 || order[3] != "owner/one" || !retryPrompted {
		t.Fatalf("order=%v retryPrompted=%v\n%s", order, retryPrompted, out)
	}
}

func TestParallelUpgradeDoesNotRetryWhenNonInteractive(t *testing.T) {
	storePath := useTempInstalledStore(t, parallelPackages()...)
	probeRefresh(t, newConcurrencyProbe(1))
	var calls atomic.Int32
	stubParallelEngine(t, storePath, func(string, options.Flags) error {
		calls.Add(1)
		return engine.ErrNonInteractive
	})

	out, err := runCLI(t, "upgrade", "--all", "--parallel=3", "--non-interactive")
	if err == nil || calls.Load() != 3 {
		t.Fatalf("err=%v calls=%d\n%s", err, calls.Load(), out)
	}
}

func TestParallelUpgradeRunsDisableSSLAndSelfAlone(t *testing.T) {
	packages := append(parallelPackages(), samplePackageAt(xgetRepo, "v1.0.0", "/bin/xget"))
	storePath := useTempInstalledStore(t, packages...)
	t.Setenv("XGET_CONFIG", writeUpgradeConfig(t, "owner/one:\n  disable_ssl: true\n"))
	probeRefresh(t, newConcurrencyProbe(1))
	var active atomic.Int32
	var overlapped atomic.Bool
	stubParallelEngine(t, storePath, func(target string, _ options.Flags) error {
		running := active.Add(1)
		defer active.Add(-1)
		if (target == "owner/one" || target == xgetRepo) && running != 1 {
			overlapped.Store(true)
		}
		time.Sleep(20 * time.Millisecond)
		return nil
	})

	if out, err := runCLI(t, "upgrade", "--all", "--parallel=4"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if overlapped.Load() {
		t.Fatal("an exclusive upgrade overlapped another")
	}
}
