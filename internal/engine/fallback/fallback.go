package fallback

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/jordih/domino/internal/engine/kind"
	"github.com/jordih/domino/internal/engine/result"
)

var universalPatterns = []struct {
	re   *regexp.Regexp
	kind kind.Import
}{
	{regexp.MustCompile(`(?m)^\s*(?:import|require|include|use|using|source|load)\s+['"]([^'"]+)['"]`), kind.Static},
	{regexp.MustCompile(`(?m)(?:import|require|include)\s*\(\s*['"]([^'"]+)['"]`), kind.Static},
	{regexp.MustCompile(`(?m)#include\s*[<"]([^>"]+)[>"]`), kind.Static},
	{regexp.MustCompile(`(?m)import\s*\(\s*['"]([^'"]+)['"]\s*\)`), kind.DynamicLiteral},
}

func Extract(path string, content []byte) result.ExtractOutput {
	src := string(content)
	var imports []result.ImportCandidate
	seen := make(map[string]bool)
	for _, p := range universalPatterns {
		for _, m := range p.re.FindAllStringSubmatch(src, -1) {
			if len(m) < 2 || seen[m[1]] {
				continue
			}
			seen[m[1]] = true
			imports = append(imports, result.ImportCandidate{
				Raw:            m[1],
				Kind:           kind.Fallback,
				ConfidenceHint: p.kind,
				Evidence:       []string{"fallback:universal"},
			})
		}
	}
	_ = filepath.Ext(path)
	return result.ExtractOutput{
		Imports:  imports,
		Tier:     3,
		Evidence: []string{"tier:3"},
	}
}

func MatchExtension(path string, exts []string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	for _, e := range exts {
		if ext == strings.ToLower(e) {
			return true
		}
	}
	return false
}
