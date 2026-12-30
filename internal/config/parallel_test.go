package config

import (
	"path/filepath"
	"testing"
)

func TestParallelDefaultsToOne(t *testing.T) {
	if got := Default().Global.Parallel; got != 1 {
		t.Fatalf("Default() parallel = %d, want 1", got)
	}
}

func TestSetParallel(t *testing.T) {
	for _, name := range []string{".xget.toml", ".xget.yml"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), name)
			doc, err := LoadDocument(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := doc.Set(GlobalSection, "parallel", "many"); err == nil {
				t.Fatal("Set accepted a non-integer")
			}
			if err := doc.Set(GlobalSection, "parallel", "3"); err != nil {
				t.Fatal(err)
			}
			if err := doc.Save(); err != nil {
				t.Fatal(err)
			}
			cfg, err := Load(path)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Global.Parallel != 3 {
				t.Fatalf("parallel = %d, want 3", cfg.Global.Parallel)
			}
		})
	}
}
