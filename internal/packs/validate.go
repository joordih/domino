package packs

import (
	"fmt"
	"regexp"
)

func Validate(p *Pack) []string {
	var issues []string
	if p.Name == "" {
		issues = append(issues, "missing name")
	}
	if len(p.Extensions) == 0 && p.Parser != "go_stdlib" {
		issues = append(issues, "missing extensions")
	}
	if p.Parser != "go_stdlib" && len(p.Patterns.Imports) == 0 && p.Queries.Imports == "" {
		issues = append(issues, "no import patterns or queries")
	}
	for i, pat := range p.Patterns.Imports {
		if _, err := regexp.Compile(pat.Regex); err != nil {
			issues = append(issues, fmt.Sprintf("imports[%d] invalid regex: %v", i, err))
		}
	}
	for i, pat := range p.Patterns.Exports {
		if _, err := regexp.Compile(pat.Regex); err != nil {
			issues = append(issues, fmt.Sprintf("exports[%d] invalid regex: %v", i, err))
		}
	}
	if len(p.Resolve.Pipeline) == 0 && p.Parser != "go_stdlib" && len(p.Patterns.Imports) > 0 {
		issues = append(issues, "missing resolve pipeline")
	}
	return issues
}

func ValidateAll(l *Loader) map[string][]string {
	out := make(map[string][]string)
	for _, p := range l.All() {
		if issues := Validate(p); len(issues) > 0 {
			out[p.Name] = issues
		}
	}
	return out
}
