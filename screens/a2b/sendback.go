package a2b

import (
	"context"
	"cqrs-travian/engine/slices/send_back_reinforcement"
	"cqrs-travian/engine/slices/send_troops"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/slices/world_map"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"

	"github.com/google/uuid"
)

// missionSendBack is the send-back form's c (sendback.tpl:149,
// Units::procUnits case 8).
const missionSendBack = 8

// sendBackData is the send-back page (Templates/a2b/sendback.tpl): the
// stationed party, the village it goes home to and the walk.
type sendBackData struct {
	Key           uuid.UUID // the party's movement (the legacy ckey)
	HostVillageID uuid.UUID
	Home          *world_map.TileReadModel // where the party goes
	HomePlayerID  uuid.UUID
	Tribe         support.Tribe // the party's
	Troops        support.Troops
	Counts        [11]int64 // prefilled: what is posted back, else the whole party
	Distance      float64
	Tournament    int // the home village's Tournament Square
	Seconds       int // the whole party's walk home
}

// sendBackOf finds the stationed party key in the active village: as the
// host's guests (a2b.php?w=, enforce vref is the village) or as the
// village's own troops elsewhere (?r=, enforce from is the village).
// It returns nil when the village has no such party.
func sendBackOf(ctx context.Context, v *village_overview.Village, key uuid.UUID,
	getVillage func(context.Context, village_overview.Query) (*village_overview.ReadModel, error),
	getTile func(context.Context, world_map.TileQuery) (*world_map.TileReadModel, error),
) (*sendBackData, error) {
	var (
		host, home uuid.UUID
		troops     support.Troops
	)
	for _, r := range v.Reinforcements {
		if r.MovementID == key {
			host, home, troops = v.VillageID, r.FromVillageID, r.Troops
		}
	}
	if host == uuid.Nil {
		for _, p := range v.Abroad {
			if p.MovementID == key {
				host, home, troops = p.ToVillageID, v.VillageID, p.Troops
			}
		}
	}
	if host == uuid.Nil {
		return nil, nil
	}
	homeVillage, err := getVillage(ctx, village_overview.Query{VillageID: home})
	if err != nil {
		return nil, err
	}
	hostVillage, err := getVillage(ctx, village_overview.Query{VillageID: host})
	if err != nil {
		return nil, err
	}
	hv := homeVillage.Data
	tile, err := getTile(ctx, world_map.TileQuery{WorldID: hv.WorldID, X: hv.Coordinate.X(), Y: hv.Coordinate.Y()})
	if err != nil {
		return nil, err
	}
	d := &sendBackData{
		Key:           key,
		HostVillageID: host,
		Home:          tile,
		HomePlayerID:  hv.PlayerID,
		Tribe:         hv.Tribe,
		Troops:        troops,
		Distance:      world.Distance(hostVillage.Data.Coordinate, hv.Coordinate, tile.Size),
		Tournament:    hv.TypeLevel(support.TournamentSquare),
	}
	for i, tt := range tribeUnits(d.Tribe) {
		d.Counts[i+1] = troops[tt]
	}
	seconds := send_troops.TravelSeconds(d.Distance, support.SlowestSpeed(troops), d.Tournament)
	d.Seconds = support.SecondsOf(support.TicksFor(seconds, v.Speed))
	return d, nil
}

// command is the send-back the page's submit asks for.
func (d *sendBackData) command(v *village_overview.Village, troops support.Troops) send_back_reinforcement.Command {
	return send_back_reinforcement.Command{
		WorldID:              v.WorldID,
		VillageID:            d.HostVillageID,
		MovementID:           d.Key,
		PlayerID:             v.PlayerID,
		Troops:               troops,
		Distance:             d.Distance,
		HomeTournamentSquare: d.Tournament,
		CurrentTick:          v.CurrentTick,
	}
}
