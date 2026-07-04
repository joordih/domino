package epicenter_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/jordih/domino/internal/epicenter"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func TestLoadConfig(t *testing.T) {
	root := filepath.Join(repoRoot(t), "testdata", "ts-small")
	cfg, err := epicenter.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Coverage.Mappings) < 2 {
		t.Fatalf("expected coverage mappings, got %d", len(cfg.Coverage.Mappings))
	}
}
