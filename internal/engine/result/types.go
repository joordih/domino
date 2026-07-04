package result

import "github.com/jordih/domino/internal/engine/kind"

type ImportKind = kind.Import

const (
	KindStatic          = kind.Static
	KindDynamicLiteral  = kind.DynamicLiteral
	KindDynamicComputed = kind.DynamicComputed
	KindFallback        = kind.Fallback
)

type ImportCandidate struct {
	Raw            string
	Kind           ImportKind
	Span           [2]int
	ConfidenceHint ImportKind
	Symbols        []string
	Evidence       []string
}

type ExportCandidate struct {
	Name     string
	Evidence []string
}

type ExtractOutput struct {
	Imports  []ImportCandidate
	Exports  []ExportCandidate
	Tier     int
	Evidence []string
}

type ResolvedImport struct {
	Target     string
	External   bool
	Confidence float64
	Symbols    []string
	Evidence   []string
	Kind       ImportKind
	Unresolved bool
}

type ExtractResult struct {
	Dependencies []ResolvedImport
	Exports      []ExportCandidate
	Tier         int
}
