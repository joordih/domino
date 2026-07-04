package report

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jordih/domino/internal/impact"
	"github.com/jordih/domino/internal/mapping"
)

func HumanImpact(r impact.Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Impact from %d changed file(s)\n\n", len(r.Origins))
	for _, item := range r.Items {
		fmt.Fprintf(&b, "  %s  depth=%d  score=%.3f\n", item.Path, item.Depth, item.Score)
	}
	if len(r.Items) == 0 {
		b.WriteString("  (no downstream impact)\n")
	}
	return b.String()
}

func JSONImpact(r impact.Result) ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}

func MermaidImpact(r impact.Result, origins []string) string {
	var b strings.Builder
	b.WriteString("graph TD\n")
	for _, o := range origins {
		id := sanitize(o)
		b.WriteString(fmt.Sprintf("  %s[%s]\n", id, o))
	}
	for _, item := range r.Items {
		from := sanitize(r.Origins[0])
		to := sanitize(item.Path)
		b.WriteString(fmt.Sprintf("  %s -->|%d| %s\n", from, item.Depth, to))
	}
	return b.String()
}

func sanitize(s string) string {
	s = strings.ReplaceAll(s, ".", "_")
	s = strings.ReplaceAll(s, "/", "_")
	s = strings.ReplaceAll(s, "-", "_")
	return s
}

type TestsOutput struct {
	Static  []string `json:"static"`
	Dynamic []string `json:"dynamic,omitempty"`
	Command string   `json:"command"`
}

func HumanTests(t TestsOutput) string {
	var b strings.Builder
	b.WriteString("Suggested tests:\n")
	for _, test := range t.Static {
		fmt.Fprintf(&b, "  %s\n", test)
	}
	if len(t.Dynamic) > 0 {
		b.WriteString("\nDynamic subset:\n")
		for _, test := range t.Dynamic {
			fmt.Fprintf(&b, "  %s\n", test)
		}
	}
	fmt.Fprintf(&b, "\nCommand: %s\n", t.Command)
	return b.String()
}

func JSONTests(t TestsOutput) ([]byte, error) {
	return json.MarshalIndent(t, "", "  ")
}

func PRComment(origins []string, items []impact.Item, tests TestsOutput, rollups []mapping.RollupItem, critical []string) string {
	var b strings.Builder
	b.WriteString("## Domino Impact Report\n\n")
	b.WriteString("### Changed files\n")
	for _, o := range origins {
		fmt.Fprintf(&b, "- `%s`\n", o)
	}
	if len(rollups) > 0 {
		b.WriteString("\n### Features / Modules touched\n")
		for _, r := range rollups {
			fmt.Fprintf(&b, "- **%s** (score %.2f, %d files)\n", r.Name, r.Score, len(r.Files))
		}
	}
	if len(critical) > 0 {
		b.WriteString("\n### Critical files affected (high fan-in)\n")
		for _, c := range critical {
			fmt.Fprintf(&b, "- `%s`\n", c)
		}
	}
	b.WriteString("\n### Impacted files\n")
	if len(items) == 0 {
		b.WriteString("_No downstream impact detected._\n")
	} else {
		for _, item := range items {
			fmt.Fprintf(&b, "- `%s` (depth %d, score %.2f)\n", item.Path, item.Depth, item.Score)
		}
	}
	if len(tests.Static) > 0 {
		b.WriteString("\n### Suggested tests\n")
		for _, t := range tests.Static {
			fmt.Fprintf(&b, "- `%s`\n", t)
		}
		fmt.Fprintf(&b, "\n```\n%s\n```\n", tests.Command)
	}
	return b.String()
}
