package players_due_welcome

import (
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/send_message"
	"testing"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

func TestPlayersAreDueUntilWelcomed(t *testing.T) {
	list := NewTodoList()
	handler := NewProjection(list).Handler
	world, alice, bob := uuid.New(), uuid.New(), uuid.New()
	handle := func(evts ...cqrs.Event) {
		t.Helper()
		for _, e := range evts {
			if err := handler.Handle(t.Context(), e); err != nil {
				t.Fatal(err)
			}
		}
	}
	// A zero lease lets every Claim see the whole list again.
	claim := func() []Player {
		items, _ := list.Claim(t.Context(), automation.ClaimRequest{MaxPerKey: 10})
		out := make([]Player, 0, len(items))
		for _, item := range items {
			out = append(out, item.Item)
		}
		return out
	}

	handle(
		&events.WorldCreated{WorldID: world, Name: "Travian"},
		&events.Tick{WorldID: world, TickCount: 40},
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: alice, Username: "Alice"},
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: bob, Username: "Bob"},
	)
	items := claim()
	if len(items) != 2 {
		t.Fatalf("claimed %d, want 2", len(items))
	}
	for _, p := range items {
		want := 1
		if p.PlayerID == bob {
			want = 2
		}
		if p.ServerName != "Travian" || p.Players != want || p.CurrentTick != 40 || p.WorldID != world {
			t.Errorf("item = %+v", p)
		}
	}

	// Another IGM does not count; the welcome does.
	handle(&events.IGMSent{WorldID: world, MessageID: uuid.New(), RecipientID: alice})
	if items := claim(); len(items) != 2 {
		t.Errorf("after another igm: %d items", len(items))
	}
	handle(&events.IGMSent{WorldID: world, MessageID: send_message.WelcomeMessageID(bob), RecipientID: bob})
	if items := claim(); len(items) != 1 || items[0].PlayerID != alice {
		t.Errorf("after bob's welcome: %+v", items)
	}

	handle(&events.WorldEnded{WorldID: world})
	if items := claim(); len(items) != 0 {
		t.Errorf("after the world ended: %+v", items)
	}

	// A rebuild from the log puts the pending ones back.
	if err := list.Reset(t.Context()); err != nil {
		t.Fatal(err)
	}
	handle(
		&events.WorldCreated{WorldID: world, Name: "Travian"},
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: alice, Username: "Alice"},
		&events.PlayerJoinedWorld{WorldID: world, PlayerID: bob, Username: "Bob"},
		&events.IGMSent{WorldID: world, MessageID: send_message.WelcomeMessageID(bob), RecipientID: bob},
	)
	if items := claim(); len(items) != 1 || items[0].PlayerID != alice || items[0].Players != 1 {
		t.Errorf("after rebuild: %+v", items)
	}
}
