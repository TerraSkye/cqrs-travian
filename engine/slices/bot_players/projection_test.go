package bot_players

import (
	"context"
	"testing"
	"time"

	"cqrs-travian/engine/bots"
	"cqrs-travian/engine/events"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
)

func TestBotVillagesAreDueWhileTheirQueueIsEmpty(t *testing.T) {
	list := NewTodoList()
	handler := NewProjection(list).Handler
	feed := func(evts ...cqrs.Event) {
		t.Helper()
		for _, e := range evts {
			if err := handler.Handle(t.Context(), e); err != nil {
				t.Fatal(err)
			}
		}
	}
	w, bot, human, home, outpost, other := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	var tick int64
	claim := func() []Village {
		// Let the bots' reaction time pass.
		tick += bots.MaxReaction
		feed(&events.Tick{WorldID: w, TickCount: tick})
		var out []Village
		todos, _ := list.Claim(context.Background(), automation.ClaimRequest{MaxPerKey: 10, Lease: time.Nanosecond})
		for _, td := range todos {
			out = append(out, td.Item)
		}
		time.Sleep(time.Millisecond) // let the lease run out
		return out
	}
	feed(&events.WorldCreated{WorldID: w, SpeedMultiplier: 1})
	// The account joins before it is enlisted; a human's village never
	// shows.
	feed(
		&events.PlayerJoinedWorld{WorldID: w, PlayerID: bot, VillageID: home, Username: "Bot 1"},
		&events.VillageCreated{WorldID: w, VillageID: home, PlayerID: bot},
		&events.PlayerJoinedWorld{WorldID: w, PlayerID: human, VillageID: other, Username: "Ann"},
		&events.VillageCreated{WorldID: w, VillageID: other, PlayerID: human},
	)
	if got := claim(); len(got) != 0 {
		t.Fatalf("due before enlisting: %+v", got)
	}
	feed(&events.BotEnlisted{WorldID: w, Username: "Bot 1", Profile: "builder"})
	if got := claim(); len(got) != 1 || got[0].VillageID != home || got[0].Profile != "builder" {
		t.Fatalf("after enlisting: %+v", got)
	}
	// A job in the queue takes it off; done, it is due again.
	feed(&events.BuildingQueued{WorldID: w, VillageID: home, QueueID: uuid.New()})
	if got := claim(); len(got) != 0 {
		t.Errorf("due while building: %+v", got)
	}
	feed(&events.BuildingCompleted{WorldID: w, VillageID: home, QueueID: uuid.New()})
	if got := claim(); len(got) != 1 {
		t.Errorf("not due after the job: %+v", got)
	}
	// A new village of the bot joins the list; a conquered one leaves it.
	feed(&events.VillageCreated{WorldID: w, VillageID: outpost, PlayerID: bot})
	if got := claim(); len(got) != 2 {
		t.Errorf("with the outpost: %+v", got)
	}
	feed(&events.VillageConquered{WorldID: w, VillageID: outpost, NewOwnerID: human})
	if got := claim(); len(got) != 1 {
		t.Errorf("after losing the outpost: %+v", got)
	}
	feed(&events.WorldEnded{WorldID: w})
	if got := claim(); len(got) != 0 {
		t.Errorf("after the world ended: %+v", got)
	}
}

func TestBotsTakeTheirTimeInGameTime(t *testing.T) {
	list := NewTodoList()
	handler := NewProjection(list).Handler
	w, bot, home := uuid.New(), uuid.New(), uuid.New()
	feed := func(evts ...cqrs.Event) {
		t.Helper()
		for _, e := range evts {
			if err := handler.Handle(t.Context(), e); err != nil {
				t.Fatal(err)
			}
		}
	}
	due := func() bool {
		todos, _ := list.Claim(context.Background(), automation.ClaimRequest{MaxPerKey: 10, Lease: time.Nanosecond})
		time.Sleep(time.Millisecond)
		return len(todos) == 1
	}
	feed(
		&events.WorldCreated{WorldID: w, SpeedMultiplier: 10},
		&events.Tick{WorldID: w, TickCount: 1000},
		&events.BotEnlisted{WorldID: w, Username: "Bot 1", Profile: "builder"},
		&events.PlayerJoinedWorld{WorldID: w, PlayerID: bot, VillageID: home, Username: "Bot 1"},
		&events.VillageCreated{WorldID: w, VillageID: home, PlayerID: bot},
	)
	next := list.Items()[0].NextTick
	if want := 1000 + bots.ReactionTicks(home, 1000, 10); next != want {
		t.Fatalf("NextTick = %d, want %d", next, want)
	}
	if next > 1000+bots.MaxReaction/10 {
		t.Errorf("NextTick %d not scaled by the speed", next)
	}
	feed(&events.Tick{WorldID: w, TickCount: next - 1})
	if due() {
		t.Error("due before its reaction time")
	}
	feed(&events.Tick{WorldID: w, TickCount: next})
	if !due() {
		t.Error("not due at its reaction time")
	}
	// After a finished job it waits again, from the tick it finished.
	feed(
		&events.BuildingQueued{WorldID: w, VillageID: home},
		&events.Tick{WorldID: w, TickCount: 5000},
		&events.BuildingCompleted{WorldID: w, VillageID: home},
	)
	if due() {
		t.Error("due right after its job finished")
	}
	if got, want := list.Items()[0].NextTick, 5000+bots.ReactionTicks(home, 5000, 10); got != want {
		t.Errorf("NextTick after the job = %d, want %d", got, want)
	}
}
