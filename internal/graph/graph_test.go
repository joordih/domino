package graph_test

import (
	"testing"

	"github.com/jordih/domino/internal/graph"
)

func TestIsTestFile(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{"src/foo.test.ts", true},
		{"src/foo.spec.ts", true},
		{"pkg/auth/auth_test.go", true},
		{"src/__tests__/auth.test.ts", true},
		{"src/app.ts", false},
	}
	for _, c := range cases {
		if got := graph.IsTestFile(c.path, nil); got != c.want {
			t.Errorf("IsTestFile(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}

func TestDetectCyclesSimple(t *testing.T) {
	g := graph.New()
	a := g.EnsureFile("a.ts", false)
	b := g.EnsureFile("b.ts", false)
	g.AddEdge(a, b, 1.0, nil)
	g.AddEdge(b, a, 1.0, nil)
	cycles := g.DetectCycles()
	if len(cycles) == 0 {
		t.Fatal("expected cycle")
	}
}
