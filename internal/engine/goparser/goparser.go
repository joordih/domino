package goparser

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"

	"github.com/jordih/domino/internal/engine/kind"
	"github.com/jordih/domino/internal/engine/result"
)

func Extract(path string, content []byte) result.ExtractOutput {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, content, parser.ImportsOnly|parser.ParseComments)
	if err != nil {
		return result.ExtractOutput{Tier: 1, Evidence: []string{"tier:1", "go:parse_error"}}
	}
	var imports []result.ImportCandidate
	for _, imp := range f.Imports {
		spec := strings.Trim(imp.Path.Value, `"`)
		imports = append(imports, result.ImportCandidate{
			Raw:            spec,
			Kind:           kind.Static,
			ConfidenceHint: kind.Static,
			Evidence:       []string{"go:stdlib", "tier:1"},
		})
	}
	var exports []result.ExportCandidate
	if !strings.HasSuffix(filepath.Base(path), "_test.go") {
		full, err := parser.ParseFile(fset, path, content, parser.ParseComments)
		if err == nil {
			for name := range full.Scope.Objects {
				if token.IsExported(name) {
					exports = append(exports, result.ExportCandidate{Name: name, Evidence: []string{"go:stdlib"}})
				}
			}
		}
	}
	return result.ExtractOutput{Imports: imports, Exports: exports, Tier: 1, Evidence: []string{"tier:1"}}
}
