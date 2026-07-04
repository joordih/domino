package ai

import (
	"context"
	"fmt"
	"strings"

	"github.com/jordih/domino/internal/impact"
	"github.com/jordih/domino/internal/mapping"
	"github.com/jordih/domino/internal/report"
)

type Input struct {
	Root     string
	Impact   impact.Result
	Tests    report.TestsOutput
	Doctor   string
	Nodes    int
	Edges    int
	Cycles   int
	Rollups  []mapping.RollupItem
	Critical []string
	Provider string
}

type Provider interface {
	Name() string
	AuthStatus(ctx context.Context) (string, bool)
	Generate(ctx context.Context, in Input) (string, error)
}

func NewProvider(name, claudeCmd, codexCmd, model string) (Provider, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "off", "none":
		return nil, fmt.Errorf("report provider disabled")
	case "claude-cli", "claude":
		return &ClaudeCLI{Command: claudeCmd, Model: model}, nil
	case "codex-cli", "codex":
		return &CodexCLI{Command: codexCmd, Model: model}, nil
	default:
		return nil, fmt.Errorf("unknown report provider %q", name)
	}
}

const (
	maxOriginsListed  = 80
	maxAffectedListed = 50
)

func writeTruncatedList(b *strings.Builder, total, limit int, writeItem func(i int)) {
	shown := total
	if shown > limit {
		shown = limit
	}
	for i := 0; i < shown; i++ {
		writeItem(i)
	}
	if total > limit {
		fmt.Fprintf(b, "- ... and %d more\n", total-limit)
	}
}

func BuildPrompt(in Input) string {
	var b strings.Builder
	b.WriteString("You are Domino, a dependency impact analyst. Write a concise impact report in Markdown (Spanish).\n")
	b.WriteString("All data is provided below — do not ask for more context, do not use tools, do not invent files or scores.\n\n")
	fmt.Fprintf(&b, "## Graph\n- Nodes: %d\n- Edges: %d\n- Cycles: %d\n\n", in.Nodes, in.Edges, in.Cycles)
	b.WriteString("## Changed files (origins)\n")
	if len(in.Impact.Origins) == 0 {
		b.WriteString("- (none)\n")
	} else {
		writeTruncatedList(&b, len(in.Impact.Origins), maxOriginsListed, func(i int) {
			fmt.Fprintf(&b, "- %s\n", in.Impact.Origins[i])
		})
	}
	b.WriteString("\n## Affected downstream\n")
	if len(in.Impact.Items) == 0 {
		b.WriteString("- (no downstream impact)\n")
	} else {
		writeTruncatedList(&b, len(in.Impact.Items), maxAffectedListed, func(i int) {
			item := in.Impact.Items[i]
			fmt.Fprintf(&b, "- %s depth=%d score=%.4f\n", item.Path, item.Depth, item.Score)
		})
	}
	if len(in.Rollups) > 0 {
		b.WriteString("\n## Feature/module rollup\n")
		for _, r := range in.Rollups {
			fmt.Fprintf(&b, "- %s score=%.3f files=%d\n", r.Name, r.Score, len(r.Files))
		}
	}
	if len(in.Critical) > 0 {
		b.WriteString("\n## Critical fan-in files touched\n")
		for _, c := range in.Critical {
			fmt.Fprintf(&b, "- %s\n", c)
		}
	}
	b.WriteString("\n## Suggested tests\n")
	if len(in.Tests.Static) == 0 {
		b.WriteString("- (none)\n")
	} else {
		for _, t := range in.Tests.Static {
			fmt.Fprintf(&b, "- %s\n", t)
		}
		fmt.Fprintf(&b, "Command: %s\n", in.Tests.Command)
	}
	if strings.TrimSpace(in.Doctor) != "" && !strings.Contains(in.Doctor, "No unresolved") {
		b.WriteString("\n## Doctor\n")
		b.WriteString(in.Doctor)
	}
	b.WriteString("\n## Output format\n")
	b.WriteString("Sections: Resumen, Archivos cambiados, Impacto downstream, Tests recomendados, Riesgos, Próximos pasos.\n")
	b.WriteString("Keep it under 120 lines. No API keys. No filler.\n")
	return b.String()
}
