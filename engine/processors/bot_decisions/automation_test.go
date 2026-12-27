package bot_decisions

import (
	"context"
	"testing"

	"cqrs-travian/engine/bots"
	"cqrs-travian/engine/economy"
	"cqrs-travian/engine/slices/bot_players"
	"cqrs-travian/engine/slices/queue_building"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

type bus struct{ sent []cqrs.Command }

func (b *bus) Dispatch(_ context.Context, cmd cqrs.Command) (cqrs.AppendResult, error) {
	b.sent = append(b.sent, cmd)
	return cqrs.AppendResult{}, nil
}

// The bot queues what its profile wishes, as the player it is, and
// leaves a village alone that is no longer its own.
func TestTheBotQueuesItsWish(t *testing.T) {
	player, village := uuid.New(), uuid.New()
	v := &village_overview.Village{VillageID: village, PlayerID: player, Village: economy.Village{Exists: true, Tribe: support.Gual, Speed: 1, Balance: economy.StartingResources}}
	for i, bt := range support.ResourceFieldLayout(3) {
		v.Slots[i+1] = economy.Slot{Type: bt}
	}
	v.Slots[support.MainBuildingSlot] = economy.Slot{Type: support.MainBuilding, Level: 1}
	b := &bus{}
	p := &processor{bus: b, getVillage: func(context.Context, village_overview.Query) (*village_overview.ReadModel, error) {
		return &village_overview.ReadModel{Data: v}, nil
	}}
	todo := infra.Todo[bot_players.Village]{Item: bot_players.Village{VillageID: village, PlayerID: player, Profile: bots.ProfileBuilder}}
	if err := p.execute(t.Context(), todo); err != nil {
		t.Fatal(err)
	}
	want, _ := bots.Builder(v)
	if len(b.sent) != 1 {
		t.Fatalf("sent %v", b.sent)
	}
	cmd := b.sent[0].(queue_building.Command)
	if cmd.PlayerID != player || cmd.VillageID != village || cmd.Slot != want.Slot || cmd.BuildingType != want.Type {
		t.Errorf("command %+v, want %+v", cmd, want)
	}

	todo.Item.PlayerID = uuid.New() // the village was conquered
	if err := p.execute(t.Context(), todo); err != nil || len(b.sent) != 1 {
		t.Errorf("played a lost village: %v %v", b.sent, err)
	}
}
