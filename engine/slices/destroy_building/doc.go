/*
Package destroy_building applies a catapult attack's destruction effect to a
single target building or resource field.

# User Story

As the battle engine,
I want to reduce a target building's level after a catapult attack resolves,
So that the attacker's siege has a lasting effect on the defender's village.

# Acceptance Criteria

  - Target must exist (village stream present)
  - LevelsDestroyed is computed upstream by the battle engine (not this slice)
    and side-loaded into the command, per the project's randomness/derived-value
    convention (see EVENTMODELING.md "PRINCIPLE: Randomness as Side-Loaded
    Command Value")
  - Building level cannot go below 0 ("rubble")
  - Hitting an already-rubbled target is a no-op (idempotent)

# Business Rules (ported from GameEngine/Automation.php resolveCatapultsDestruction, Battle.php)

 1. Catapults only ever decrement a building's level. They never touch that
    building's queue: a research/training/upgrade in progress on the
    target slot continues and completes normally even if the building is
    reduced to rubble mid-flight. This slice therefore does not evolve on,
    or emit anything about, BuildingQueued/BuildingCancelled/BuildingCompleted.
    (Verified: Battle.php contains zero references to research/training/tdata
    — catapults touch building levels exclusively.)

 2. No ownership check on the target village — the command represents an
    attack, not a self-service action.

 3. Any slot (1-40) may be targeted, including resource fields — this
    matches classic Travian's "random" and "specific target" catapult modes.

# Events

Input Events (evolve):
- VillageCreated: marks village as existing
- BuildingCompleted: records building type/level per slot
- BuildingDemolished: records building type/level per slot (player-initiated demolition)
- BuildingDestroyed: records building type/level per slot (prior catapult hits)

Output Events (decide):
- BuildingDestroyed: records the level reduction, attacker, and catapults used

# Errors

- ErrVillageNotFound: village stream does not exist
*/
package destroy_building
