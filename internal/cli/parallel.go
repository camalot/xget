package cli

import (
	"sync"
	"sync/atomic"

	"github.com/camalot/xget/internal/config"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const (
	flagParallel = "parallel"
	// flagParallelAlias is an alternative spelling of flagParallel.
	flagParallelAlias = "batch"
)

// addParallelFlag registers --parallel and its --batch alias on cmd.
func addParallelFlag(cmd *cobra.Command, value *int) {
	cmd.Flags().IntVar(value, flagParallel, 1, "number of packages to check or upgrade at once; values below 1 mean 1 (alias: --batch)")
	cmd.Flags().SetNormalizeFunc(func(_ *pflag.FlagSet, name string) pflag.NormalizedName {
		if name == flagParallelAlias {
			name = flagParallel
		}
		return pflag.NormalizedName(name)
	})
}

// parallelism returns how many packages may be processed at once. The flag
// takes precedence over global.parallel, and the result is never below 1.
func parallelism(cmd *cobra.Command, cfg *config.Config, flagValue int) int {
	if cmd.Flags().Changed(flagParallel) {
		return max(1, flagValue)
	}
	return max(1, cfg.Global.Parallel)
}

// forEachLimit calls fn for every index below count, with at most limit calls
// in flight. No new calls start after a failure, and the error returned is the
// one with the lowest index.
func forEachLimit(count, limit int, fn func(index int) error) error {
	errs := make([]error, count)
	var next atomic.Int64
	var failed atomic.Bool
	var wg sync.WaitGroup
	for range min(max(1, limit), count) {
		wg.Go(func() {
			for !failed.Load() {
				index := int(next.Add(1)) - 1
				if index >= count {
					return
				}
				if err := fn(index); err != nil {
					errs[index] = err
					failed.Store(true)
				}
			}
		})
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}
