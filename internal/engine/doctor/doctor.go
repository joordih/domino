package doctor

import (
	"fmt"
	"strings"

	"github.com/jordih/domino/internal/graph"
)

type Issue struct {
	File   string
	Kind   string
	Detail string
	Hint   string
}

func Scan(g *graph.Graph, hints []RuntimeHint) []Issue {
	var issues []Issue
	for _, e := range g.Edges {
		for _, ev := range e.Evidence {
			if ev == "treesitter:import.dynamic.computed" || ev == "resolved:unresolved" {
				fromPath := nodePath(g, e.From)
				issues = append(issues, Issue{
					File:   fromPath,
					Kind:   "dynamic_unresolved",
					Detail: fmt.Sprintf("edge to %s confidence %.2f", trimNode(e.To), e.Confidence),
					Hint:   "add runtime_hint in .epicenter/config.yaml or domino.yaml",
				})
			}
		}
	}
	for _, h := range hints {
		issues = append(issues, Issue{
			File:   h.File,
			Kind:   "runtime_hint",
			Detail: h.Hint,
			Hint:   h.Target,
		})
	}
	return dedupe(issues)
}

func Format(issues []Issue) string {
	if len(issues) == 0 {
		return "No unresolved dynamic imports detected.\n"
	}
	var b strings.Builder
	for _, i := range issues {
		fmt.Fprintf(&b, "%s [%s] %s\n  hint: %s\n", i.File, i.Kind, i.Detail, i.Hint)
	}
	return b.String()
}

func nodePath(g *graph.Graph, id string) string {
	if n, ok := g.Nodes[id]; ok {
		if n.Path != "" {
			return n.Path
		}
		return n.Name
	}
	return trimNode(id)
}

func trimNode(id string) string {
	for _, p := range []string{"file:", "test:", "external:", "symbol:"} {
		if strings.HasPrefix(id, p) {
			return strings.TrimPrefix(id, p)
		}
	}
	return id
}

func dedupe(issues []Issue) []Issue {
	seen := make(map[string]bool)
	var out []Issue
	for _, i := range issues {
		key := i.File + "|" + i.Kind + "|" + i.Detail
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, i)
	}
	return out
}
