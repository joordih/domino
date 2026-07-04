package mapping

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Modules  map[string][]string `yaml:"modules"`
	Features map[string][]string `yaml:"features"`
}

type RollupItem struct {
	Name   string   `json:"name"`
	Score  float64  `json:"score"`
	Depth  int      `json:"depth"`
	Files  []string `json:"files"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	if cfg.Modules == nil {
		cfg.Modules = make(map[string][]string)
	}
	if cfg.Features == nil {
		cfg.Features = make(map[string][]string)
	}
	return &cfg, nil
}

func MatchGroups(cfg *Config, file string, by string) []string {
	groups := cfg.Modules
	if by == "feature" {
		groups = cfg.Features
	}
	var matched []string
	for name, globs := range groups {
		for _, g := range globs {
			if matchGlob(g, file) {
				matched = append(matched, name)
				break
			}
		}
	}
	sort.Strings(matched)
	return matched
}

func Rollup(cfg *Config, items []RollupInput, by string) []RollupItem {
	groups := cfg.Modules
	if by == "feature" {
		groups = cfg.Features
	}
	acc := make(map[string]*RollupItem)
	for _, item := range items {
		for name, globs := range groups {
			for _, g := range globs {
				if matchGlob(g, item.Path) {
					r, ok := acc[name]
					if !ok {
						r = &RollupItem{Name: name, Depth: item.Depth, Score: item.Score}
						acc[name] = r
					}
					if item.Score > r.Score {
						r.Score = item.Score
					}
					if item.Depth < r.Depth {
						r.Depth = item.Depth
					}
					r.Files = append(r.Files, item.Path)
				}
			}
		}
	}
	result := make([]RollupItem, 0, len(acc))
	for _, r := range acc {
		sort.Strings(r.Files)
		result = append(result, *r)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Score != result[j].Score {
			return result[i].Score > result[j].Score
		}
		return result[i].Name < result[j].Name
	})
	return result
}

type RollupInput struct {
	Path  string
	Depth int
	Score float64
}

func matchGlob(pattern, path string) bool {
	pattern = filepath.ToSlash(pattern)
	path = filepath.ToSlash(path)
	if pattern == path {
		return true
	}
	if strings.HasSuffix(pattern, "/**") {
		prefix := strings.TrimSuffix(pattern, "/**")
		return strings.HasPrefix(path, prefix+"/") || path == prefix
	}
	if strings.HasSuffix(pattern, "/*") {
		prefix := strings.TrimSuffix(pattern, "/*")
		if !strings.HasPrefix(path, prefix+"/") {
			return false
		}
		rest := strings.TrimPrefix(path, prefix+"/")
		return !strings.Contains(rest, "/")
	}
	if strings.HasPrefix(pattern, "**/") {
		suffix := strings.TrimPrefix(pattern, "**/")
		return strings.HasSuffix(path, suffix) || strings.Contains(path, "/"+suffix)
	}
	return false
}

func Propose(root string) (*Config, error) {
	cfg := &Config{
		Modules:  make(map[string][]string),
		Features: make(map[string][]string),
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		name := e.Name()
		cfg.Modules[name] = []string{fmt.Sprintf("%s/**", name), fmt.Sprintf("src/%s/**", name)}
		cfg.Features[name] = []string{fmt.Sprintf("**/%s/**", name)}
	}
	return cfg, nil
}

func Write(path string, cfg *Config) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
