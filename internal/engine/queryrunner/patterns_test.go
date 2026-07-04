package queryrunner_test

import (
	"testing"

	"github.com/jordih/domino/internal/engine/queryrunner"
	"github.com/jordih/domino/internal/packs"
)

func TestLuaPackPatterns(t *testing.T) {
	l, err := packs.NewLoader()
	if err != nil {
		t.Fatal(err)
	}
	p, ok := l.Get("lua")
	if !ok {
		t.Fatal("lua pack missing")
	}
	src := []byte(`local m = require("lib.helper")
dofile("init.lua")`)
	out := queryrunner.RunPatterns(src, p.Patterns)
	if len(out.Imports) < 2 {
		t.Fatalf("expected 2 imports from lua pack patterns, got %d", len(out.Imports))
	}
}
