package events

import (
	"fmt"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*UserAccountVerificationTokenCreated)(nil)

func init() {
	cqrs.RegisterEvent(&UserAccountVerificationTokenCreated{})
}

type UserAccountVerificationTokenCreated struct {
	WorldID  uuid.UUID
	Username string
	Email    string
	Token    string
}

func (e UserAccountVerificationTokenCreated) EventType() string {
	return "UserAccountVerificationTokenCreated"
}

func (e UserAccountVerificationTokenCreated) AggregateID() string {
	return fmt.Sprintf("%s-%s", e.WorldID.String(), e.Username)
}
