package events

import (
	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*BotEnlisted)(nil)

func init() {
	cqrs.RegisterEvent(&BotEnlisted{})
}

// BotEnlisted records that the account Username of the world is played
// by a bot with Profile (bots.Profile): the bot_decisions processor plays
// it with the commands a human sends.
type BotEnlisted struct {
	WorldID  uuid.UUID
	Username string
	Profile  string
}

func (e BotEnlisted) EventType() string {
	return "BotEnlisted"
}

func (e BotEnlisted) AggregateID() string {
	return e.WorldID.String()
}
