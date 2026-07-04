package engine

import (
	"sync"

	"github.com/jordih/domino/internal/engine/confidence"
	"github.com/jordih/domino/internal/engine/doctor"
	"github.com/jordih/domino/internal/engine/fallback"
	"github.com/jordih/domino/internal/engine/goparser"
	"github.com/jordih/domino/internal/engine/queryrunner"
	"github.com/jordih/domino/internal/engine/resolver"
	"github.com/jordih/domino/internal/engine/result"
	"github.com/jordih/domino/internal/engine/treesitter"
	"github.com/jordih/domino/internal/epicenter"
	"github.com/jordih/domino/internal/packs"
)

type Engine struct {
	root    string
	loader  *packs.Loader
	config  *epicenter.Config
	pipes   map[string]*resolver.Pipeline
	pipesMu sync.RWMutex
}

func New(root string) (*Engine, error) {
	loader, err := packs.NewLoaderWithRoot(root)
	if err != nil {
		return nil, err
	}
	cfg, err := epicenter.Load(root)
	if err != nil {
		return nil, err
	}
	return &Engine{root: root, loader: loader, config: cfg, pipes: make(map[string]*resolver.Pipeline)}, nil
}

func (e *Engine) Loader() *packs.Loader {
	return e.loader
}

func (e *Engine) pipeline(p *packs.Pack) *resolver.Pipeline {
	e.pipesMu.RLock()
	pipe, ok := e.pipes[p.Name]
	e.pipesMu.RUnlock()
	if ok {
		return pipe
	}
	e.pipesMu.Lock()
	defer e.pipesMu.Unlock()
	if pipe, ok = e.pipes[p.Name]; ok {
		return pipe
	}
	pipe = resolver.NewPipeline(e.root, p.Resolve)
	e.pipes[p.Name] = pipe
	return pipe
}

func (e *Engine) Extract(path string, content []byte) result.ExtractResult {
	pack, ok := e.loader.ForFile(path)
	if !ok {
		out := fallback.Extract(path, content)
		return e.resolve(path, out)
	}
	var out result.ExtractOutput
	switch pack.Parser {
	case "go_stdlib":
		out = goparser.Extract(path, content)
	default:
		tsOut, err := treesitter.Extract(path, content, pack, e.loader)
		if err == nil && len(tsOut.Imports) > 0 {
			out = tsOut
		} else if len(pack.Patterns.Imports) > 0 {
			out = queryrunner.RunPatterns(content, pack.Patterns)
		} else {
			out = fallback.Extract(path, content)
			out.Tier = 1
		}
	}
	resultOut := e.resolveWithPack(path, pack, out)
	if len(resultOut.Dependencies) == 0 && out.Tier > 1 {
		fb := fallback.Extract(path, content)
		fbResult := e.resolve(path, fb)
		resultOut.Dependencies = append(resultOut.Dependencies, fbResult.Dependencies...)
	}
	return resultOut
}

func (e *Engine) resolve(path string, out result.ExtractOutput) result.ExtractResult {
	return e.resolveWithPack(path, nil, out)
}

func (e *Engine) resolveWithPack(path string, pack *packs.Pack, out result.ExtractOutput) result.ExtractResult {
	var pipe *resolver.Pipeline
	if pack != nil {
		pipe = e.pipeline(pack)
	}
	var deps []result.ResolvedImport
	for _, imp := range out.Imports {
		kindVal := imp.Kind
		if kindVal == "" {
			kindVal = imp.ConfidenceHint
		}
		evidence := append([]string{}, imp.Evidence...)
		evidence = append(evidence, out.Evidence...)
		if pipe == nil {
			conf, ev := confidence.Compute(kindVal, confidence.Resolution{Unresolved: true}, evidence)
			deps = append(deps, result.ResolvedImport{
				Target:     imp.Raw,
				Confidence: conf,
				Symbols:    imp.Symbols,
				Evidence:   ev,
				Kind:       kindVal,
				Unresolved: true,
			})
			continue
		}
		res := pipe.Resolve(path, imp.Raw)
		conf, ev := confidence.Compute(kindVal, confidence.Resolution{
			Resolved:   res.Path != "",
			External:   res.External,
			Ambiguous:  res.Ambiguous,
			Unresolved: res.Unresolved,
		}, append(evidence, res.Evidence...))
		deps = append(deps, result.ResolvedImport{
			Target:     firstTarget(res, imp.Raw),
			External:   res.External,
			Confidence: conf,
			Symbols:    imp.Symbols,
			Evidence:   ev,
			Kind:       kindVal,
			Unresolved: res.Unresolved && res.Path == "" && !res.External,
		})
	}
	return result.ExtractResult{Dependencies: deps, Exports: out.Exports, Tier: out.Tier}
}

func firstTarget(res resolver.Result, raw string) string {
	if res.Path != "" {
		return res.Path
	}
	return raw
}

func (e *Engine) DynamicHints() []doctor.RuntimeHint {
	var hints []doctor.RuntimeHint
	for _, p := range e.loader.All() {
		for _, h := range p.RuntimeHints {
			hints = append(hints, doctor.RuntimeHint{File: h.File, Hint: h.Hint, Target: h.Target})
		}
	}
	if e.config != nil {
		for _, h := range e.config.AllRuntimeHints() {
			hints = append(hints, doctor.RuntimeHint{File: h.File, Hint: h.Hint, Target: h.Target})
		}
	}
	return hints
}

func (e *Engine) Config() *epicenter.Config {
	return e.config
}
