package events

import (
	"cqrs-travian/engine/support"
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
	Quadrant support.Quadrant
}

func (e UserAccountCreated) EventType() string {
	return cqrs.TypeName(e)
}

func (e UserAccountCreated) AggregateID() string {
	return fmt.Sprintf("%s-%s", e.WorldID.String(), e.Username)
}
