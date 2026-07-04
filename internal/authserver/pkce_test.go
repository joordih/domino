package authserver_test

import (
	"testing"

	"github.com/jordih/domino/internal/authserver"
)

func TestNewPKCEChallengeMatchesVerifier(t *testing.T) {
	pkce, err := authserver.NewPKCE()
	if err != nil {
		t.Fatal(err)
	}
	if pkce.Verifier == "" || pkce.Challenge == "" || pkce.State == "" {
		t.Fatalf("empty pkce fields: %+v", pkce)
	}
	if pkce.Verifier == pkce.State {
		t.Fatalf("state should differ from verifier")
	}
	pkce2, err := authserver.NewPKCE()
	if err != nil {
		t.Fatal(err)
	}
	if pkce.Verifier == pkce2.Verifier {
		t.Fatal("expected unique verifiers")
	}
}

func TestNewDominoTokenPrefix(t *testing.T) {
	tok, err := authserver.NewDominoToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(tok) < 8 || tok[:4] != "dom_" {
		t.Fatalf("unexpected token %q", tok)
	}
}
