package manifest_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/jordih/domino/internal/manifest"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func TestTSConfigAliases(t *testing.T) {
	root := filepath.Join(repoRoot(t), "testdata", "ts-small")
	refs := []manifest.ManifestRef{{
		File:    "tsconfig.json",
		Parser:  "json",
		Extract: map[string]string{"aliases": "compilerOptions.paths", "roots": "compilerOptions.baseUrl"},
	}}
	store := manifest.Load(root, refs)
	manifest.ExtractTSConfig(store, root)
	base, paths := manifest.TSPaths(store)
	if len(paths) == 0 {
		t.Fatalf("no paths, store=%v", store)
	}
	if paths["@shared"] == "" {
		t.Fatalf("missing @shared alias, paths=%v base=%s", paths, base)
	}
}
