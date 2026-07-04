package authserver_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/jordih/domino/internal/authserver"
)

func TestSessionStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	store, err := authserver.NewSessionStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	flow := &authserver.FlowSession{
		ID:       "sess1",
		Provider: "claude",
		Status:   authserver.StatusPending,
		State:    "abc",
	}
	if err := store.SaveFlow(flow); err != nil {
		t.Fatal(err)
	}
	got, err := store.GetFlow("sess1")
	if err != nil {
		t.Fatal(err)
	}
	if got.State != "abc" {
		t.Fatalf("state mismatch: %q", got.State)
	}
	st := &authserver.StoredSession{
		Provider:    "claude",
		DominoToken: "dom_test",
		Tokens: authserver.ProviderTokens{
			AccessToken: "at",
			ExpiresAt:   time.Now().Add(time.Hour),
		},
	}
	if err := store.SaveStored(st); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "dom_test.json")
	if _, err := store.GetByDominoToken("dom_test"); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteDominoToken("dom_test"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GetByDominoToken("dom_test"); err == nil {
		t.Fatal("expected delete to remove session")
	}
	_ = path
}
