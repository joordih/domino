package resolver

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/jordih/domino/internal/manifest"
	"github.com/jordih/domino/internal/packs"
)

type Result struct {
	Path       string
	External   bool
	Ambiguous  bool
	Unresolved bool
	Evidence   []string
}

type Pipeline struct {
	Root     string
	Store    manifest.Store
	Config   packs.ResolveConfig
	Probes   []string
}

func NewPipeline(root string, cfg packs.ResolveConfig) *Pipeline {
	refs := make([]manifest.ManifestRef, len(cfg.Manifests))
	for i, m := range cfg.Manifests {
		refs[i] = manifest.ManifestRef{File: m.File, Parser: m.Parser, Extract: m.Extract}
	}
	store := manifest.Load(root, refs)
	manifest.ExtractTSConfig(store, root)
	probes := cfg.ProbeExtensions
	if len(probes) == 0 {
		probes = []string{"", ".ts", ".tsx", ".js", ".jsx", "/index.ts", "/index.js"}
	}
	return &Pipeline{Root: root, Store: store, Config: cfg, Probes: probes}
}

func (p *Pipeline) Resolve(fromFile, spec string) Result {
	if spec == "" {
		return Result{Unresolved: true, Evidence: []string{"resolved:unresolved"}}
	}
	ctx := resolveCtx{root: p.Root, fromFile: fromFile, spec: spec, store: p.Store, probes: p.Probes}
	for _, step := range p.Config.Pipeline {
		for name, opts := range step {
			res := p.runStep(ctx, name, opts)
			if res.Path != "" || res.External || res.Unresolved {
				return res
			}
			if res.Ambiguous {
				return res
			}
		}
	}
	return Result{Unresolved: true, Evidence: []string{"resolved:unresolved"}}
}

type resolveCtx struct {
	root     string
	fromFile string
	spec     string
	store    manifest.Store
	probes   []string
}

func (p *Pipeline) runStep(ctx resolveCtx, name string, opts packs.PipelineOpts) Result {
	switch name {
	case "relative":
		if !strings.HasPrefix(ctx.spec, ".") {
			return Result{}
		}
		fromDir := filepath.Dir(filepath.Join(p.Root, ctx.fromFile))
		abs := filepath.Clean(filepath.Join(fromDir, ctx.spec))
		return p.probe(abs, append([]string{}, "resolved:relative"))
	case "alias_map":
		aliases := p.loadAliases(opts.Source)
		for prefix, target := range aliases {
			if ctx.spec == prefix || strings.HasPrefix(ctx.spec, prefix+"/") {
				suffix := strings.TrimPrefix(ctx.spec, prefix)
				suffix = strings.TrimPrefix(suffix, "/")
				abs := filepath.Join(p.Root, filepath.FromSlash(target), filepath.FromSlash(suffix))
				return p.probe(abs, []string{"resolved:alias_map"})
			}
		}
		_, paths := manifest.TSPaths(ctx.store)
		for prefix, target := range paths {
			if ctx.spec == prefix || strings.HasPrefix(ctx.spec, prefix+"/") {
				suffix := strings.TrimPrefix(ctx.spec, prefix)
				suffix = strings.TrimPrefix(suffix, "/")
				abs := filepath.Join(p.Root, filepath.FromSlash(target), filepath.FromSlash(suffix))
				return p.probe(abs, []string{"resolved:alias_map"})
			}
		}
	case "root_relative":
		baseURL, _ := manifest.TSPaths(ctx.store)
		if baseURL != "" && !strings.HasPrefix(ctx.spec, ".") {
			abs := filepath.Join(p.Root, filepath.FromSlash(baseURL), filepath.FromSlash(ctx.spec))
			if res := p.probe(abs, []string{"resolved:root_relative"}); res.Path != "" {
				return res
			}
		}
		for _, rootKey := range opts.Roots {
			for file, data := range ctx.store {
				if v, ok := data[strings.TrimPrefix(rootKey, file+".")]; ok {
					if s, ok := v.(string); ok {
						abs := filepath.Join(ctx.root, s, ctx.spec)
						if res := p.probe(abs, []string{"resolved:root_relative"}); res.Path != "" {
							return res
						}
					}
				}
				_ = file
			}
			if rootKey == "vendor" {
				abs := filepath.Join(ctx.root, "vendor", ctx.spec)
				if res := p.probe(abs, []string{"resolved:vendor"}); res.Path != "" {
					res.External = opts.Classify == "external_vendored"
					return res
				}
			}
			for _, mod := range manifest.GetSlice(ctx.store, "go.work", "use") {
				abs := filepath.Join(ctx.root, mod, ctx.spec)
				if res := p.probePackage(abs, []string{"resolved:workspace"}); res.Path != "" {
					return res
				}
			}
		}
	case "manifest_prefix":
		mod := p.modulePath(opts.Source)
		if mod != "" && strings.HasPrefix(ctx.spec, mod) {
			suffix := strings.TrimPrefix(ctx.spec, mod)
			suffix = strings.TrimPrefix(suffix, "/")
			abs := filepath.Join(p.Root, filepath.FromSlash(suffix))
			if res := p.probePackage(abs, []string{"resolved:manifest_prefix"}); res.Path != "" {
				return res
			}
		}
	case "dotted_path":
		if strings.Contains(ctx.spec, ".") && !strings.Contains(ctx.spec, "/") {
			path := filepath.Join(p.Root, filepath.FromSlash(strings.ReplaceAll(ctx.spec, ".", "/")))
			return p.probe(path, []string{"resolved:dotted_path"})
		}
	case "classify_external":
		if opts.Pattern != "" {
			re := regexp.MustCompile(opts.Pattern)
			if re.MatchString(ctx.spec) {
				return Result{External: true, Evidence: []string{"resolved:external"}}
			}
		}
		for _, b := range opts.Boundaries {
			if strings.Contains(ctx.spec, b) {
				return Result{External: true, Evidence: []string{"resolved:external"}}
			}
		}
		if !strings.HasPrefix(ctx.spec, ".") && !strings.HasPrefix(ctx.spec, "/") {
			if strings.Contains(ctx.spec, "node_modules") {
				return Result{External: true, Evidence: []string{"resolved:external"}}
			}
			if p.looksExternal(ctx.spec) {
				return Result{External: true, Evidence: []string{"resolved:external"}}
			}
		}
	case "mark_unresolved":
		return Result{Unresolved: true, Evidence: []string{"resolved:unresolved"}}
	}
	return Result{}
}

