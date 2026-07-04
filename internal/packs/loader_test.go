package packs_test

import (
	"testing"

	"github.com/jordih/domino/internal/packs"
)

func TestLoaderEmbedded(t *testing.T) {
	l, err := packs.NewLoader()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := l.ForFile("foo.ts"); !ok {
		t.Fatal("expected typescript pack for .ts")
	}
	if _, ok := l.ForFile("bar.go"); !ok {
		t.Fatal("expected go pack for .go")
	}
	if _, ok := l.Get("lua"); !ok {
		t.Fatal("expected lua pack")
	}
}
