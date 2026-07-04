package scip_test

import (
	"os"
	"path/filepath"
	"testing"

	scippb "github.com/scip-code/scip/bindings/go/scip"
	"github.com/jordih/domino/internal/graph"
	"github.com/jordih/domino/internal/scip"
	"google.golang.org/protobuf/proto"
)

func TestLoadMinimalIndex(t *testing.T) {
	symA := "scip-go gomod github.com/test  util/"
	symB := "scip-go gomod github.com/test  helper/"
	idx := &scippb.Index{
		Metadata: &scippb.Metadata{Version: 1},
		Documents: []*scippb.Document{
			{
				RelativePath: "pkg/a/a.go",
				Occurrences: []*scippb.Occurrence{
					{Symbol: symA, SymbolRoles: int32(scippb.SymbolRole_Definition)},
					{Symbol: symB, SymbolRoles: int32(scippb.SymbolRole_ReadAccess)},
				},
			},
			{
				RelativePath: "pkg/b/b.go",
				Occurrences: []*scippb.Occurrence{
					{Symbol: symB, SymbolRoles: int32(scippb.SymbolRole_Definition)},
				},
			},
		},
	}
	data, err := proto.Marshal(idx)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "index.scip")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	parsed, err := scip.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Edges) == 0 {
		t.Fatal("expected scip edges")
	}
	g := graph.New()
	added := scip.ApplyToGraph(g, parsed, func(string) bool { return false })
	if added == 0 {
		t.Fatal("expected graph edges from scip")
	}
}
