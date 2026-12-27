package trade_offers

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"
	"sync"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/projection"
)

const ProjectionName = "trade_offers"

// Offer is an open offer on a world's Marketplaces, with the offering
// village and player as the list shows them.
type Offer struct {
	OfferID    uuid.UUID
	WorldID    uuid.UUID
	VillageID  uuid.UUID
	Village    string
	Coordinate world.Coordinate
	TileID     int // the village's tile, for the map link
	PlayerID   uuid.UUID
	Player     string // the offerer's username

	Offered       int // resource index: 0 wood, 1 clay, 2 iron, 3 crop
	OfferedAmount int64
	Wanted        int
	WantedAmount  int64
	MerchantCount int  // the offerer's merchants held for it
	MaxHours      int  // longest transport accepted; 0 is any
	AllianceOnly  bool // for AllianceID's members only
	AllianceID    uuid.UUID
	CreatedTick   int64
}

// Ratio is what the offer asks per unit it gives, as 17_2.tpl:90-91
// shows it (wamt / gamt, one decimal).
func (o Offer) Ratio() float64 {
	if o.OfferedAmount == 0 {
		return 0
	}
	return float64(o.WantedAmount) / float64(o.OfferedAmount)
}

type villageInfo struct {
	worldID    uuid.UUID
	name       string
	coordinate world.Coordinate
	playerID   uuid.UUID
}

type worldState struct {
	size    int // tiles per axis, for distances and tile ids
	speed   int
	offers  map[uuid.UUID]*Offer
	players map[uuid.UUID]string // username by player
}

var (
	mu       sync.RWMutex
	worlds   = make(map[uuid.UUID]*worldState)
	villages = make(map[uuid.UUID]villageInfo) // by village, across worlds
)

type projector struct{}

func NewProjector() *cqrs.EventGroupProcessor {
	p := &projector{}
	return cqrs.NewEventGroupProcessor(
		cqrs.OnEvent(p.onWorldCreated),
		cqrs.OnEvent(p.onPlayerJoinedWorld),
		cqrs.OnEvent(p.onVillageCreated),
		cqrs.OnEvent(p.onVillageRenamed),
		cqrs.OnEvent(p.onTradeOfferCreated),
		cqrs.OnEvent(p.onTradeOfferAccepted),
		cqrs.OnEvent(p.onTradeOfferCancelled),
		cqrs.OnEvent(p.onWorldEnded),
	)
}

func NewProjection() projection.Definition {
	processor := NewProjector()
	return projection.Definition{
		Name:       ProjectionName,
		Handler:    processor,
		EventTypes: processor.StreamFilter(),
		Reset:      Reset,
	}
}

func Reset(context.Context) error {
	mu.Lock()
	defer mu.Unlock()
	worlds = make(map[uuid.UUID]*worldState)
	villages = make(map[uuid.UUID]villageInfo)
	return nil
}

// worldOf returns the world's state, making it when an event of the
// world arrives before (or without) WorldCreated. Call with mu held.
func worldOf(worldID uuid.UUID) *worldState {
	w, ok := worlds[worldID]
	if !ok {
		w = &worldState{speed: 1, offers: make(map[uuid.UUID]*Offer), players: make(map[uuid.UUID]string)}
		worlds[worldID] = w
	}
	return w
}

func (p *projector) onWorldCreated(_ context.Context, event *events.WorldCreated) error {
	mu.Lock()
	defer mu.Unlock()
	w := worldOf(event.WorldID)
	w.size = 2*event.MapSize + 1
	w.speed = max(event.SpeedMultiplier, 1)
	return nil
}

func (p *projector) onPlayerJoinedWorld(_ context.Context, event *events.PlayerJoinedWorld) error {
	mu.Lock()
	defer mu.Unlock()
	w := worldOf(event.WorldID)
	w.players[event.PlayerID] = event.Username
	for _, o := range w.offers {
		if o.PlayerID == event.PlayerID {
			o.Player = event.Username
		}
	}
	return nil
}

func (p *projector) onVillageCreated(_ context.Context, event *events.VillageCreated) error {
	mu.Lock()
	defer mu.Unlock()
	worldOf(event.WorldID)
	villages[event.VillageID] = villageInfo{worldID: event.WorldID, name: event.Name, coordinate: event.Coordinate, playerID: event.PlayerID}
	return nil
}

func (p *projector) onTradeOfferCreated(_ context.Context, event *events.TradeOfferCreated) error {
	mu.Lock()
	defer mu.Unlock()
	w := worldOf(event.WorldID)
	offered, offeredAmount := support.SingleResource(event.Offering)
	wanted, wantedAmount := support.SingleResource(event.Seeking)
	o := &Offer{
		OfferID:       event.OfferID,
		WorldID:       event.WorldID,
		VillageID:     event.VillageID,
		PlayerID:      event.PlayerID,
		Offered:       offered,
		OfferedAmount: offeredAmount,
		Wanted:        wanted,
		WantedAmount:  wantedAmount,
		MerchantCount: event.MerchantCount,
		MaxHours:      event.MaxHours,
		AllianceOnly:  event.AllianceOnly,
		AllianceID:    event.AllianceID,
		CreatedTick:   event.Tick,
	}
	if v, ok := villages[event.VillageID]; ok {
		o.Village = v.name
		o.Coordinate = v.coordinate
		if o.PlayerID == uuid.Nil {
			o.PlayerID = v.playerID
		}
		if w.size > 0 {
			o.TileID = world.NewWorld(w.size).Id(v.coordinate)
		}
	}
	o.Player = w.players[o.PlayerID]
	w.offers[event.OfferID] = o
	return nil
}

func (p *projector) onTradeOfferAccepted(_ context.Context, event *events.TradeOfferAccepted) error {
	mu.Lock()
	defer mu.Unlock()
	delete(worldOf(event.WorldID).offers, event.OfferID)
	return nil
}

func (p *projector) onTradeOfferCancelled(_ context.Context, event *events.TradeOfferCancelled) error {
	mu.Lock()
	defer mu.Unlock()
	delete(worldOf(event.WorldID).offers, event.OfferID)
	return nil
}

func (p *projector) onWorldEnded(_ context.Context, event *events.WorldEnded) error {
	mu.Lock()
	defer mu.Unlock()
	delete(worlds, event.WorldID)
	for id, v := range villages {
		if v.worldID == event.WorldID {
			delete(villages, id)
		}
	}
	return nil
}

func (p *projector) onVillageRenamed(_ context.Context, event *events.VillageRenamed) error {
	mu.Lock()
	defer mu.Unlock()
	if v, ok := villages[event.VillageID]; ok {
		v.name = event.NewName
		villages[event.VillageID] = v
	}
	return nil
}
