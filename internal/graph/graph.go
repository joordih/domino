package graph

import (
	"sort"
	"strings"
)

type NodeType int

const (
	NodeFile NodeType = iota
	NodeTest
	NodeSymbol
	NodeExternal
)

type Node struct {
	ID   string
	Type NodeType
	Path string
	Name string
}

type Edge struct {
	From       string
	To         string
	Confidence float64
	Symbols    []string
	Evidence   []string
}

type Graph struct {
	Nodes map[string]Node
	Edges []Edge
	Out   map[string][]Edge
	In    map[string][]Edge
}

func New() *Graph {
	return &Graph{
		Nodes: make(map[string]Node),
		Out:   make(map[string][]Edge),
		In:    make(map[string][]Edge),
	}
}

func FileID(path string) string {
	return "file:" + normalizePath(path)
}

func TestID(path string) string {
	return "test:" + normalizePath(path)
}

func SymbolID(path, name string) string {
	return "symbol:" + normalizePath(path) + "#" + name
}

func ExternalID(spec string) string {
	return "external:" + spec
}

func normalizePath(p string) string {
	return strings.ReplaceAll(strings.TrimPrefix(p, "./"), "\\", "/")
}

func (g *Graph) AddNode(n Node) {
	g.Nodes[n.ID] = n
}

func (g *Graph) UpsertEdge(from, to string, confidence float64, symbols []string, evidence ...string) {
	for i, e := range g.Out[from] {
		if e.To == to {
			if confidence > g.Out[from][i].Confidence {
				g.Out[from][i].Confidence = confidence
			}
			if len(symbols) > 0 {
				g.Out[from][i].Symbols = symbols
			}
			g.Out[from][i].Evidence = mergeEvidence(g.Out[from][i].Evidence, evidence)
			for j, in := range g.In[to] {
				if in.From == from {
					g.In[to][j].Confidence = g.Out[from][i].Confidence
					g.In[to][j].Symbols = g.Out[from][i].Symbols
					g.In[to][j].Evidence = g.Out[from][i].Evidence
					break
				}
			}
			for j, edge := range g.Edges {
				if edge.From == from && edge.To == to {
					g.Edges[j].Confidence = g.Out[from][i].Confidence
					g.Edges[j].Symbols = g.Out[from][i].Symbols
					g.Edges[j].Evidence = g.Out[from][i].Evidence
					break
				}
			}
			return
		}
	}
	g.AddEdge(from, to, confidence, symbols, evidence...)
}

func mergeEvidence(existing, extra []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, e := range existing {
		if !seen[e] {
			seen[e] = true
			out = append(out, e)
		}
	}
	for _, e := range extra {
		if !seen[e] {
			seen[e] = true
			out = append(out, e)
		}
	}
	return out
}

func (g *Graph) FindEdge(from, to string) (float64, []string, bool) {
	for _, e := range g.Out[from] {
		if e.To == to {
			return e.Confidence, e.Evidence, true
		}
	}
	return 0, nil, false
}

func (g *Graph) AddEdge(from, to string, confidence float64, symbols []string, evidence ...string) {
	e := Edge{From: from, To: to, Confidence: confidence, Symbols: symbols, Evidence: evidence}
	g.Edges = append(g.Edges, e)
	g.Out[from] = append(g.Out[from], e)
	g.In[to] = append(g.In[to], Edge{From: from, To: to, Confidence: confidence, Symbols: symbols, Evidence: evidence})
}

func (g *Graph) EnsureFile(path string, isTest bool) string {
	id := FileID(path)
	if isTest {
		id = TestID(path)
	}
	if _, ok := g.Nodes[id]; !ok {
		nt := NodeFile
		if isTest {
			nt = NodeTest
		}
		g.AddNode(Node{ID: id, Type: nt, Path: normalizePath(path)})
	}
	return id
}

func (g *Graph) EnsureExternal(spec string) string {
	id := ExternalID(spec)
	if _, ok := g.Nodes[id]; !ok {
		g.AddNode(Node{ID: id, Type: NodeExternal, Name: spec})
	}
	return id
}

func (g *Graph) EnsureSymbol(path, name string) string {
	id := SymbolID(path, name)
	if _, ok := g.Nodes[id]; !ok {
		g.AddNode(Node{ID: id, Type: NodeSymbol, Path: normalizePath(path), Name: name})
	}
	return id
}

type Cycle struct {
	Nodes []string
}

func (g *Graph) DetectCycles() []Cycle {
	visited := make(map[string]bool)
	stack := make(map[string]bool)
	path := make([]string, 0)
	var cycles []Cycle
	seen := make(map[string]bool)

	var dfs func(string)
	dfs = func(node string) {
		visited[node] = true
		stack[node] = true
		path = append(path, node)
		for _, e := range g.Out[node] {
			if !strings.HasPrefix(e.To, "file:") {
				continue
			}
			if stack[e.To] {
				start := -1
				for i, n := range path {
					if n == e.To {
						start = i
						break
					}
				}
				if start >= 0 {
					cycle := append([]string{}, path[start:]...)
					key := strings.Join(cycle, "->")
					if !seen[key] {
						seen[key] = true
						cycles = append(cycles, Cycle{Nodes: cycle})
					}
				}
				continue
			}
			if !visited[e.To] {
				dfs(e.To)
			}
		}
		path = path[:len(path)-1]
		delete(stack, node)
	}

	for id := range g.Nodes {
		if strings.HasPrefix(id, "file:") && !visited[id] {
			dfs(id)
		}
	}
	sort.Slice(cycles, func(i, j int) bool {
		return strings.Join(cycles[i].Nodes, ",") < strings.Join(cycles[j].Nodes, ",")
	})
	return cycles
}

type Snapshot struct {
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
}

func (g *Graph) Snapshot() Snapshot {
	nodes := make([]Node, 0, len(g.Nodes))
	for _, n := range g.Nodes {
		nodes = append(nodes, n)
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].ID < nodes[j].ID })
	edges := append([]Edge{}, g.Edges...)
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].From != edges[j].From {
			return edges[i].From < edges[j].From
		}
		return edges[i].To < edges[j].To
	})
	return Snapshot{Nodes: nodes, Edges: edges}
}
