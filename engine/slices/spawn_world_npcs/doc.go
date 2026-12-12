/*
Package spawn_world_npcs handles the initial population of NPC entities when a new
game world is created: oasis animals and the Natar faction capital village.

This slice is driven by a processor that subscribes to WorldCreated and dispatches
SpawnWorldNPCs automatically — no admin action is required after create_world.

# User Story

As the game engine,
I want to populate oases with animals and place the Natar capital on world creation,
So that the world is immediately playable and NPC threats are present from day one.

# Acceptance Criteria

- Every oasis tile receives a randomised set of defending animals on world creation
- Animal species and counts are determined by the oasis resource type
- The Natar faction capital is placed at (+MapSize, +MapSize)
- Spawning is idempotent: running SpawnWorldNPCs twice has no additional effect
- All randomness is seeded from the world seed so results are reproducible

# Business Rules

1. Trigger

  - SpawnWorldNPCs is dispatched once, immediately after WorldCreated

  - If already spawned (NatarVillageSpawned is present in the stream), the command
    is a no-op

    2. Oasis Animal Population
    Animals are chosen by oasis resource type. Each count is an independent random
    roll in the stated range (inclusive). "Rand(a,b)" means uniform integer in [a,b].

    Oasis 1 & 2  (+25% wood):
    WildBoar = rand(5,10),  Wolf = rand(0,5),   Bear = rand(0,5)

    Oasis 3      (+25% wood, +25% crop):
    WildBoar = rand(5,15),  Wolf = rand(0,5),   Bear = rand(0,5)

    Oasis 4 & 5  (+25% clay):
    Rat      = rand(10,15), Spider = rand(5,15), WildBoar = rand(0,10)

    Oasis 6      (+25% clay, +25% crop):
    Rat      = rand(15,20), Spider = rand(10,15), WildBoar = rand(0,10)

    Oasis 7 & 8  (+25% iron):
    Rat      = rand(10,15), Spider = rand(5,15), Bat = rand(0,10)

    Oasis 9      (+25% iron, +25% crop):
    Rat      = rand(15,20), Spider = rand(10,15), Bat = rand(0,10)

    Oasis 10 & 11 (+25% crop):
    Rat      = rand(5,15),  Snake = rand(5,10), Bear = rand(0,10), Tiger = rand(0,5)

    Oasis 12     (+50% crop):
    Rat      = rand(10,15), Snake = rand(5,10), Crocodile = rand(0,5), Tiger = rand(0,5)

    These ranges are sourced from the Travian 3.5 reference implementation
    (populateOasisUnits2 in db_MYSQLi.php). Dual-bonus oases (e.g. wood+crop) carry
    a richer animal mix than single-bonus oases of equivalent strength.

    3. Oasis Tile Identification
    The map is regenerated in memory from the world seed (deterministic). Every tile
    with TileType == Oasis is a spawn target. The coordinate is used to derive a
    stable OasisID via UUID v5 (namespace = WorldID, name = coordinate string).

4. Natar Capital Village
  - Placed at coordinate (+MapSize, +MapSize), which is always a Layout 3 tile
  - Named "Natars" and owned by the Natar faction (no player owner)
  - Initial buildings: level-10 Hero Mansion (slot 22), level-10 Treasury (slot 28)
  - No additional troops beyond normal village garrison at creation time;
    Natar armies are added by separate Natar-specific automation

5. Natar Village Fallback
  - If (+MapSize, +MapSize) is already occupied (e.g. in tests or edge cases),
    the system falls back to the 18 preset corner/edge coordinates defined in the
    Travian 3.5 reference, then to any remaining unoccupied Layout 3 tile

# Impact

  - OasisAnimalsSpawned: one event per oasis tile, directed to the oasis aggregate
  - NatarVillageSpawned: one event on the world aggregate, marks the Natar capital

# Events

Input Events (evolve):
  - WorldCreated: provides Seed and MapSize to reconstruct the tile map
  - NatarVillageSpawned: idempotency guard — if present, decide returns no-op

Output Events (decide):
  - OasisAnimalsSpawned (×N, one per oasis tile): Animals field is the rolled Troops map
  - NatarVillageSpawned: VillageID, coordinate, and faction information

# Errors

  - ErrWorldNotFound: WorldCreated event has not been seen; world does not exist yet
  - ErrAlreadySpawned: NatarVillageSpawned is already in the stream (idempotency guard)
  - ErrNoNatarLocation: no valid tile found for the Natar capital (should not occur on a
    freshly created world)
*/
package spawn_world_npcs
