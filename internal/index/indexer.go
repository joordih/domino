package index

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jordih/domino/internal/engine"
	"github.com/jordih/domino/internal/graph"
	"github.com/jordih/domino/internal/packs"
	"github.com/jordih/domino/internal/scip"
	_ "modernc.org/sqlite"
)

type Indexer struct {
	root         string
	engine       *engine.Engine
	db           *sql.DB
	testPatterns []string
	scipPath     string
}

type Options struct {
	Root         string
	CachePath    string
	TestPatterns []string
	SCIPPath     string
}

func New(opts Options) (*Indexer, error) {
	if opts.Root == "" {
		opts.Root = "."
	}
	cachePath := opts.CachePath
	if cachePath == "" {
		cachePath = filepath.Join(opts.Root, ".domino", "cache.db")
	}
	if err := os.MkdirAll(filepath.Dir(cachePath), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", cachePath)
	if err != nil {
		return nil, err
	}
	if err := initDB(db); err != nil {
		return nil, err
	}
	eng, err := engine.New(opts.Root)
	if err != nil {
		return nil, err
	}
	patterns := opts.TestPatterns
	if len(patterns) == 0 {
		patterns = collectTestPatterns(eng.Loader())
	}
	return &Indexer{
		root:         opts.Root,
		engine:       eng,
		db:           db,
		testPatterns: patterns,
		scipPath:     opts.SCIPPath,
	}, nil
}

func collectTestPatterns(loader *packs.Loader) []string {
	var patterns []string
	for _, p := range loader.All() {
		patterns = append(patterns, p.Tests.Patterns...)
	}
	if len(patterns) == 0 {
		return graph.DefaultTestPatterns
	}
	return patterns
}

func initDB(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS file_hashes (
  path TEXT PRIMARY KEY,
  hash TEXT NOT NULL,
  mtime INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS file_deps (
  path TEXT NOT NULL,
  target TEXT NOT NULL,
  confidence REAL NOT NULL,
  symbols TEXT NOT NULL DEFAULT ''
);
`)
	return err
}

func (idx *Indexer) Close() error {
	if idx.db != nil {
		return idx.db.Close()
	}
	return nil
}

func (idx *Indexer) Engine() *engine.Engine {
	return idx.engine
}

func hashContent(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:8])
}

func (idx *Indexer) IndexFull() (*graph.Graph, error) {
	g := graph.New()
	err := idx.walk(g, false)
	if err != nil {
		return nil, err
	}
	if err := idx.mergeSCIP(g); err != nil {
		return nil, err
	}
	return g, nil
}

func (idx *Indexer) IndexIncremental() (*graph.Graph, time.Duration, error) {
	start := time.Now()
	g := graph.New()
	err := idx.walk(g, true)
	if err != nil {
		return nil, 0, err
	}
	if err := idx.mergeSCIP(g); err != nil {
		return nil, 0, err
	}
	return g, time.Since(start), nil
}

func (idx *Indexer) walk(g *graph.Graph, trackChanges bool) error {
	return filepath.WalkDir(idx.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name == "node_modules" || name == ".git" || name == ".domino" || name == ".epicenter" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(idx.root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		force := false
		if trackChanges {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			h := hashContent(data)
			var stored string
			_ = idx.db.QueryRow(`SELECT hash FROM file_hashes WHERE path = ?`, rel).Scan(&stored)
			force = stored != h
		}
		return idx.indexFile(g, rel, path, force)
	})
}

func (idx *Indexer) mergeSCIP(g *graph.Graph) error {
	if idx.scipPath == "" {
		return nil
	}
	path := idx.scipPath
	if !filepath.IsAbs(path) {
		path = filepath.Join(idx.root, path)
	}
	si, err := scip.Load(path)
	if err != nil {
		return err
	}
	isTest := func(p string) bool { return graph.IsTestFile(p, idx.testPatterns) }
	scip.ApplyToGraph(g, si, isTest)
	return nil
}

func (idx *Indexer) indexFile(g *graph.Graph, rel, abs string, updateCache bool) error {
	ext := filepath.Ext(rel)
	if ext == "" {
		return nil
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return err
	}
	isTest := graph.IsTestFile(rel, idx.testPatterns)
	fromID := g.EnsureFile(rel, isTest)
	result := idx.engine.Extract(rel, data)
	for _, exp := range result.Exports {
		symID := g.EnsureSymbol(rel, exp.Name)
		g.AddEdge(fromID, symID, 1.0, nil, exp.Evidence...)
	}
	for _, dep := range result.Dependencies {
		if dep.External {
			toID := g.EnsureExternal(dep.Target)
			g.AddEdge(fromID, toID, dep.Confidence, dep.Symbols, dep.Evidence...)
			continue
		}
		if dep.Unresolved || dep.Target == "" {
			continue
		}
		targetRel := filepath.ToSlash(dep.Target)
		toTest := graph.IsTestFile(targetRel, idx.testPatterns)
		toID := g.EnsureFile(targetRel, toTest)
		g.AddEdge(fromID, toID, dep.Confidence, dep.Symbols, dep.Evidence...)
	}
	if updateCache {
		h := hashContent(data)
		info, _ := os.Stat(abs)
		var mtime int64
		if info != nil {
			mtime = info.ModTime().Unix()
		}
		_, _ = idx.db.Exec(`INSERT OR REPLACE INTO file_hashes(path, hash, mtime) VALUES (?, ?, ?)`, rel, h, mtime)
	}
	return nil
}

func (idx *Indexer) BuildFromRoot(root string) (*graph.Graph, error) {
	sub, err := New(Options{Root: root, TestPatterns: idx.testPatterns, SCIPPath: idx.scipPath})
	if err != nil {
		return nil, err
	}
	defer sub.Close()
	return sub.IndexFull()
}

func FormatGraph(g *graph.Graph) string {
	snap := g.Snapshot()
	var b strings.Builder
	for _, n := range snap.Nodes {
		fmt.Fprintf(&b, "N %s %d %s\n", n.ID, n.Type, n.Path)
	}
	for _, e := range snap.Edges {
		fmt.Fprintf(&b, "E %s -> %s %.2f\n", e.From, e.To, e.Confidence)
	}
	return b.String()
}
