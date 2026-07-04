package engine_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/jordih/domino/internal/engine"
	"github.com/jordih/domino/internal/index"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func TestExtractLoginImports(t *testing.T) {
	root := filepath.Join(repoRoot(t), "testdata", "ts-small")
	eng, err := engine.New(root)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "src", "auth", "login.ts"))
	if err != nil {
		t.Fatal(err)
	}
	result := eng.Extract("src/auth/login.ts", data)
	if len(result.Dependencies) < 2 {
		t.Fatalf("expected 2 deps, got %d: %+v", len(result.Dependencies), result.Dependencies)
	}
}

func TestIndexGraphEdges(t *testing.T) {
	root := filepath.Join(repoRoot(t), "testdata", "ts-small")
	idx, err := index.New(index.Options{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()
	g, err := idx.IndexFull()
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Edges) < 10 {
		t.Fatalf("expected >=10 edges, got %d", len(g.Edges))
	}
}
