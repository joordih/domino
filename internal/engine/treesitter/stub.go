//go:build !treesitter

package treesitter

import (
	"github.com/jordih/domino/internal/engine/queryrunner"
	"github.com/jordih/domino/internal/engine/result"
	"github.com/jordih/domino/internal/packs"
)

func Extract(path string, content []byte, pack *packs.Pack, loader *packs.Loader) (result.ExtractOutput, error) {
	_ = path
	_ = loader
	if len(pack.Patterns.Imports) > 0 {
		return queryrunner.RunPatterns(content, pack.Patterns), nil
	}
	return result.ExtractOutput{Tier: 1, Evidence: []string{"tier:1", "treesitter:unavailable"}}, nil
}

func Available() bool {
	return false
}
