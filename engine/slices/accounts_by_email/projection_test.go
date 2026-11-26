package accounts_by_email

import (
	"cqrs-travian/engine/events"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func TestAccountsAreFoundByEmailCaseInsensitively(t *testing.T) {
	if err := Reset(t.Context()); err != nil {
		t.Fatal(err)
	}
	handler := NewProjector()
	world := uuid.New()
	for _, e := range []cqrs.Event{
		&events.UserAccountCreated{WorldID: world, Username: "ann", Email: "Ann@Example.com"},
		&events.UserAccountVerified{WorldID: world, Username: "ann"},
	} {
		if err := handler.Handle(t.Context(), e); err != nil {
			t.Fatal(err)
		}
	}
	found, err := HandleFindAccountByEmailQuery(t.Context(), FindAccountByEmailQuery{WorldID: world, Email: "ann@example.com"})
	if err != nil || !found.Found || found.Username != "ann" || !found.Verified {
		t.Fatalf("found = %+v, %v", found, err)
	}
	if other, _ := HandleFindAccountByEmailQuery(t.Context(), FindAccountByEmailQuery{WorldID: uuid.New(), Email: "ann@example.com"}); other.Found {
		t.Error("found in another world")
	}
	if err := handler.Handle(t.Context(), &events.WorldEnded{WorldID: world}); err != nil {
		t.Fatal(err)
	}
	if gone, _ := HandleFindAccountByEmailQuery(t.Context(), FindAccountByEmailQuery{WorldID: world, Email: "ann@example.com"}); gone.Found {
		t.Error("still found after the world ended")
	}
}
