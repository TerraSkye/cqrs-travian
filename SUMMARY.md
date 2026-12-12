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
- Resources: no production events. `engine/economy.Village` is the
  balance sheet every village aggregate and the village_overview read
  model embed: hourly rates from the fields raised by Sawmill/Brickyard/Iron
  Foundry/Grain Mill/Bakery, net of the population's and the troops' crop,
  raised by the Plus bonus; the stock is settled on access (`Stock(tick)`,
  `CanAfford(cost, tick)`) from the last balance- or rate-changing event,
  each of which carries its `Tick`; storage capped by Warehouse/Granary.
  Commands that spend carry `CurrentTick` and the side-loaded
  `ProductionBonus`; the read model settles at query time, so the resource
  bar moves every second.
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
- Rally Point page (`/build?id=39`) as `Templates/Build/16.tpl`: the text
  menu (Overview | Send troops | Combat simulator), "Incoming troops (N)"
  with one `troop_details` table per party (sender linked to the map,
  "Attack on / Raid on / Reinforcement for", units of the sender's tribe,
  counts only for own reinforcements, else `?`, arrival countdown and
  clock; own returning parties as "Return from X" with the bounty row),
  "Troops in the village" (own troops and each stationed reinforcement
  with upkeep), "Troops in other villages" (own reinforcements elsewhere),
  "Troops on their way" (catapult target row for attacks). "Send back" is
  rendered disabled: no release command yet.
- Send troops page (`/a2b`, ported from `a2b.php`): the 3×4 troop grid
  with the "(n)" links, the target box (village name or x|y, prefilled
  from `?z=<tile>`; `&o` preselects the raid and disables the rest for an
  oasis), the legacy checks ("You need to select min. one troop", …),
  the confirmation (`attack.tpl`: destination, owner, party, scouting
  options when only scouts go, catapult targets by the Rally Point level,
  the raid warning, "Arrived: in … at …"), and the send. karte detail
  links to it (`a2b?s=2&z=`, `a2b?z=&o`).
- Oasis raids: an unoccupied oasis is its own aggregate (id from the
  world id and the tile id), spawned at the first raid with the animals
  rolled from the world's seed (`support.InitialOasisAnimals`, the legacy
  `datagen-oasis-troops-regen.sql` ranges per oasis type) and a full
  stock of 800; animals grow back every 12 hours and the stock refills at
  40 × speed per hour, both as calculations from the last raid
  (`support.RegrownAnimals`, `support.OasisStock`); the raid is the normal
  battle without wall, residence or crannies; the attacker's party
  returns with the loot and gets the report ("raids Unoccupied oasis",
  nature units as the defender). The karte tile page shows the animals
  (`oases` read model, or the first roll before any raid).
- Map tile page (karte?d=): sprite by layout, land distribution or oasis
  bonus, village info with distance, and the options (centre map, found
  village, send troops, send merchants, raid oasis).
- Combat extras: scouting (scouts only, resources or defences, losses
  only when the defender has scouts, reports for the attacker and a
  detecting defender, the Scouting mission and options on the Rally Point
  form, the scout report on `/berichte`); catapult targets gated by the
  Rally Point level (the form lists only what the level allows, grouped
  as resources/buildings, a second row at level 20 with 20 catapults,
  random only with a Brewery), random picks side-loaded, the report names
  the buildings hit; chiefs lowering the loyalty by side-loaded rolls
  (celebrations, morale, Brewery) once the Residence/Palace is gone,
  loyalty regenerating from the Residence ("Loyalty: N%" on dorf1), the
  chief line on the report, conquest at 0 (owner and tribe change on
  every read model: village, map, session, culture points, statistics;
  troops/research/smithies/queues wiped, wall gone, −1 per building
  against a smaller defender, one chief settles and the rest stay as
  reinforcement); settlers turning back from a taken tile (shown as
  returning, the slot freed when home).
- Messages (`/nachrichten`): inbox, sent list, read, write, answer,
  delete, paging; the welcome IGM from "Support" on joining a world; the
  header icon (i1..i4) from the unread messages (reports have no read
  mark yet).
- Gold (`/plus`): shop packages (admin grant through the console's
  `buy_gold.Command`), the Plus account and the four production bonuses
  with remaining time, "finish now for 2 gold" under the build queue on
  dorf1/dorf2 and on the Gold page, the NPC merchant (linked from the
  Marketplace page), the account statement. The economy package takes the
  bonus as a side-loaded `Bonus` percentage (part 2 fills it from
  `plus_features`).
- Statistics (`/statistiken`): players, tribes, attackers, defenders, top
  10, villages, general; the viewer's row highlighted.
- Marketplace trade offers (`/build?id=<slot>&t=1|2`): the Buy list with
  travel time and "Not enough resources / merchants" status, the Offer
  form with ratio, transport-time and alliance-only limits, own offers
  with delete; accepting sends the offerer's merchants at once and the
  acceptor's a moment later (`trade_payment` automation); the village
  read model holds the merchants of open offers.
- Alliances and the Embassy (`/allianz`, `/build?id=<Embassy>`): found
  (Embassy 3), invite / accept / decline, leave, kick, positions and
  permissions, description and name, diplomacy offers; the alliance tag in
  the player ranking and on the map tile page, the alliance ranking tab,
  the welcome's alliance count, and alliance circulars from the messages
  page (recipient `[ally]`, opt7).
- Dashboard: every projection rebuildable; automations shown with pause.
- Test suite fully green (552 tests, 137 packages), live smoke of the whole chain on a
  1000× world (see iterations 32, 33, 36 and 37); from iteration 38 the
  screen flows are Go tests against the in-process engine
  (`screens/a2b/http_test.go`) and HTML-structure render tests
  (`infra/htmltest`), no Python driver.

## In progress

- Review findings left open after iteration 33 (siege damage by troops
  sent vs survivors, the refight with the lowered wall, reports for
  reinforcement owners, scout-kill defence points, the loot's RR debit,
  the settle Rally Point / 750-resource rule).

## Not yet (compared with the original)

- Combat: heroes, artifacts, Natars, traps; oasis conquest by hero and
  raids on an oasis a village holds; a combat simulator page (the Rally
  Point menu's link is inert); starvation;
  a read mark on reports (the header's "unread reports" is always off);
  the expansion slot of the village that founded a conquered one is not
  freed.
- Trade routes (Gold Club), the alliance forum, alliance attack and
  defence points (the alliance attacker / defender / top-10 sub-tabs show
  the population ranking), the IGMs on an invitation and on a founder
  change, the profile's alliance link (`/spieler` has no screen).
- Hero's mansion, trapper traps, World Wonder, quests, the player page
  (`/spieler`, linked from the statistics and the alliance pages), Plus
  comfort features (build queue loop, 13x13 map) are not gated on the
  Plus account yet.
- A reinforcement already stationed cannot be sent home (no "release"
  command: the Rally Point's "Send back" and `a2b?w=`/`?r=` say so);
  troops sent to the village they stand in are refused.
- Second-village founding counts "already built" only per village (one
  Palace per realm is not enforced).
- The karte page is still `html/template` with its own header and
  resource bar (not the shared templ `TopNav` / `ResourceBar`), so it
  hardcodes the i1 icon and drifts from the other screens.

## How to check things live

See the memory note on smoke testing: run the server inside
`unshare -rn` (the IDE holds port 9090) and drive it with the debug
console (`/debug/console?action=...`). A fast world (`speed_multiplier`
1000) makes travel and builds take seconds; the stock still refreshes only
every 60 ticks.
