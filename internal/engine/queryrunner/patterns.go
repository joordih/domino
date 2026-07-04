package queryrunner

import (
	"regexp"
	"strings"

	"github.com/jordih/domino/internal/engine/kind"
	"github.com/jordih/domino/internal/engine/result"
	"github.com/jordih/domino/internal/packs"
)

func RunPatterns(content []byte, cfg packs.PatternConfig) result.ExtractOutput {
	src := string(content)
	var imports []result.ImportCandidate
	seen := make(map[string]bool)
	for _, p := range cfg.Imports {
		re, err := regexp.Compile(p.Regex)
		if err != nil {
			continue
		}
		for _, m := range re.FindAllStringSubmatch(src, -1) {
			group := p.Group
			if group <= 0 || group >= len(m) {
				continue
			}
			raw := m[group]
			if raw == "" || seen[raw] {
				continue
			}
			seen[raw] = true
			kindVal := parseKind(p.Kind, p.ConfidenceHint)
			var symbols []string
			if p.SymbolGroup > 0 && p.SymbolGroup < len(m) {
				symbols = parseSymbols(m[p.SymbolGroup])
			} else if group == 1 && len(m) > 0 {
				symbols = parseSymbolsFromStmt(m[0])
			}
			imports = append(imports, result.ImportCandidate{
				Raw:            raw,
				Kind:           kindVal,
				ConfidenceHint: kindVal,
				Symbols:        symbols,
				Evidence:       []string{"pack:patterns", "tier:1"},
			})
		}
	}
	var exports []result.ExportCandidate
	exportSeen := make(map[string]bool)
	for _, p := range cfg.Exports {
		re, err := regexp.Compile(p.Regex)
		if err != nil {
			continue
		}
		for _, m := range re.FindAllStringSubmatch(src, -1) {
			group := p.Group
			if group <= 0 || group >= len(m) {
				continue
			}
			names := []string{m[group]}
			if strings.Contains(p.Regex, "\\{") {
				names = parseExportSymbols(m[group])
			}
			for _, name := range names {
				if name == "" || exportSeen[name] {
					continue
				}
				exportSeen[name] = true
				exports = append(exports, result.ExportCandidate{Name: name, Evidence: []string{"pack:patterns"}})
			}
		}
	}
	return result.ExtractOutput{Imports: imports, Exports: exports, Tier: 1, Evidence: []string{"tier:1"}}
}

func parseKind(kindStr, hint string) kind.Import {
	switch kindStr {
	case "static":
		return kind.Static
	case "dynamic_literal":
		return kind.DynamicLiteral
	case "dynamic_computed":
		return kind.DynamicComputed
	case "fallback":
		return kind.Fallback
	default:
		switch hint {
		case "dynamic_literal":
			return kind.DynamicLiteral
		case "dynamic_computed":
			return kind.DynamicComputed
		default:
			return kind.Static
		}
	}
}

func parseSymbolsFromStmt(stmt string) []string {
	start := strings.Index(stmt, "{")
	if start < 0 {
		return nil
	}
	end := strings.Index(stmt[start:], "}")
	if end < 0 {
		return nil
	}
	return parseSymbols(stmt[start+1 : start+end])
}

func parseSymbols(inner string) []string {
	var symbols []string
	for _, part := range strings.Split(inner, ",") {
		part = strings.TrimSpace(part)
		if part == "" || part == "type" {
			continue
		}
		name := part
		if idx := strings.Index(part, " as "); idx >= 0 {
			name = strings.TrimSpace(part[:idx])
		}
		if strings.HasPrefix(name, "type ") {
			name = strings.TrimSpace(name[5:])
		}
		symbols = append(symbols, name)
	}
	return symbols
}

func parseExportSymbols(inner string) []string {
	var symbols []string
	for _, part := range strings.Split(inner, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		name := part
		if idx := strings.Index(part, " as "); idx >= 0 {
			name = strings.TrimSpace(part[idx+4:])
		}
		symbols = append(symbols, name)
	}
	return symbols
}
