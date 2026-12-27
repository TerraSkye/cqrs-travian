package send_troops

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/support"
	"cqrs-travian/world"
	"errors"
	"math"

	"github.com/google/uuid"
	cqrs "github.com/terraskye/eventsourcing"
)

var (
	ErrVillageNotFound    = errors.New("village not found")
	ErrNotVillageOwner    = errors.New("player does not own this village")
	ErrNoRallyPoint       = errors.New("the village has no Rally Point")
	ErrNoTroops           = errors.New("no troops selected")
	ErrNotEnoughTroops    = errors.New("not that many troops at home")
	ErrWrongTribe         = errors.New("only the tribe's own units can be sent")
	ErrSameVillage        = errors.New("you cannot send troops to the village they are in")
	ErrInvalidMovement    = errors.New("unknown movement type")
	ErrInvalidDistance    = errors.New("distance must be positive")
	ErrMovementNotFound   = errors.New("movement not found")
	ErrOnlyScouts         = errors.New("only scouts can be sent to scout")
	ErrNoCatapults        = errors.New("no catapults to aim")
	ErrCatapultTarget     = errors.New("the Rally Point level does not allow that catapult target")
	ErrBreweryCatapults   = errors.New("catapults cannot be aimed while a Brewery stands")
	ErrTwoCatapultTargets = errors.New("two catapult targets need a Rally Point at level 20 and 20 catapults")
	ErrInvalidScoutOption = errors.New("unknown scouting option")
	ErrOasisRaidOnly      = errors.New("an unoccupied oasis can only be raided")
)

// TournamentSquareThreshold is the distance from which the Tournament
// Square speeds troops up (T3.6: 30 fields).
const TournamentSquareThreshold = 30

var _ cqrs.Command = (*Command)(nil)

// Command sends Troops to TargetVillageID at Target, Distance fields away,
// as MovementType attack, raid, reinforce or spy. CatapultTarget is the
// building catapults aim at (0: random), gated by the Rally Point level;
// with TwoCatapultRows half of them aim at CatapultTarget2 (0: random).
// ScoutOption is what a scouting party looks for. With TargetIsOasis the
// target is an unoccupied oasis (TargetVillageID its oasis id), which
// only a raid may go to.
type Command struct {
	WorldID         uuid.UUID
	VillageID       uuid.UUID
	PlayerID        uuid.UUID
	TargetVillageID uuid.UUID
	TargetIsOasis   bool
	Target          world.Coordinate
	Troops          support.Troops
	MovementType    support.MovementType
	CatapultTarget  support.BuildingType
	CatapultTarget2 support.BuildingType
	TwoCatapultRows bool
	ScoutOption     support.ScoutOption
	Distance        float64
	CurrentTick     int64
}

func (c Command) CommandType() string { return "send_troops.Command" }

func (c Command) AggregateID() string { return c.VillageID.String() }

type state struct {
	villageExists bool
	playerID      uuid.UUID
	tribe         support.Tribe
	speed         int
	troops        support.Troops // at home
	slotTypes     map[int]support.BuildingType
	slotLevels    map[int]int
	away          map[uuid.UUID]bool // movements out, until they return
	returned      map[uuid.UUID]bool
	// outbound are the parties on their way to the target, for calling
	// them back.
	outbound map[uuid.UUID]*events.TroopsSent
}

func initialState() state {
	return state{
		troops:     make(support.Troops),
		slotTypes:  make(map[int]support.BuildingType),
		slotLevels: make(map[int]int),
		away:       make(map[uuid.UUID]bool),
		returned:   make(map[uuid.UUID]bool),
		outbound:   make(map[uuid.UUID]*events.TroopsSent),
	}
}

