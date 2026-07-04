package confidence

import (
	"math"

	"github.com/jordih/domino/internal/engine/kind"
)

const (
	SCIPConfirm     = 0.98
	CoverageBonus   = 0.15
	MaxWithCoverage = 0.95
)

func Base(k kind.Import) float64 {
	switch k {
	case kind.Static:
		return 1.0
	case kind.DynamicLiteral:
		return 0.8
	case kind.DynamicComputed:
		return 0.25
	case kind.Fallback:
		return 0.3
	default:
		return 0.3
	}
}

type Resolution struct {
	Resolved   bool
	External   bool
	Ambiguous  bool
	Unresolved bool
}

func ResolutionFactor(r Resolution) float64 {
	if r.External {
		return 1.0
	}
	if r.Unresolved {
		return 0.4
	}
	if r.Ambiguous {
		return 0.7
	}
	if r.Resolved {
		return 1.0
	}
	return 0.4
}

func Compute(k kind.Import, res Resolution, evidence []string) (float64, []string) {
	base := Base(k)
	factor := ResolutionFactor(res)
	score := base * factor
	out := append([]string{}, evidence...)
	out = append(out, evidenceTag(k, res)...)
	if hasSCIP(out) {
		score = SCIPConfirm
		out = append(out, "scip:confirmed")
	}
	if hasCoverage(out) {
		score = math.Min(score+CoverageBonus, MaxWithCoverage)
	}
	return round(score, 4), out
}

func FallbackConfidence() float64 {
	return Base(kind.Fallback) * ResolutionFactor(Resolution{Unresolved: true})
}

func hasSCIP(evidence []string) bool {
	for _, e := range evidence {
		if e == "scip:confirmed" || e == "scip:reference" {
			return true
		}
	}
	return false
}

func hasCoverage(evidence []string) bool {
	for _, e := range evidence {
		if len(e) >= 9 && e[:9] == "coverage:" {
			return true
		}
	}
	return false
}

func evidenceTag(k kind.Import, res Resolution) []string {
	var tags []string
	switch k {
	case kind.Static:
		tags = append(tags, "treesitter:import.static")
	case kind.DynamicLiteral:
		tags = append(tags, "treesitter:import.dynamic")
	case kind.DynamicComputed:
		tags = append(tags, "treesitter:import.dynamic.computed")
	case kind.Fallback:
		tags = append(tags, "fallback:universal")
	}
	if res.Resolved {
		tags = append(tags, "resolved:file")
	}
	if res.Ambiguous {
		tags = append(tags, "resolved:probe_ambiguous")
	}
	if res.Unresolved {
		tags = append(tags, "resolved:unresolved")
	}
	if res.External {
		tags = append(tags, "resolved:external")
	}
	return tags
}

func round(v float64, places int) float64 {
	p := math.Pow(10, float64(places))
	return math.Round(v*p) / p
}
