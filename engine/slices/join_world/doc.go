/*
Package join_world handles a verified user joining the game world as a player.

# User Story

As a verified user,
I want to join the game world with my chosen tribe,
So that I can start playing and building my empire.

# Acceptance Criteria

- User must have a verified account
- User selects a tribe (Roman, Gaul, Teuton)
- Player is assigned a unique player ID
- Player receives a starting location on the map
- Starting location must be a valid 4-4-4-6 tile

# Business Rules

1. Account Verification
  - User account must exist and be verified
  - Unverified accounts cannot join the world

2. Single Player Per Account
  - Each account can only have one player per world
  - Cannot join the same world twice with same account

3. Tribe Selection
  - Must select a valid tribe: Roman, Gaul, or Teuton
  - Tribe determines available units and special abilities

4. Starting Location
  - Must be a valid 4-4-4-6 layout tile
  - Must not be an oasis
  - Must not already be occupied
  - Location is provided in the command (found by caller)

# Village Placement Business Rules

	Spawn Location

	1. New villages spawn within a ring-shaped area around the map center (0,0)
	2. The ring has an inner radius and outer radius - villages cannot spawn inside the inner
	radius or outside the outer radius
	3. Both radii expand over time based on elapsed ticks and world speed
	4. Villages can only be placed on unoccupied tiles with valid terrain

	---
	Radius Expansion

	1. At game start, the spawn ring begins near the center
	2. The inner radius expands at half the rate of the outer radius
	3. Expansion rate scales with world speed - faster worlds expand faster
	4. Radii are capped at the world boundary

	---
	Sector Selection

	1. Players choose a preferred quadrant: NW, NE, SW, SE, or Random
	2. The system attempts to place the village in the chosen quadrant first
	3. If no valid tiles exist in the chosen quadrant, the system falls back to other
	quadrants

	---
	Tile Selection

	1. From all valid tiles within the radius ring and sector, one is selected randomly
	2. A tile is valid if:
		- It is unoccupied
		- It has buildable terrain
		- It falls within the current spawn ring
	3. Once placed, the tile is marked as occupied

	---
	Constraints

	1. Only one village is created per signup
	2. The village becomes the player's capital
	3. Placement is immediate upon successful registration

# Events

Input Events (evolve):
- WorldCreatedEvent: Initializes the world
- UserAccountCreatedEvent: Account exists
- UserAccountVerifiedEvent: Account is verified
- PlayerJoinedWorldEvent: Player already joined; tracks occupied tiles
- VillageFoundedEvent: Tracks occupied tiles

Output Events (decide):
  - PlayerJoinedWorldEvent: Player joins the world, reserving the tile and the
    VillageID of their capital. The village itself is a separate aggregate: the
    players_without_village todo list and the village_creation processor create
    it in its own stream with create_village.

# Errors

- ErrAccountNotFound: No account exists for this username
- ErrAccountNotVerified: Account has not been verified
- ErrAlreadyJoined: Account has already joined this world
- ErrInvalidTribe: Selected tribe is not valid
- ErrInvalidStartLocation: Starting location is not valid
- ErrStartLocationOccupied: Starting location is already taken
*/
package join_world
