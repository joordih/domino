package scip

import "github.com/jordih/domino/internal/graph"

func ApplyToGraph(g *graph.Graph, idx *Index, isTest func(string) bool) int {
	if idx == nil {
		return 0
	}
	added := 0
	for _, e := range idx.Edges {
		fromID := g.EnsureFile(e.From, isTest(e.From))
		toID := g.EnsureFile(e.To, isTest(e.To))
		if _, _, ok := g.FindEdge(fromID, toID); ok {
			g.UpsertEdge(fromID, toID, e.Confidence, e.Symbols, append(e.Evidence, "scip:confirmed")...)
			continue
		}
		g.AddEdge(fromID, toID, e.Confidence, e.Symbols, e.Evidence...)
		added++
	}
	return added
}
