package gold_balance

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/infra"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/projection"
)

// ProjectionName names the projection that keeps this read model up to date.
const ProjectionName = "gold_balance"

// Entry is one line of the player's gold statement (a2b2.php: the record
// with the old and the new balance).
type Entry struct {
	Tick        int64
	Description string
	Amount      int // positive for a purchase, negative for a spend
	Balance     int // after this entry
	VillageID   uuid.UUID
}

// Account is a player's gold.
type Account struct {
	WorldID   uuid.UUID
	PlayerID  uuid.UUID
	Gold      int // held now
	Purchased int // ever credited
	Spent     int // ever debited
	Entries   []Entry
}

var (
	mu       sync.RWMutex
	accounts = make(map[uuid.UUID]*Account)
)

type projector struct{}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.onGoldPurchased),
		cqrs.OnEvent(p.onGoldSpent),
		cqrs.OnEvent(p.onWorldEnded),
	)
}

// NewProjection describes the projection for the runner, with the Reset
// the dashboard's rebuild needs.
func NewProjection() projection.Definition {
	processor := NewProjector()
	return projection.Definition{Name: ProjectionName, Handler: processor, EventTypes: processor.StreamFilter(), Reset: Reset}
}

// Reset empties the read model so the projection can be rebuilt from the log.
func Reset(context.Context) error {
	mu.Lock()
	defer mu.Unlock()
	accounts = make(map[uuid.UUID]*Account)
	return nil
}

// account finds or opens the player's account; the caller holds mu.
func account(worldID, playerID uuid.UUID) *Account {
	a, ok := accounts[playerID]
	if !ok {
		a = &Account{WorldID: worldID, PlayerID: playerID}
		accounts[playerID] = a
	}
	return a
}

func (p *projector) onGoldPurchased(_ context.Context, event *events.GoldPurchased) error {
	mu.Lock()
	defer mu.Unlock()
	a := account(event.WorldID, event.PlayerID)
	a.Gold += event.Amount
	a.Purchased += event.Amount
	description := event.Package
	if description == "" {
		description = "Gold purchased"
	}
	a.Entries = append(a.Entries, Entry{Tick: event.Tick, Description: description, Amount: event.Amount, Balance: a.Gold})
	return nil
}

func (p *projector) onGoldSpent(_ context.Context, event *events.GoldSpent) error {
	mu.Lock()
	defer mu.Unlock()
	a := account(event.WorldID, event.PlayerID)
	a.Gold -= event.Amount
	a.Spent += event.Amount
	a.Entries = append(a.Entries, Entry{Tick: event.Tick, Description: event.Purpose, Amount: -event.Amount, Balance: a.Gold, VillageID: event.VillageID})
	return nil
}

func (p *projector) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	mu.Lock()
	defer mu.Unlock()
	for id, a := range accounts {
		if a.WorldID == event.WorldID {
			delete(accounts, id)
		}
	}
	return nil
}

// Query asks for a player's gold.
type Query struct {
	PlayerID uuid.UUID
}

func (q Query) ID() []byte { return []byte(q.PlayerID.String()) }

// ReadModel is a copy of the player's account at the time of the query. A
// player who never touched gold has an empty account, not an error.
type ReadModel struct {
	Data Account
}

func HandleQuery(ctx context.Context, query Query) (*ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}
	mu.RLock()
	defer mu.RUnlock()
	a, ok := accounts[query.PlayerID]
	if !ok {
		return &ReadModel{Data: Account{PlayerID: query.PlayerID}}, nil
	}
	copied := *a
	copied.Entries = append([]Entry(nil), a.Entries...)
	return &ReadModel{Data: copied}, nil
}
