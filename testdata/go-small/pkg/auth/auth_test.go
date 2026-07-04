package auth_test

import (
	"testing"

	"github.com/jordih/domino/testdata/go-small/pkg/auth"
)

func TestAuthenticate(t *testing.T) {
	if !auth.Authenticate("user") {
		t.Fatal("expected true")
	}
}
