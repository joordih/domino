package confidence_test

import (
	"testing"

	"github.com/jordih/domino/internal/engine/confidence"
	"github.com/jordih/domino/internal/engine/kind"
)

func TestComputeStaticResolved(t *testing.T) {
	score, ev := confidence.Compute(kind.Static, confidence.Resolution{Resolved: true}, nil)
	if score != 1.0 {
		t.Fatalf("expected 1.0, got %f", score)
	}
	if len(ev) == 0 {
		t.Fatal("expected evidence tags")
	}
}

func TestComputeDynamicComputed(t *testing.T) {
	score, _ := confidence.Compute(kind.DynamicComputed, confidence.Resolution{Unresolved: true}, nil)
	if score >= 0.15 || score <= 0.05 {
		t.Fatalf("expected low score for computed dynamic, got %f", score)
	}
}

func TestNoHardcodedMagic(t *testing.T) {
	static := confidence.Base(kind.Static)
	dynamic := confidence.Base(kind.DynamicLiteral)
	if static <= dynamic {
		t.Fatal("static base should exceed dynamic literal base")
	}
}
