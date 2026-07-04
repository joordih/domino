package coverage_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/jordih/domino/internal/coverage"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func TestLoadLCOV(t *testing.T) {
	path := filepath.Join(repoRoot(t), "testdata", "ts-small", "coverage.lcov")
	r, err := coverage.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Edges) == 0 {
		t.Fatal("expected coverage edges")
	}
}

func TestFilterTests(t *testing.T) {
	static := []string{"src/__tests__/auth.test.ts", "src/__tests__/billing.test.ts", "src/__tests__/extra.test.ts"}
	dynamic := []string{"src/__tests__/auth.test.ts"}
	filtered := coverage.FilterTests(static, dynamic)
	if len(filtered) != 1 {
		t.Fatalf("expected 1 dynamic test, got %d", len(filtered))
	}
	if filtered[0] != "src/__tests__/auth.test.ts" {
		t.Fatalf("unexpected test: %s", filtered[0])
	}
	if len(filtered) >= len(static) {
		t.Fatal("dynamic subset should be smaller than static")
	}
}

func TestCoverProfile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cover.out")
	content := "mode: set\npkg/auth/auth.go:10.1,12.2 1\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := coverage.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Edges) == 0 {
		t.Fatal("expected edges from coverprofile")
	}
}