func (p *Pipeline) loadAliases(source string) map[string]string {
	out := make(map[string]string)
	if source == "gomod.replaces" {
		for file := range p.Store {
			if strings.HasSuffix(file, "go.mod") {
				for from, to := range manifest.GetReplaceMap(p.Store, file) {
					out[from] = to
				}
			}
		}
		return out
	}
	if strings.Contains(source, "aliases") {
		_, paths := manifest.TSPaths(p.Store)
		return paths
	}
	return out
}

func (p *Pipeline) modulePath(source string) string {
	for file := range p.Store {
		if strings.HasSuffix(file, "go.mod") {
			if v := manifest.GetString(p.Store, file, "module_path"); v != "" {
				return v
			}
			return manifest.GetString(p.Store, file, "module")
		}
	}
	return ""
}

func (p *Pipeline) probe(abs string, evidence []string) Result {
	var matches []string
	for _, ext := range p.Probes {
		candidate := abs + ext
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			rel, err := filepath.Rel(p.Root, candidate)
			if err != nil {
				continue
			}
			matches = append(matches, filepath.ToSlash(rel))
		}
	}
	if len(matches) == 1 {
		return Result{Path: matches[0], Evidence: evidence}
	}
	if len(matches) > 1 {
		return Result{Path: matches[0], Ambiguous: true, Evidence: append(evidence, "resolved:probe_ambiguous")}
	}
	return Result{}
}

func (p *Pipeline) probePackage(dir string, evidence []string) Result {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return Result{}
	}
	var matches []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".go") && !strings.HasSuffix(e.Name(), "_test.go") {
			rel, err := filepath.Rel(p.Root, filepath.Join(dir, e.Name()))
			if err != nil {
				continue
			}
			matches = append(matches, filepath.ToSlash(rel))
		}
	}
	if len(matches) == 1 {
		return Result{Path: matches[0], Evidence: evidence}
	}
	if len(matches) > 1 {
		return Result{Path: matches[0], Ambiguous: true, Evidence: append(evidence, "resolved:probe_ambiguous")}
	}
	return Result{}
}

func (p *Pipeline) looksExternal(spec string) bool {
	if strings.HasPrefix(spec, ".") {
		return false
	}
	if strings.HasPrefix(spec, "@") {
		return false
	}
	parts := strings.Split(spec, "/")
	if len(parts) == 0 {
		return false
	}
	return strings.Contains(parts[0], ".")
}
