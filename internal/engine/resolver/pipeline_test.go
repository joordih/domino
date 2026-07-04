package resolver_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/jordih/domino/internal/engine/resolver"
	"github.com/jordih/domino/internal/packs"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
}

func TestResolveSharedAlias(t *testing.T) {
	root := filepath.Join(repoRoot(t), "testdata", "ts-small")
	l, err := packs.NewLoader()
	if err != nil {
		t.Fatal(err)
	}
	p, ok := l.Get("typescript")
	if !ok {
		t.Fatal("no ts pack")
	}
	pipe := resolver.NewPipeline(root, p.Resolve)
	res := pipe.Resolve("src/auth/login.ts", "@shared/utils")
	t.Logf("store paths: %v", pipe.Store)
	res2 := pipe.Resolve("src/auth/login.ts", "./session")
	if res2.Path != "src/auth/session.ts" {
		t.Logf("relative: %q", res2.Path)
	}
	if res.Path != "src/shared/utils.ts" {
		t.Fatalf("got path %q external=%v unresolved=%v evidence=%v", res.Path, res.External, res.Unresolved, res.Evidence)
	}
}