func evolve(s state, envelope *cqrs.Envelope) state {
	switch event := envelope.Event.(type) {
	case *events.VillageCreated:
		s.villageExists = true
		s.playerID = event.PlayerID
		s.tribe = event.Tribe
		s.speed = max(event.SpeedMultiplier, 1)
	case *events.VillageConquered:
		// The village changes hands; its troops were wiped out.
		s.playerID = event.NewOwnerID
		s.tribe = event.Tribe
		s.troops = make(support.Troops)
	case *events.BuildingCompleted:
		s.slotTypes[event.Slot] = event.BuildingType
		s.slotLevels[event.Slot] = event.NewLevel
	case *events.BuildingDemolished:
		s.lower(event.Slot, event.ToLevel)
	case *events.BuildingDestroyed:
		s.lower(event.Slot, event.ToLevel)
	case *events.TroopTrainingCompleted:
		s.troops[event.TroopType] += int64(event.Amount)
	case *events.TroopsSent:
		for tt, n := range event.Troops {
			s.troops[tt] -= n
		}
		s.away[event.MovementID] = true
		s.outbound[event.MovementID] = event
	case *events.TroopsTurnedBack:
		delete(s.outbound, event.MovementID)
	case *events.TroopsReturned:
		for tt, n := range event.Troops {
			s.troops[tt] += n
		}
		delete(s.away, event.MovementID)
		delete(s.outbound, event.MovementID)
		s.returned[event.MovementID] = true
	case *events.ConquestCompleted:
		// The party stays in the conquered village.
		delete(s.away, event.MovementID)
		s.returned[event.MovementID] = true
	case *events.TroopsKilled:
		for tt, n := range event.Troops {
			s.troops[tt] -= n
		}
	case *events.TroopsStarved:
		for tt, n := range event.Own {
			s.troops[tt] -= n
		}
	}
	return s
}

func (s *state) lower(slot, level int) {
	s.slotLevels[slot] = level
	if level == 0 {
		delete(s.slotTypes, slot)
	}
}

func (s state) typeLevel(t support.BuildingType) int {
	level := 0
	for slot, st := range s.slotTypes {
		if st == t && s.slotLevels[slot] > level {
			level = s.slotLevels[slot]
		}
	}
	return level
}

