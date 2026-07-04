package manifest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

type Store map[string]map[string]interface{}

func Load(root string, refs []ManifestRef) Store {
	store := make(Store)
	for _, ref := range refs {
		path := filepath.Join(root, ref.File)
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var parsed map[string]interface{}
		switch ref.Parser {
		case "gomod", "":
			if strings.HasSuffix(ref.File, "go.mod") {
				parsed = parseGoMod(string(data))
			} else if strings.HasSuffix(ref.File, "go.work") {
				parsed = parseGoWork(string(data))
			} else {
				_ = json.Unmarshal(data, &parsed)
			}
		case "json":
			_ = json.Unmarshal(data, &parsed)
		default:
			if strings.HasSuffix(ref.File, ".json") {
				_ = json.Unmarshal(data, &parsed)
			} else if strings.HasSuffix(ref.File, "go.mod") {
				parsed = parseGoMod(string(data))
			}
		}
		if parsed == nil {
			continue
		}
		extracted := make(map[string]interface{})
		for key, pathExpr := range ref.Extract {
			extracted[key] = getPath(parsed, pathExpr)
		}
		store[ref.File] = extracted
	}
	return store
}

type ManifestRef struct {
	File    string
	Parser  string
	Extract map[string]string
}

func parseGoMod(content string) map[string]interface{} {
	out := make(map[string]interface{})
	var replaces []map[string]string
	var modules []string
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			out["module"] = strings.TrimSpace(strings.TrimPrefix(line, "module "))
		}
		if strings.HasPrefix(line, "replace ") {
			parts := strings.Fields(line)
			if len(parts) >= 4 {
				replaces = append(replaces, map[string]string{"from": parts[1], "to": parts[3]})
			}
		}
	}
	if len(replaces) > 0 {
		out["replace"] = replaces
	}
	_ = modules
	return out
}

func parseGoWork(content string) map[string]interface{} {
	out := make(map[string]interface{})
	var modules []string
	inUse := false
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "use (" {
			inUse = true
			continue
		}
		if inUse {
			if line == ")" {
				inUse = false
				continue
			}
			modules = append(modules, strings.Trim(line, "./"))
		}
	}
	if len(modules) > 0 {
		out["use"] = modules
	}
	return out
}

func getPath(data map[string]interface{}, expr string) interface{} {
	parts := strings.Split(expr, ".")
	var cur interface{} = data
	for _, p := range parts {
		m, ok := cur.(map[string]interface{})
		if !ok {
			return nil
		}
		cur = m[p]
	}
	return cur
}

func GetString(store Store, file, key string) string {
	m, ok := store[file]
	if !ok {
		return ""
	}
	v, ok := m[key].(string)
	if !ok {
		return ""
	}
	return v
}

func GetMap(store Store, file, key string) map[string]interface{} {
	m, ok := store[file]
	if !ok {
		return nil
	}
	v, ok := m[key].(map[string]interface{})
	if !ok {
		return nil
	}
	return v
}

func GetSlice(store Store, file, key string) []string {
	m, ok := store[file]
	if !ok {
		return nil
	}
	raw, ok := m[key].([]interface{})
	if !ok {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func GetReplaceMap(store Store, file string) map[string]string {
	m, ok := store[file]
	if !ok {
		return nil
	}
	raw, ok := m["replace"].([]map[string]string)
	if !ok {
		if arr, ok := m["replace"].([]interface{}); ok {
			out := make(map[string]string)
			for _, item := range arr {
				if pair, ok := item.(map[string]interface{}); ok {
					from, _ := pair["from"].(string)
					to, _ := pair["to"].(string)
					if from != "" && to != "" {
						out[from] = to
					}
				}
			}
			return out
		}
		return nil
	}
	out := make(map[string]string)
	for _, pair := range raw {
		out[pair["from"]] = pair["to"]
	}
	return out
}

func TSPaths(store Store) (baseURL string, paths map[string]string) {
	paths = make(map[string]string)
	for file, data := range store {
		if !strings.Contains(file, "tsconfig") {
			continue
		}
		if v, ok := data["aliases"].(map[string]string); ok {
			for k, val := range v {
				paths[k] = val
			}
		}
		if v, ok := data["roots"].(string); ok {
			baseURL = v
		}
		_ = file
	}
	return baseURL, paths
}

func ExtractTSConfig(store Store, root string) {
	for file := range store {
		if !strings.Contains(file, "tsconfig") {
			continue
		}
		path := filepath.Join(root, file)
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var cfg struct {
			CompilerOptions struct {
				BaseURL string              `json:"baseUrl"`
				Paths   map[string][]string `json:"paths"`
			} `json:"compilerOptions"`
		}
		if json.Unmarshal(data, &cfg) != nil {
			continue
		}
		baseDir := filepath.Dir(path)
		baseURL := cfg.CompilerOptions.BaseURL
		if baseURL == "" {
			baseURL = "."
		}
		rootsAbs := filepath.Join(baseDir, baseURL)
		if rel, err := filepath.Rel(root, rootsAbs); err == nil {
			store[file]["roots"] = filepath.ToSlash(rel)
		}
		aliases := make(map[string]string)
		for k, v := range cfg.CompilerOptions.Paths {
			if len(v) == 0 {
				continue
			}
			key := strings.TrimSuffix(k, "/*")
			val := strings.TrimSuffix(v[0], "/*")
			abs := filepath.Join(baseDir, val)
			rel, err := filepath.Rel(root, abs)
			if err != nil {
				continue
			}
			aliases[key] = filepath.ToSlash(rel)
		}
		store[file]["aliases"] = aliases
	}
}
