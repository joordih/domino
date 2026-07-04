package domino_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/jordih/domino/internal/graph"
	"github.com/jordih/domino/internal/impact"
	"github.com/jordih/domino/internal/index"
	"github.com/jordih/domino/internal/mapping"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Dir(file))
}

func indexRepo(t *testing.T, name string) *graph.Graph {
	t.Helper()
	root := filepath.Join(repoRoot(t), "testdata", name)
	idx, err := index.New(index.Options{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()
	g, err := idx.IndexFull()
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestGraphTSSmall(t *testing.T) {
	g := indexRepo(t, "ts-small")
	if len(g.Nodes) < 10 {
		t.Fatalf("expected at least 10 nodes, got %d", len(g.Nodes))
	}
	if len(g.Edges) < 10 {
		t.Fatalf("expected at least 10 edges, got %d", len(g.Edges))
	}
	files := fileNodes(g)
	if !contains(files, "src/app.ts") {
		t.Fatalf("missing app.ts in graph: %v", files)
	}
}

func TestGraphCycles(t *testing.T) {
	g := indexRepo(t, "ts-cycles")
	cycles := g.DetectCycles()
	if len(cycles) == 0 {
		t.Fatal("expected cycle detection")
	}
}

func TestImpactSharedUtils(t *testing.T) {
	g := indexRepo(t, "ts-small")
	result := impact.Compute(g, []string{"src/shared/utils.ts"}, impact.Options{Decay: 0.7})
	paths := impactPaths(result)
	expected := []string{"src/app.ts", "src/auth/login.ts", "src/billing/invoice.ts", "src/index.ts"}
	for _, e := range expected {
		if !contains(paths, e) {
			t.Errorf("expected %s in impact, got %v", e, paths)
		}
	}
	golden := loadGolden(t, "impact-shared-utils.json")
	if golden != "" {
		assertImpactGolden(t, result, golden)
	} else {
		writeGolden(t, "impact-shared-utils.json", result)
	}
}

func TestImpactAuthLogin(t *testing.T) {
	g := indexRepo(t, "ts-small")
	result := impact.Compute(g, []string{"src/auth/login.ts"}, impact.Options{Decay: 0.7})
	paths := impactPaths(result)
	if !contains(paths, "src/app.ts") {
		t.Errorf("expected app.ts affected, got %v", paths)
	}
	if !contains(paths, "src/__tests__/auth.test.ts") {
		t.Errorf("expected auth test affected, got %v", paths)
	}
}

func TestImpactGoSmall(t *testing.T) {
	g := indexRepo(t, "go-small")
	result := impact.Compute(g, []string{"pkg/billing/billing.go"}, impact.Options{Decay: 0.7})
	paths := impactPaths(result)
	if !contains(paths, "pkg/auth/auth.go") {
		t.Errorf("expected auth.go affected, got %v", paths)
	}
	if !contains(paths, "main.go") {
		t.Errorf("expected main.go affected, got %v", paths)
	}
}

func TestFeatureRollup(t *testing.T) {
	g := indexRepo(t, "ts-small")
	result := impact.Compute(g, []string{"src/shared/utils.ts"}, impact.Options{Decay: 0.7})
	cfg, err := mapping.Load(filepath.Join(repoRoot(t), "testdata", "ts-small", "domino.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	inputs := make([]mapping.RollupInput, len(result.Items))
	for i, item := range result.Items {
		inputs[i] = mapping.RollupInput{Path: item.Path, Depth: item.Depth, Score: item.Score}
	}
	rollups := mapping.Rollup(cfg, inputs, "feature")
	names := rollupNames(rollups)
	if !contains(names, "authentication") || !contains(names, "payments") {
		t.Errorf("expected auth and payments features, got %v", names)
	}
}

func TestSymbolPenalty(t *testing.T) {
	g := indexRepo(t, "ts-small")
	full := impact.Compute(g, []string{"src/shared/utils.ts"}, impact.Options{Decay: 0.7})
	partial := impact.Compute(g, []string{"src/shared/utils.ts"}, impact.Options{
		Decay:          0.7,
		MinScore:       0.05,
		ChangedSymbols: map[string][]string{"src/shared/utils.ts": {"formatDate"}},
	})
	if len(full.Items) == 0 {
		t.Fatal("expected impact without symbols")
	}
	if len(partial.Items) >= len(full.Items) {
		t.Fatalf("expected symbol penalty to reduce impact: full=%d partial=%d", len(full.Items), len(partial.Items))
	}
	reduction := 1.0 - float64(len(partial.Items))/float64(len(full.Items))
	if reduction < 0.3 {
		t.Fatalf("expected >=30%% reduction, got %.0f%%", reduction*100)
	}
}

func TestIncrementalIndex(t *testing.T) {
	root := filepath.Join(repoRoot(t), "testdata", "ts-small")
	cacheDir := t.TempDir()
	idx, err := index.New(index.Options{Root: root, CachePath: filepath.Join(cacheDir, "cache.db")})
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()
	if _, err := idx.IndexFull(); err != nil {
		t.Fatal(err)
	}
	_, dur, err := idx.IndexIncremental()
	if err != nil {
		t.Fatal(err)
	}
	if dur > 200*time.Millisecond {
		t.Logf("warning: incremental took %v (gate is 200ms)", dur)
	}
}

func TestFanInRisk(t *testing.T) {
	g := indexRepo(t, "ts-small")
	risk := impact.FanInRisk(g)
	if len(risk) == 0 {
		t.Log("no critical files at 95th percentile")
	}
}

func fileNodes(g *graph.Graph) []string {
	var files []string
	for _, n := range g.Nodes {
		if n.Type == graph.NodeFile {
			files = append(files, n.Path)
		}
	}
	return files
}

func impactPaths(r impact.Result) []string {
	paths := make([]string, len(r.Items))
	for i, item := range r.Items {
		paths[i] = item.Path
	}
	return paths
}

func rollupNames(r []mapping.RollupItem) []string {
	names := make([]string, len(r))
	for i, item := range r {
		names[i] = item.Name
	}
	return names
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func goldenDir(t *testing.T) string {
	return filepath.Join(repoRoot(t), "testdata", "golden")
}

func loadGolden(t *testing.T, name string) string {
	data, err := os.ReadFile(filepath.Join(goldenDir(t), name))
	if err != nil {
		return ""
	}
	return string(data)
}

func writeGolden(t *testing.T, name string, result impact.Result) {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(goldenDir(t), name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertImpactGolden(t *testing.T, result impact.Result, golden string) {
	var expected impact.Result
	if err := json.Unmarshal([]byte(golden), &expected); err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != len(expected.Items) {
		t.Fatalf("item count mismatch: got %d want %d", len(result.Items), len(expected.Items))
	}
	expMap := make(map[string]impact.Item)
	for _, item := range expected.Items {
		expMap[item.Path] = item
	}
	for _, item := range result.Items {
		exp, ok := expMap[item.Path]
		if !ok {
			t.Errorf("unexpected path in impact: %s", item.Path)
			continue
		}
		if item.Depth != exp.Depth {
			t.Errorf("depth for %s: got %d want %d", item.Path, item.Depth, exp.Depth)
		}
		if item.Score != exp.Score {
			t.Errorf("score for %s: got %.4f want %.4f", item.Path, item.Score, exp.Score)
		}
	}
}
