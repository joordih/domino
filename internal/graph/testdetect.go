package graph

import (
	"path/filepath"
	"strings"
)

var DefaultTestPatterns = []string{
	"*_test.go",
	"*.test.ts",
	"*.test.tsx",
	"*.test.js",
	"*.test.jsx",
	"*.spec.ts",
	"*.spec.tsx",
	"*.spec.js",
	"*.spec.jsx",
}

func IsTestFile(path string, patterns []string) bool {
	if len(patterns) == 0 {
		patterns = DefaultTestPatterns
	}
	norm := filepath.ToSlash(path)
	base := filepath.Base(norm)
	dir := filepath.Dir(norm)
	for _, p := range patterns {
		if matchGlob(p, base) {
			return true
		}
		if strings.Contains(p, "/") && matchGlob(p, norm) {
			return true
		}
	}
	if strings.Contains(dir, "__tests__") {
		return true
	}
	return false
}

func matchGlob(pattern, name string) bool {
	if pattern == name {
		return true
	}
	if strings.HasPrefix(pattern, "*") && strings.HasSuffix(pattern, "*") {
		return strings.Contains(name, pattern[1:len(pattern)-1])
	}
	if strings.HasPrefix(pattern, "*") {
		return strings.HasSuffix(name, pattern[1:])
	}
	if strings.HasSuffix(pattern, "*") {
		return strings.HasPrefix(name, pattern[:len(pattern)-1])
	}
	return false
}
