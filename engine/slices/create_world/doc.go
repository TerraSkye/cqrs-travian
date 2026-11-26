/*
Package create_world handles the creation of a new game world.

# User Story

As a game administrator,
I want to create a new game world with configurable settings,
So that players can join and compete in a fresh game environment.

# Acceptance Criteria

- World is created with a unique identifier
- World has a display name
- World map is generated deterministically from a seed
- Game speed is configurable via speed multiplier
- Tick rate is configurable

# Business Rules

1. World ID Uniqueness
  - Each world must have a unique ID
  - Cannot create a world with an ID that already exists

2. Map Size
  - MapSize defines the radius of the world: total tile count = (2×MapSize + 1)²
  - Must be a positive integer
  - Typical sizes: 100 (small, ~40k tiles), 200 (medium, ~160k tiles), 400 (large, ~640k tiles)
  - Coordinates run from -MapSize to +MapSize on both axes

3. Seed
  - Seed is used for deterministic world generation
  - Same seed + size always produces the identical map layout
  - Allows reproducible worlds for testing

4. Speed Settings
  - SpeedMultiplier: overall game speed (1x, 2x, 3x, etc.) — scales production and timers
  - TicksPerMinute: how often the game clock advances (default 60 = 1 tick per second)

5. World Name
  - Human-readable name displayed to players when selecting a world

# Map Generation Algorithm

The map is generated tile-by-tile using a seeded PRNG. Each tile is drawn from a
weighted distribution that mirrors the original Travian 3.5 server (total weight 1000):

	Village layout tiles (unoccupied buildable land)
	  Weight  10 — Layout 1  "3-3-3-9"   (crop-heavy, very rare)
	  Weight  80 — Layout 2  "3-4-5-6"
	  Weight 310 — Layout 3  "4-4-4-6"   (balanced, most common; the only spawnable layout)
	  Weight  80 — Layout 4  "4-5-3-6"
	  Weight  80 — Layout 5  "5-3-4-6"
	  Weight  10 — Layout 6  "1-1-1-15"  (pure crop, very rare)
	  Weight  30 — Layout 7  "4-4-3-7"
	  Weight  30 — Layout 8  "3-4-4-7"
	  Weight  30 — Layout 9  "4-3-4-7"
	  Weight  80 — Layout 10 "3-5-4-6"
	  Weight  80 — Layout 11 "4-3-5-6"
	  Weight  80 — Layout 12 "5-4-3-6"

	Oasis tiles (occupied by NPC animals, can be conquered for resource bonuses)
	  Weight   8 — Oasis 1  +25% wood
	  Weight   8 — Oasis 2  +25% wood
	  Weight   8 — Oasis 3  +25% wood, +25% crop
	  Weight   8 — Oasis 4  +25% clay
	  Weight   8 — Oasis 5  +25% clay
	  Weight   8 — Oasis 6  +25% clay, +25% crop
	  Weight   8 — Oasis 7  +25% iron
	  Weight   8 — Oasis 8  +25% iron
	  Weight   8 — Oasis 9  +25% iron, +25% crop
	  Weight   8 — Oasis 10 +25% crop
	  Weight   8 — Oasis 11 +25% crop
	  Weight  12 — Oasis 12 +50% crop   (intentionally heavier weight)

Layout strings are expressed as "wood-clay-iron-crop" resource field counts.
For each village tile the visual display variant (t0–t9, 10 variants) is rolled
independently from the resource layout.

Special coordinates that are always a Layout 3 "4-4-4-6" village tile, regardless
of the random roll:
  - (0, 0)               — map centre, kept balanced for all players
  - (+MapSize, +MapSize) — map corner, reserved as the Natar faction starting region

# Post-Creation Steps

Immediately after WorldCreated is stored, two follow-on processes must run
(see spawn_world_npcs for full details):

 1. Oasis NPC animals are spawned for every oasis tile on the map.
 2. The Natar faction capital village is placed at (+MapSize, +MapSize).

These are handled automatically by the spawn_world_npcs processor which subscribes
to WorldCreated and dispatches its own command.

# Events

Input Events (evolve):
  - WorldCreated: marks the world as already existing

Output Events (decide):
  - WorldCreated: emitted when the world is successfully created

# Errors

  - ErrWorldAlreadyExists: a world with this ID already exists
  - ErrInvalidMapSize: map size must be a positive integer
  - ErrInvalidSpeedMultiplier: speed multiplier must be a positive integer
  - ErrInvalidTicksPerMinute: ticks per minute must be a positive integer
*/
package create_world
