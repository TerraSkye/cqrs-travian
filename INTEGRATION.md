# Integration notes — scouting, conquest, catapult targets, settlers returning

What the files this iteration could not touch (`engine/setup.go`,
`engine/slices/village_overview/*`, `screens/*`) need so the new slices are
wired in and visible. Everything below is additive.

## engine/setup.go

Command handlers (`RegisterCommandHandlers`, and the debug console
registry in `RegisterDebug` for the ones a smoke test may want to send by
hand):

```go
cqrs.Register(commandBus, send_troops.NewRecordConquestCommandHandler(eventStore))
cqrs.Register(commandBus, troop_arrival.NewScoutCommandHandler(eventStore))
cqrs.Register(commandBus, found_village.NewTurnBackCommandHandler(eventStore))
cqrs.Register(commandBus, found_village.NewReturnCommandHandler(eventStore))
```

No new projections or automations: `troops_en_route` / `troop_movement`
now also carry scouting parties and conquests, `settlers_en_route` /
`village_founding` the parties turning back. The constructors are
unchanged, so `RegisterAutomations` needs no edit.

## village_overview (read model + `ui`)

Events to handle:

- `VillageConquered` — set `PlayerID` and `Tribe` to the event's
  `NewOwnerID` / `Tribe`, clear `Troops` (stationed reinforcements stay), the
  training batches, research and smithy state, armour/weapon levels, and
  set `Loyalty` to 0 at `event.Tick`. `BuildingDestroyed` / `WallDamaged`
  events that follow it carry the building losses as usual.
- `LoyaltyChanged` — keep `Loyalty = NewLoyalty` and `LoyaltyTick = Tick`.
- `ConquestCompleted` (attacker village stream) — the attack movement is
  over (remove it from `TroopsOut`, it does not return), and
  `ExpansionsUsed++`.
- `SettlersTurnedBack` — the settler party is now returning: show it in
  the movements box as "Settlers returning" due at `ArrivalTick`.
  `TroopsReturned` for a settle movement already adds the troops back;
  also remove the party from `Settlers` and `ExpansionsUsed--`.
- `SpyMissionCompleted` — the scouting movement is resolved: the
  survivors (`ScoutsSent − ScoutsLost`) return like battle survivors do
  (the movement should move from "on the way" to "returning" with the
  same travel time, as after `BattleResolved`).
- `TroopsSent` with `MovementType == support.MovementSpy` belongs in
  `TroopsOut` / `TroopsIncoming` like attacks (today only attack, raid and
  reinforce are listed).

Fields for the pages:

- `Loyalty int` for the dorf1 header: current value =
  `floor(support.LoyaltyRegenerated(float64(Loyalty), residenceOrPalaceLevel, CurrentTick − LoyaltyTick, Speed))`.
  The legacy showed it next to the population ("Loyalty: 100%").
- `RallyPointLevel` is already derivable; the Rally Point page needs
  `support.CatapultTargets(rallyPointLevel)` for the target list.

Rally Point send form (`ui.templ`, the `#troop_send` form, and
`screens/build/http.go` `/build/send-troops`):

- Mission radios: add `<label><input type="radio" name="c" value="spy"/> Scouting</label>`
  (legacy `c=1`, label `SCOUTING` in `GameEngine/Lang/en.php`). When it is
  chosen, the legacy confirmation page showed the options
  "Scout resources and troops" (`spy=1`, checked) and
  "Scout defences and troops" (`spy=2`) — post them as `scout_option` and
  set `send_troops.Command.ScoutOption = support.ScoutOption(n)`. Only the
  tribe's scout unit may be sent on that mission (the command refuses
  anything else with `ErrOnlyScouts`).
- Catapult target select: list `random` plus `support.CatapultTargets(v.RallyPointLevel)`
  instead of every town building; hide it when the village has no
  catapults, and for Teutons with a Brewery show only `random` (the
  command refuses an aimed target with `ErrBreweryCatapults`). With the
  Rally Point at 20 and at least 20 catapults, show a second select
  (`catapult_target2`: `-` = one row, `random`, then the same list) and
  post `TwoCatapultRows = true` when it is not `-`; map it to
  `Command.CatapultTarget2` / `Command.TwoCatapultRows`. The legacy form
  (`Templates/a2b/attack.tpl`) grouped the options as "Resources" /
  "Buildings" optgroups.
- Error strings to surface: `ErrCatapultTarget`, `ErrTwoCatapultTargets`,
  `ErrNoCatapults`, `ErrBreweryCatapults`, `ErrOnlyScouts`,
  `ErrInvalidScoutOption`.

## screens/reports (`/berichte`)

`battle_reports.Report` gained:

- `Scout bool`, `ScoutOption`, `Detected`, `ScoutsSurvived`,
  `ResourcesFound`, `TroopsFound`, `Defences *Defences{WallLevel,
  ResidenceLevel, PalaceLevel, CrannyCapacity}` — render a scout report
  (`Title()` already says "X scouts Y") as the legacy
  `Templates/Notice/1.tpl` "Information" row did: for option 1 the four
  resources with icons `r1..r4` and "Total Resources: N"; for option 2
  "Residence level: N" / "Palace level: N", "Wall level: N", "Total
  crannies capacity: N"; the defender's troops row shows `TroopsFound`
  (or `?` when `ScoutsSurvived` is false, as the legacy `$data_fail`).
- `CatapultTargets []int` and `BuildingDamage` per slot — the legacy
  wrote "<building> damaged from level X to level Y." /
  "<building> destroyed." per row, or "was not damaged".
- `ChiefOutcome`, `LoyaltyBefore`, `LoyaltyAfter`, `Conquered` —
  `ChiefMessage()` gives the legacy line for the Information row.

## Other read models

- `player_villages` already moves a conquered village to its new owner.
- `session` / `active_session` (not touched): a player whose active
  village was conquered should be switched to another village; the
  session aggregate validates ownership from `VillageFounded` /
  `PlayerJoinedWorld` and should also accept `VillageConquered`
  (`NewOwnerID`) and refuse the previous owner.
- `world_map` (not touched): `VillageConquered` should update the tile's
  owner name and tribe for the map and karte_detail pages.
- `culture_points` (not touched): a conquered village's buildings count
  for the new owner from `VillageConquered` on.

## Randomness

`troop_movement` rolls with `math/rand/v2` and side-loads
`CatapultRolls` (two) and `LoyaltyRolls` (one per chief sent) into
`troop_arrival.ResolveBattleCommand`; `BattleResolved` and
`LoyaltyChanged` persist the rolls used. A replay never re-rolls.
