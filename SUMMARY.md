# cqrs-travian — progress summary

Kept current by Claude while porting the legacy TravianZ (T3.6) game. The
detailed per-iteration log is `progress.txt`; this is the state of play.

## Done (village and buildings)

- Village pages dorf1 / dorf2 with the original markup: resource bar
  (animated by the original JS), field and building sprites, build queue
  with countdowns and cancel, troops table, movements box, village list and
  switching between villages, server clock.
- Build pages for every building: upgrade with the Main Building time
  factor, legacy "workers at work" / "enough resources at" states, new
  buildings with the legacy requirement tree, walls per tribe, demolition
  (Main Building 10) with cancel, attribute rows (production bonus, cranny,
  wall, tournament square, stonemason, brewery, trapper, trade office).
- Resources: hourly rates from the fields raised by Sawmill/Brickyard/Iron
  Foundry/Grain Mill/Bakery, net of the population's crop, paid in whole
  units every 60 ticks with the fraction carried; storage capped by
  Warehouse/Granary.
- Time: one tick per real second = `speed` game seconds; all timers follow.
- Troops: training one unit at a time, batches per building in turn
  (Barracks/Stable/Workshop/Residence/Palace pages), Academy research,
  Blacksmith/Armoury upgrades.
- Expansion: culture points (per building per day, accrued every 10 min,
  plus Town Hall celebrations), founding villages with three settlers from
  a Residence/Palace with free expansion slots and enough culture points,
  settlers travelling and founding on arrival.
- Marketplace: sending resources by coordinates, merchants per level,
  capacity per tribe and Trade Office, delivery and return.
- Rally Point: sending reinforcements, attacks and raids; the T3.6 battle
  engine ported from `Battle.php` (smithy upgrades, wall, residence,
  morale, size exponent, raid vs normal losses, rams, catapults, loot
  beyond crannies); stationed reinforcements; survivors return with loot;
  battle reports for both players (`/berichte`).
- Map tile page (karte?d=): sprite by layout, land distribution or oasis
  bonus, village info with distance, and the options (centre map, found
  village, send troops, send merchants, raid oasis).
- Dashboard: every projection rebuildable; automations shown with pause.
- Test suite fully green.

## In progress (agents on worktrees from branch feature/village-port)

- Messages and the nachrichten page.
- Combat extras: scouting, chief attacks and conquest, catapult target
  gating by Rally Point level, settlers returning from a taken tile.
- Next pair: Marketplace trade offers; alliances and the Embassy.

## Not yet (compared with the original)

- Combat: scouting, heroes, artifacts, conquest (chiefs / loyalty),
  Natars, oasis raids; Rally Point gating of catapult targets; settlers
  returning when the tile is taken; starvation.
- Marketplace trade offers, NPC trade, trade routes.
- Embassy / alliances, messages, hero's mansion, trapper traps, World
  Wonder, Plus/gold features, quests, statistics pages, loyalty display.
- Second-village founding counts "already built" only per village (one
  Palace per realm is not enforced).

## How to check things live

See the memory note on smoke testing: run the server inside
`unshare -rn` (the IDE holds port 9090) and drive it with the debug
console (`/debug/console?action=...`). A fast world (`speed_multiplier`
1000) makes travel and builds take seconds; the stock still refreshes only
every 60 ticks.
