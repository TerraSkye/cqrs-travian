package events

import (
	"cqrs-travian/engine/support"
	"cqrs-travian/world"
	"fmt"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*UserAccountCreated)(nil)

func init() {
	cqrs.RegisterEvent(&UserAccountCreated{})
}

type UserAccountCreated struct {
	WorldID  uuid.UUID
	Username string
	Email    string
	Password string
	Tribe    support.Tribe
	Quadrant world.Quadrant
}

func (e UserAccountCreated) EventType() string {
	return "UserAccountCreated"
}

func (e UserAccountCreated) AggregateID() string {
	return fmt.Sprintf("%s-%s", e.WorldID.String(), e.Username)
}
