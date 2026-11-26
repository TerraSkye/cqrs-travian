package events

import (
	"fmt"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*UserAccountVerified)(nil)

func init() {
	cqrs.RegisterEvent(&UserAccountVerified{})
}

type UserAccountVerified struct {
	WorldID  uuid.UUID
	Username string
}

func (e UserAccountVerified) EventType() string {
	return "UserAccountVerified"
}

func (e UserAccountVerified) AggregateID() string {
	return fmt.Sprintf("%s-%s", e.WorldID.String(), e.Username)
}