// TravelSeconds is how long troops take for distance fields at speed
// fields per hour, with a Tournament Square's bonus beyond the threshold.
func TravelSeconds(distance float64, speed int, tournamentSquare int) int {
	if speed <= 0 {
		return int(math.Round(distance * 3600))
	}
	fieldsPerHour := float64(speed)
	if distance >= TournamentSquareThreshold && tournamentSquare > 0 {
		fieldsPerHour *= 1 + 0.1*float64(tournamentSquare)
	}
	return int(math.Round(distance / fieldsPerHour * 3600))
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.playerID != cmd.PlayerID {
		return nil, ErrNotVillageOwner
	}
	rallyPoint := s.typeLevel(support.RallyPoint)
	if rallyPoint < 1 {
		return nil, ErrNoRallyPoint
	}
	// No mission goes to the village the troops are in (Units.php:196-197,
	// checked before the mission is looked at): a reinforcement to oneself
	// would station the troops as their own village's guests.
	if cmd.TargetVillageID == cmd.VillageID {
		return nil, ErrSameVillage
	}
	switch cmd.MovementType {
	case support.MovementAttack, support.MovementRaid, support.MovementSpy, support.MovementReinforce:
	default:
		return nil, ErrInvalidMovement
	}
	if cmd.Distance <= 0 {
		return nil, ErrInvalidDistance
	}
	// An unconquered oasis takes neither reinforcements nor a normal
	// attack (a2b.php:56-59 disabled both; Units::checkErrors refused
	// them); scouts have nothing to see there either.
	if cmd.TargetIsOasis && cmd.MovementType != support.MovementRaid {
		return nil, ErrOasisRaidOnly
	}
	sent := make(support.Troops)
	var total, catapults int64
	for tt, n := range cmd.Troops {
		if n <= 0 {
			continue
		}
		if support.TribeOf(tt) != s.tribe {
			return nil, ErrWrongTribe
		}
		if n > s.troops[tt] {
			return nil, ErrNotEnoughTroops
		}
		if cmd.MovementType == support.MovementSpy && !support.IsScout(tt) {
			return nil, ErrOnlyScouts
		}
		if support.IsCatapult(tt) {
			catapults += n
		}
		sent[tt] = n
		total += n
	}
	if total == 0 {
		return nil, ErrNoTroops
	}

	evt := &events.TroopsSent{
		WorldID:       cmd.WorldID,
		MovementID:    uuid.New(),
		FromVillageID: cmd.VillageID,
		ToVillageID:   cmd.TargetVillageID,
		ToX:           cmd.Target.X(),
		ToY:           cmd.Target.Y(),
		TargetIsOasis: cmd.TargetIsOasis,
		Troops:        sent,
		MovementType:  cmd.MovementType,
		DepartureTick: cmd.CurrentTick,
	}
	switch cmd.MovementType {
	case support.MovementSpy:
		switch cmd.ScoutOption {
		case 0, support.ScoutResources:
			evt.ScoutOption = support.ScoutResources
		case support.ScoutDefences:
			evt.ScoutOption = support.ScoutDefences
		default:
			return nil, ErrInvalidScoutOption
		}
	case support.MovementAttack:
		// Catapult targets are gated by the Rally Point (Units::procUnits);
		// a Teuton Brewery leaves the catapults aiming at random.
		if cmd.CatapultTarget != 0 || cmd.TwoCatapultRows {
			if catapults == 0 {
				return nil, ErrNoCatapults
			}
		}
		// Units.php:347-369 reset an aimed target to random with a Brewery;
		// two random rows still fire.
		if aimed := cmd.CatapultTarget != 0 || (cmd.TwoCatapultRows && cmd.CatapultTarget2 != 0); aimed && s.tribe == support.Teutons && s.typeLevel(support.Brewery) > 0 {
			return nil, ErrBreweryCatapults
		}
		if !support.CatapultTargetAllowed(rallyPoint, cmd.CatapultTarget) {
			return nil, ErrCatapultTarget
		}
		evt.CatapultTarget = cmd.CatapultTarget
		if cmd.TwoCatapultRows {
			if rallyPoint < support.RallyPointForTwoTargets || catapults < support.CatapultsForTwoTargets {
				return nil, ErrTwoCatapultTargets
			}
			if !support.CatapultTargetAllowed(rallyPoint, cmd.CatapultTarget2) {
				return nil, ErrCatapultTarget
			}
			evt.TwoCatapultRows = true
			evt.CatapultTarget2 = cmd.CatapultTarget2
		}
	}
	travel := support.TicksFor(TravelSeconds(cmd.Distance, support.SlowestSpeed(sent), s.typeLevel(support.TournamentSquare)), s.speed)
	evt.ArrivalTick = cmd.CurrentTick + travel
	return []cqrs.Event{evt}, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide, cqrs.WithStreamState(cqrs.StreamExists{}))
}

var _ cqrs.Command = (*ReturnCommand)(nil)

// ReturnCommand brings a movement's troops home with what they carry, at
// CurrentTick (side-loaded by the troop_movement processor). Recalled
// marks stationed reinforcements sent back by send_back_reinforcement:
// their walk home is a movement of its own, which the village never sent.
type ReturnCommand struct {
	WorldID     uuid.UUID
	VillageID   uuid.UUID
	MovementID  uuid.UUID
	Troops      support.Troops
	Resources   support.Resources
	Recalled    bool
	CurrentTick int64
}

func (c ReturnCommand) CommandType() string { return "send_troops.ReturnCommand" }

func (c ReturnCommand) AggregateID() string { return c.VillageID.String() }

func decideReturn(s state, cmd ReturnCommand) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.returned[cmd.MovementID] {
		return nil, nil
	}
	if !s.away[cmd.MovementID] && !cmd.Recalled {
		return nil, ErrMovementNotFound
	}
	evts := []cqrs.Event{
		&events.TroopsReturned{WorldID: cmd.WorldID, MovementID: cmd.MovementID, VillageID: cmd.VillageID, Troops: cmd.Troops, Resources: cmd.Resources, Tick: cmd.CurrentTick},
	}
	if cmd.Resources != (support.Resources{}) {
		evts = append(evts, &events.ResourcesReceived{WorldID: cmd.WorldID, VillageID: cmd.VillageID, Amount: cmd.Resources, Source: "loot", Tick: cmd.CurrentTick})
	}
	return evts, nil
}

func NewReturnCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd ReturnCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decideReturn, cqrs.WithStreamState(cqrs.StreamExists{}))
}

var _ cqrs.Command = (*RecordConquestCommand)(nil)

// RecordConquestCommand records on the attacking village that its chief
// attack took ConqueredVillageID: the party stays there (Stationed, one
// chief fewer, as the conquered village's reinforcement) and an expansion
// slot is used. The troop_movement processor sends it after the
// VillageConquered it saw.
type RecordConquestCommand struct {
	WorldID            uuid.UUID
	VillageID          uuid.UUID
	MovementID         uuid.UUID
	ConqueredVillageID uuid.UUID
	Stationed          support.Troops
	CurrentTick        int64
}

func (c RecordConquestCommand) CommandType() string { return "send_troops.RecordConquestCommand" }

func (c RecordConquestCommand) AggregateID() string { return c.VillageID.String() }

func decideRecordConquest(s state, cmd RecordConquestCommand) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.returned[cmd.MovementID] {
		return nil, nil
	}
	if !s.away[cmd.MovementID] {
		return nil, ErrMovementNotFound
	}
	return []cqrs.Event{
		&events.ConquestCompleted{WorldID: cmd.WorldID, MovementID: cmd.MovementID, VillageID: cmd.VillageID, ConqueredVillageID: cmd.ConqueredVillageID, Stationed: cmd.Stationed, Tick: cmd.CurrentTick},
	}, nil
}

func NewRecordConquestCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd RecordConquestCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decideRecordConquest, cqrs.WithStreamState(cqrs.StreamExists{}))
}

var (
	ErrCancelTooLate = errors.New("the troops can no longer be called back")
	ErrNotYourTroops = errors.New("these are not your troops")
)

var _ cqrs.Command = (*CancelCommand)(nil)

// CancelCommand calls back a party the village sent less than
// support.CallBackSeconds ago and that is still on its way: it walks home as long
// as it walked out (build.php:215-231). Settlers cannot be called back.
type CancelCommand struct {
	WorldID     uuid.UUID
	VillageID   uuid.UUID
	MovementID  uuid.UUID
	PlayerID    uuid.UUID
	CurrentTick int64
}

func (c CancelCommand) CommandType() string { return "send_troops.CancelCommand" }

func (c CancelCommand) AggregateID() string { return c.VillageID.String() }

func decideCancel(s state, cmd CancelCommand) ([]cqrs.Event, error) {
	if !s.villageExists {
		return nil, ErrVillageNotFound
	}
	if s.playerID != cmd.PlayerID {
		return nil, ErrNotYourTroops
	}
	sent, ok := s.outbound[cmd.MovementID]
	if !ok || sent.MovementType == support.MovementSettle {
		return nil, ErrMovementNotFound
	}
	if !support.CanCallBack(sent.DepartureTick, sent.ArrivalTick, cmd.CurrentTick) {
		return nil, ErrCancelTooLate
	}
	return []cqrs.Event{&events.TroopsTurnedBack{
		WorldID: cmd.WorldID, MovementID: cmd.MovementID, VillageID: cmd.VillageID, ToVillageID: sent.ToVillageID,
		Troops: sent.Troops, ReturnTick: cmd.CurrentTick + (cmd.CurrentTick - sent.DepartureTick), Tick: cmd.CurrentTick,
	}}, nil
}

func NewCancelCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd CancelCommand) (cqrs.AppendResult, error) {
	return cqrs.NewCommandHandler(eventStore, initialState, evolve, decideCancel, cqrs.WithStreamState(cqrs.StreamExists{}))
}
