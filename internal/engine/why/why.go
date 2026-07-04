package why

import (
	"fmt"
	"strings"

	"github.com/jordih/domino/internal/graph"
)

type Path struct {
	Steps []Step
}

type Step struct {
	From       string
	To         string
	Confidence float64
	Evidence   []string
}

func Explain(g *graph.Graph, from, to string) (Path, bool) {
	fromID := graph.FileID(from)
	toID := graph.FileID(to)
	if _, ok := g.Nodes[graph.TestID(from)]; ok {
		fromID = graph.TestID(from)
	}
	if _, ok := g.Nodes[graph.TestID(to)]; ok {
		toID = graph.TestID(to)
	}
	visited := make(map[string]Step)
	queue := []string{fromID}
	visited[fromID] = Step{From: fromID, To: fromID}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur == toID {
			return buildPath(visited, fromID, toID), true
		}
		for _, e := range g.In[cur] {
			if _, ok := visited[e.From]; ok {
				continue
			}
			visited[e.From] = Step{From: cur, To: e.From, Confidence: e.Confidence, Evidence: e.Evidence}
			queue = append(queue, e.From)
		}
	}
	return Path{}, false
}

func buildPath(visited map[string]Step, from, to string) Path {
	var steps []Step
	cur := to
	for cur != from {
		step, ok := visited[cur]
		if !ok {
			break
		}
		steps = append([]Step{step}, steps...)
		cur = step.From
	}
	return Path{Steps: steps}
}

func FormatEvidence(path Path, from, to string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Impact path from %s to %s (%d hops)\n", from, to, len(path.Steps))
	for i, s := range path.Steps {
		fmt.Fprintf(&b, "  %d. %s -> %s  confidence=%.3f\n", i+1, trimID(s.From), trimID(s.To), s.Confidence)
		if len(s.Evidence) > 0 {
			fmt.Fprintf(&b, "     evidence: %s\n", strings.Join(s.Evidence, ", "))
		}
	}
	return b.String()
}

func trimID(id string) string {
	for _, p := range []string{"file:", "test:", "external:", "symbol:"} {
		if strings.HasPrefix(id, p) {
			return strings.TrimPrefix(id, p)
		}
	}
	return id
}
