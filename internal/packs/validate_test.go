package packs_test

import (
	"testing"

	"github.com/jordih/domino/internal/packs"
)

func TestValidateEmbeddedPacks(t *testing.T) {
	l, err := packs.NewLoader()
	if err != nil {
		t.Fatal(err)
	}
	issues := l.ValidateAll()
	if len(issues) > 0 {
		t.Fatalf("pack validation failed: %v", issues)
	}
}

func TestAllPacksHaveFixtures(t *testing.T) {
	l, err := packs.NewLoader()
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, p := range l.All() {
		names[p.Name] = true
	}
	for _, want := range []string{"typescript", "javascript", "go", "python", "java", "lua"} {
		if !names[want] {
			t.Errorf("missing pack %s", want)
		}
	}
}
