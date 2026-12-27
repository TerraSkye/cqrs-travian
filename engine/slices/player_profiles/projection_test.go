package player_profiles

import (
	"testing"
	"time"

	"cqrs-travian/engine/events"

	"github.com/google/uuid"
)

func TestTheProfileAsSaved(t *testing.T) {
	if err := Reset(t.Context()); err != nil {
		t.Fatal(err)
	}
	player, world := uuid.New(), uuid.New()
	if err := NewProjector().Handle(t.Context(), &events.PlayerProfileChanged{WorldID: world, PlayerID: player, BirthYear: 1990, BirthMonth: 12, BirthDay: 25, Location: "Here"}); err != nil {
		t.Fatal(err)
	}
	p := profiles[player]
	if p.Location != "Here" {
		t.Errorf("profile %+v", p)
	}
	// The day before the birthday, and on it.
	if age, ok := p.Age(time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)); !ok || age != 35 {
		t.Errorf("age %d", age)
	}
	if age, _ := p.Age(time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)); age != 36 {
		t.Errorf("age on the day %d", age)
	}
	if _, ok := (Profile{}).Age(time.Now()); ok {
		t.Errorf("an age without a birthday")
	}
	_ = NewProjector().Handle(t.Context(), &events.WorldEnded{WorldID: world})
	if _, ok := profiles[player]; ok {
		t.Errorf("kept after the world ended")
	}
}
