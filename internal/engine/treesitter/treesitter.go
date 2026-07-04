//go:build treesitter

package treesitter

import (
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/golang"
	"github.com/smacker/go-tree-sitter/javascript"
	"github.com/smacker/go-tree-sitter/typescript/typescript"
	"github.com/jordih/domino/internal/engine/kind"
	"github.com/jordih/domino/internal/engine/result"
	"github.com/jordih/domino/internal/packs"
)

func Available() bool {
	return true
}

func Extract(path string, content []byte, pack *packs.Pack, loader *packs.Loader) (result.ExtractOutput, error) {
	lang, querySrc, err := languageFor(pack, loader)
	if err != nil || lang == nil {
		return result.ExtractOutput{Tier: 1, Evidence: []string{"tier:1", "treesitter:no_grammar"}}, err
	}
	parser := sitter.NewParser()
	parser.SetLanguage(lang)
	tree := parser.Parse(nil, content)
	if tree == nil {
		return result.ExtractOutput{}, nil
	}
	defer tree.Close()
	query, err := sitter.NewQuery([]byte(querySrc), lang)
	if err != nil {
		return result.ExtractOutput{}, err
	}
	defer query.Close()
	cursor := sitter.NewQueryCursor()
	defer cursor.Close()
	cursor.Exec(query, tree.RootNode())
	var imports []result.ImportCandidate
	seen := make(map[string]bool)
	for {
		m, ok := cursor.NextMatch()
		if !ok {
			break
		}
		for _, c := range m.Captures {
			name := query.CaptureNameForId(c.Index)
			text := c.Node.Content(content)
			text = trimQuotes(text)
			if text == "" || seen[text] {
				continue
			}
			seen[text] = true
			imports = append(imports, result.ImportCandidate{
				Raw:            text,
				Kind:           captureKind(name),
				ConfidenceHint: captureKind(name),
				Evidence:       []string{"treesitter:" + name, "tier:1"},
			})
		}
	}
	symbols := extractSymbols(content, lang, pack, loader)
	return result.ExtractOutput{
		Imports:  imports,
		Exports:  symbols,
		Tier:     1,
		Evidence: []string{"tier:1", "treesitter:query"},
	}, nil
}

func languageFor(pack *packs.Pack, loader *packs.Loader) (*sitter.Language, string, error) {
	queryFile := pack.Queries.Imports
	if queryFile == "" {
		queryFile = "imports.scm"
	}
	queryBytes, err := loader.ReadQuery(pack, queryFile)
	if err != nil {
		return nil, "", err
	}
	switch pack.Grammar {
	case "typescript", "tsx":
		return typescript.GetLanguage(), string(queryBytes), nil
	case "javascript", "js":
		return javascript.GetLanguage(), string(queryBytes), nil
	case "go":
		return golang.GetLanguage(), string(queryBytes), nil
	default:
		return typescript.GetLanguage(), string(queryBytes), nil
	}
}

func extractSymbols(content []byte, lang *sitter.Language, pack *packs.Pack, loader *packs.Loader) []result.ExportCandidate {
	if pack.Queries.Symbols == "" {
		return nil
	}
	queryBytes, err := loader.ReadQuery(pack, pack.Queries.Symbols)
	if err != nil {
		return nil
	}
	query, err := sitter.NewQuery(queryBytes, lang)
	if err != nil {
		return nil
	}
	defer query.Close()
	parser := sitter.NewParser()
	parser.SetLanguage(lang)
	tree := parser.Parse(nil, content)
	if tree == nil {
		return nil
	}
	defer tree.Close()
	cursor := sitter.NewQueryCursor()
	defer cursor.Close()
	cursor.Exec(query, tree.RootNode())
	var exports []result.ExportCandidate
	seen := make(map[string]bool)
	for {
		m, ok := cursor.NextMatch()
		if !ok {
			break
		}
		for _, c := range m.Captures {
			name := c.Node.Content(content)
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			exports = append(exports, result.ExportCandidate{Name: name, Evidence: []string{"treesitter:export"}})
		}
	}
	return exports
}

func captureKind(name string) kind.Import {
	switch {
	case strings.Contains(name, "dynamic.computed"):
		return kind.DynamicComputed
	case strings.Contains(name, "dynamic"):
		return kind.DynamicLiteral
	default:
		return kind.Static
	}
}

func trimQuotes(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	if strings.HasPrefix(s, "`") && strings.HasSuffix(s, "`") {
		return s[1 : len(s)-1]
	}
	return s
}
