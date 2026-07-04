package impact

import (
	"math"
	"sort"
	"strings"

	"github.com/jordih/domino/internal/graph"
)

type Options struct {
	Decay         float64
	MaxDepth      int
	MinScore      float64
	ChangedSymbols map[string][]string
}

type Item struct {
	Path   string   `json:"path"`
	Depth  int      `json:"depth"`
	Score  float64  `json:"score"`
	Symbols []string `json:"symbols,omitempty"`
}

type Result struct {
	Items   []Item `json:"items"`
	Origins []string `json:"origins"`
}

func Compute(g *graph.Graph, origins []string, opts Options) Result {
	if opts.Decay <= 0 {
		opts.Decay = 0.7
	}
	if opts.MaxDepth <= 0 {
		opts.MaxDepth = 100
	}
	type state struct {
		depth int
		score float64
	}
	best := make(map[string]state)
	queue := make([]struct {
		id    string
		depth int
		score float64
	}, 0)

	normalizeOrigins := make([]string, 0, len(origins))
	for _, o := range origins {
		id := graph.FileID(o)
		normalizeOrigins = append(normalizeOrigins, o)
		best[id] = state{depth: 0, score: 1.0}
		queue = append(queue, struct {
			id    string
			depth int
			score float64
		}{id: id, depth: 0, score: 1.0})
	}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur.depth >= opts.MaxDepth {
			continue
		}
		for _, e := range g.In[cur.id] {
			if !strings.HasPrefix(e.From, "file:") && !strings.HasPrefix(e.From, "test:") {
				continue
			}
			edgeScore := cur.score * opts.Decay * e.Confidence
			if opts.ChangedSymbols != nil {
				edgeScore = applySymbolPenalty(e, opts.ChangedSymbols, edgeScore)
			}
			if edgeScore < opts.MinScore {
				continue
			}
			nextDepth := cur.depth + 1
			prev, ok := best[e.From]
			if ok && prev.score >= edgeScore {
				continue
			}
			best[e.From] = state{depth: nextDepth, score: edgeScore}
			queue = append(queue, struct {
				id    string
				depth int
				score float64
			}{id: e.From, depth: nextDepth, score: edgeScore})
		}
	}

	items := make([]Item, 0)
	for id, st := range best {
		if st.depth == 0 {
			continue
		}
		path := id
		if strings.HasPrefix(id, "file:") {
			path = strings.TrimPrefix(id, "file:")
		} else if strings.HasPrefix(id, "test:") {
			path = strings.TrimPrefix(id, "test:")
		}
		items = append(items, Item{Path: path, Depth: st.depth, Score: round(st.score, 4)})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Score != items[j].Score {
			return items[i].Score > items[j].Score
		}
		return items[i].Path < items[j].Path
	})
	return Result{Items: items, Origins: normalizeOrigins}
}

func applySymbolPenalty(e graph.Edge, changed map[string][]string, score float64) float64 {
	toPath := strings.TrimPrefix(e.To, "file:")
	changedSyms, ok := changed[toPath]
	if !ok || len(changedSyms) == 0 {
		return score
	}
	if len(e.Symbols) == 0 {
		return score * 0.5
	}
	for _, s := range e.Symbols {
		for _, c := range changedSyms {
			if s == c {
				return score
			}
		}
	}
	return score * 0.1
}

func round(v float64, places int) float64 {
	p := math.Pow(10, float64(places))
	return math.Round(v* p) / p
}

func FanInRisk(g *graph.Graph) map[string]float64 {
	counts := make(map[string]int)
	for _, e := range g.Edges {
		if strings.HasPrefix(e.To, "file:") {
			to := strings.TrimPrefix(e.To, "file:")
			counts[to]++
		}
	}
	if len(counts) == 0 {
		return map[string]float64{}
	}
	vals := make([]int, 0, len(counts))
	for _, c := range counts {
		vals = append(vals, c)
	}
	sort.Ints(vals)
	threshold := vals[int(float64(len(vals)-1)*0.95)]
	risk := make(map[string]float64)
	for path, c := range counts {
		if c >= threshold && threshold > 0 {
			risk[path] = float64(c) / float64(vals[len(vals)-1])
		}
	}
	return risk
}
