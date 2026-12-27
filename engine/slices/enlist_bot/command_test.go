package enlist_bot

import (
	"errors"
	"testing"

	"cqrs-travian/engine/bots"
	"cqrs-travian/engine/events"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

func TestEnlistingABot(t *testing.T) {
	w := uuid.New()
	s := evolve(initialState(), &cqrs.Envelope{Event: &events.UserAccountCreated{WorldID: w, Username: "Bot 1"}})
	if _, err := decide(s, Command{WorldID: w, Username: "Nobody", Profile: bots.ProfileBuilder}); !errors.Is(err, ErrNoAccount) {
		t.Errorf("no account: %v", err)
	}
	if _, err := decide(s, Command{WorldID: w, Username: "Bot 1", Profile: "pacifist"}); !errors.Is(err, ErrUnknownProfile) {
		t.Errorf("profile: %v", err)
	}
	evts, err := decide(s, Command{WorldID: w, Username: "Bot 1", Profile: bots.ProfileBuilder})
	if err != nil || evts[0].(*events.BotEnlisted).Profile != "builder" {
		t.Fatalf("%v %v", evts, err)
	}
	s = evolve(s, &cqrs.Envelope{Event: evts[0]})
	if _, err := decide(s, Command{WorldID: w, Username: "Bot 1", Profile: bots.ProfileBuilder}); !errors.Is(err, ErrAlreadyABot) {
		t.Errorf("twice: %v", err)
	}
}
