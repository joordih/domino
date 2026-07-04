package scip

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	scippb "github.com/scip-code/scip/bindings/go/scip"
)

const ConfirmConfidence = 0.98

type Edge struct {
	From       string
	To         string
	Symbols    []string
	Confidence float64
	Evidence   []string
}

type Index struct {
	Edges    []Edge
	Symbols  map[string]string
	Metadata *scippb.Metadata
}

func Load(path string) (*Index, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("scip index not found: %w", err)
	}
	defer f.Close()
	idx := &Index{
		Symbols: make(map[string]string),
	}
	var docs []*scippb.Document
	visitor := scippb.IndexVisitor{
		VisitMetadata: func(ctx context.Context, m *scippb.Metadata) error {
			idx.Metadata = m
			return nil
		},
		VisitDocument: func(ctx context.Context, d *scippb.Document) error {
			docs = append(docs, d)
			return nil
		},
	}
	if err := visitor.ParseStreaming(context.Background(), f); err != nil {
		return nil, fmt.Errorf("scip parse: %w", err)
	}
	for _, doc := range docs {
		rel := filepath.ToSlash(doc.RelativePath)
		for _, occ := range doc.Occurrences {
			if occ.Symbol == "" {
				continue
			}
			if scippb.SymbolRole_Definition.Matches(occ) {
				idx.Symbols[occ.Symbol] = rel
			}
		}
	}
	seen := make(map[string]bool)
	for _, doc := range docs {
		from := filepath.ToSlash(doc.RelativePath)
		for _, occ := range doc.Occurrences {
			if occ.Symbol == "" {
				continue
			}
			if scippb.SymbolRole_Definition.Matches(occ) {
				continue
			}
			if !(scippb.SymbolRole_Import.Matches(occ) || scippb.SymbolRole_ReadAccess.Matches(occ) || scippb.SymbolRole_WriteAccess.Matches(occ)) {
				continue
			}
			to, ok := idx.Symbols[occ.Symbol]
			if !ok || to == from {
				continue
			}
			key := from + "->" + to + "->" + occ.Symbol
			if seen[key] {
				continue
			}
			seen[key] = true
			symName := symbolName(occ.Symbol)
			idx.Edges = append(idx.Edges, Edge{
				From:       from,
				To:         to,
				Symbols:    []string{symName},
				Confidence: ConfirmConfidence,
				Evidence:   []string{"scip:reference", "tier:2"},
			})
		}
	}
	return idx, nil
}

func symbolName(symbol string) string {
	if idx := strings.LastIndex(symbol, "/"); idx >= 0 {
		rest := symbol[idx+1:]
		if p := strings.Index(rest, "."); p >= 0 {
			return rest[p+1:]
		}
		return rest
	}
	return symbol
}

func MergeEvidence(existing, scipEvidence []string) []string {
	out := append([]string{}, existing...)
	for _, e := range scipEvidence {
		out = append(out, e)
	}
	return out
}
