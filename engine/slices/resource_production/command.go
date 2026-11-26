package resource_production

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"errors"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var ErrVillageNotFound = errors.New("village not found")

var _ cqrs.Command = (*Command)(nil)

// Command instructs the village aggregate to record what it produced from
// FromTick to ToTick at Rate, the hourly production the automation reads
// from the village's fields (net of what the population eats). The amount
// is paid out in whole units; the rest is carried to the next command.
type Command struct {
	WorldID   uuid.UUID
	VillageID uuid.UUID
	Rate      support.Resources // per hour
	FromTick  int64             // the tick the village last produced for
	ToTick    int64             // the tick to produce through
}

func (c Command) CommandType() string { return "resource_production.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type state struct {
	villageExists    bool
	lastProducedTick int64
	carry            support.Resources // resource-seconds earned but not paid
}

func initialState() state { return state{} }

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true

	case *events.ResourcesProduced:
		if event.TickCount > s.lastProducedTick {
			s.lastProducedTick = event.TickCount
			s.carry = event.Carry
		}
	}
	return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}

	// Idempotent: already produced through this tick or a later one.
	if cmd.ToTick <= s.lastProducedTick {
		return nil, nil
	}
	from := max(cmd.FromTick, s.lastProducedTick)
	elapsed := cmd.ToTick - from
	if elapsed <= 0 {
		return nil, nil
	}

	amount, carry := payout(s.carry, cmd.Rate, elapsed)
	if amount == (support.Resources{}) && carry == s.carry {
		return nil, nil
	}

	return []cqrs.Event{
		&events.ResourcesProduced{
			WorldID:   cmd.WorldID,
			VillageID: cmd.VillageID,
			Amount:    amount,
			Carry:     carry,
			TickCount: cmd.ToTick,
		},
	}, nil
}

// payout turns an hourly rate over elapsed ticks, plus what was carried,
// into whole units and a new carry. A negative rate (a village eating
// more crop than it grows) pays out negative units, rounding down, so the
// carry always stays within one unit.
func payout(carry, rate support.Resources, elapsed int64) (amount, left support.Resources) {
	for i := range rate {
		total := carry[i] + rate[i]*elapsed*support.SecondsPerTick
		amount[i] = floorDiv(total, support.SecondsPerHour)
		left[i] = total - amount[i]*support.SecondsPerHour
	}
	return amount, left
}

func floorDiv(a, b int64) int64 {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(
		eventStore,
		initialState,
		evolve,
		decide,
		cqrs.WithStreamState(cqrs.StreamExists{}),
	)
}
