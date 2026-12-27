package village_overview

import (
	"context"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"cqrs-travian/world"
	"errors"
	"maps"

	"github.com/google/uuid"
)

// ErrVillageNotFound is returned for a village the read model does not know.
var ErrVillageNotFound = errors.New("village not found")

// Query asks for one village.
type Query struct {
	VillageID uuid.UUID
}

func (q Query) ID() []byte { return []byte(q.VillageID.String()) }

// ReadModel is a copy of the village at the time of the query, its stock
// (Resources) settled up to CurrentTick with the player's Plus bonus.
type ReadModel struct {
	Data *Village
}

func HandleQuery(ctx context.Context, query Query) (*ReadModel, error) {
	if err := infra.WaitForProjection(ctx, ProjectionName); err != nil {
		return nil, err
	}

	mu.RLock()
	defer mu.RUnlock()
	v, ok := villages[query.VillageID]
	if !ok {
		return nil, ErrVillageNotFound
	}
	copied := *v
	copied.Queue = append([]QueueItem(nil), v.Queue...)
	copied.Troops = maps.Clone(v.Troops)
	copied.Guests = maps.Clone(v.Guests)
	copied.Bonus = bonusAt(v.PlayerID, v.CurrentTick)
	copied.Plus = plusAt(v.PlayerID, v.CurrentTick)
	copied.Resources = copied.Stock(copied.CurrentTick)
	copied.TileID = tileID(v.WorldID, v.Coordinate)
	copied.TroopsOut = describeMovements(v.WorldID, v.TroopsOut)
	copied.TroopsIncoming = describeMovements(v.WorldID, v.TroopsIncoming)
	copied.Reinforcements = describeReinforcements(v.WorldID, v.Reinforcements)
	copied.Abroad = describeAbroad(v.WorldID, v.Abroad)
	return &ReadModel{Data: &copied}, nil
}

// tileID is the map tile id of coord in the world, for karte links; 0
// without the world's geometry.
func tileID(worldID uuid.UUID, coord world.Coordinate) int {
	w, ok := worlds[worldID]
	if !ok {
		return 0
	}
	c, err := w.GetCoordinate(coord.X(), coord.Y())
	if err != nil {
		return 0
	}
	return w.Id(c)
}

// describeMovements copies the movements with the villages at both ends
// named, as the Rally Point shows them; an oasis target is "Unoccupied
// oasis". The read lock is held by the caller.
func describeMovements(worldID uuid.UUID, list []TroopMovement) []TroopMovement {
	out := make([]TroopMovement, len(list))
	for i, m := range list {
		m.Troops = maps.Clone(m.Troops)
		if from, ok := villages[m.FromVillageID]; ok {
			m.FromPlayerID, m.FromTribe, m.FromName, m.FromCoordinate = from.PlayerID, from.Tribe, from.Name, from.Coordinate
		}
		switch to, ok := villages[m.ToVillageID]; {
		case m.TargetIsOasis:
			m.ToName = support.OasisName
		case ok:
			m.ToName, m.ToCoordinate = to.Name, to.Coordinate
		}
		m.FromTileID = tileID(worldID, m.FromCoordinate)
		m.ToTileID = tileID(worldID, m.ToCoordinate)
		out[i] = m
	}
	return out
}

func describeReinforcements(worldID uuid.UUID, list []Reinforcement) []Reinforcement {
	out := make([]Reinforcement, len(list))
	for i, r := range list {
		r.Troops = maps.Clone(r.Troops)
		if from, ok := villages[r.FromVillageID]; ok {
			r.FromName, r.FromTribe, r.FromTileID = from.Name, from.Tribe, tileID(worldID, from.Coordinate)
		}
		out[i] = r
	}
	return out
}

func describeAbroad(worldID uuid.UUID, list []StationedParty) []StationedParty {
	out := make([]StationedParty, len(list))
	for i, p := range list {
		p.Troops = maps.Clone(p.Troops)
		if to, ok := villages[p.ToVillageID]; ok {
			p.ToName, p.ToTileID = to.Name, tileID(worldID, to.Coordinate)
		}
		out[i] = p
	}
	return out
}
