/*
Package demolish_building handles a player voluntarily tearing down a town
building by one level, via the Main Building.

# User Story

As a player,
I want to demolish a town building down one level,
So that I can free up population, reclaim a building slot, or restructure my village.

# Acceptance Criteria

- Player must own the village
- Main Building must be at least level 10 to unlock the demolition feature
- Only town buildings (slots 19-40) can be demolished this way — not resource fields
- Target slot must have a building (level >= 1) that is not currently under construction/upgrade
- Only one demolition may be in progress per village at a time
- Demolition takes time (an automation completes it later); no resources are refunded

# Business Rules (ported from GameEngine/Building.php + GameEngine/Database.php)

 1. Main Building level requirement: DemolishLevelRequirement = 10
    (Templates/Build/15_1.tpl only exposes the demolish form once the Main
    Building reaches this level.)

 2. Legacy source note: Building.php contains a `downgradeBuilding()` method
    that is dead code (never called from procBuild's dispatcher). The actual
    player-facing path is `Database::addDemolition()`, invoked from
    Templates/Build/15_1.tpl. This slice follows addDemolition's rule set.

 3. No resource cost and no refund — demolition is "free" but takes time.

 4. Duration = floor(timeToConstructCurrentLevel / 2), where
    timeToConstructCurrentLevel is looked up from the same building cost
    table used by queue_building (data.BuildingCost), for the level being
    torn down. The legacy formula additionally scales this by the Main
    Building's construction-speed attribute; this project's queue_building
    slice does not yet model that scaling either, so it is omitted here for
    consistency (documented simplification, not a Main Building rule gap).

 5. Only one demolition may be active per village at a time (mirrors
    Database::getDemolition() returning at most one row per village).

 6. NOT modelled (requires the alliance aggregate, not yet implemented):
    the legacy Embassy-demolition-blocks-alliance-eviction guard, which
    prevents an alliance leader from demolishing their last Embassy below
    the level required to hold all current members. Revisit once the
    alliance slices exist — the guard needs a cross-aggregate read of
    alliance membership.

# Events

Input Events (evolve):
- VillageCreated: marks village as existing, sets owner
- BuildingQueued: marks a slot as busy (cannot demolish while under construction)
- BuildingCompleted: records building type/level per slot, clears busy flag
- BuildingCancelled: clears busy flag
- BuildingDemolitionQueued: marks a village-wide demolition as active (idempotency + single-in-flight guard)
- BuildingDemolished: updates building type/level per slot, clears the active flag

Output Events (decideDemolish):
- BuildingDemolitionQueued: records the start of the demolition with its duration

Output Events (decideCompleteDemolition, dispatched by automation on Tick):
- BuildingDemolished: applies the level decrease

# Errors

- ErrVillageNotFound: village stream does not exist
- ErrNotVillageOwner: player does not own this village
- ErrMainBuildingTooLow: Main Building is below level 10
- ErrInvalidSlot: slot is not a town building slot (19-40)
- ErrBuildingNotFound: no building exists at this slot
- ErrSlotBusy: slot has a pending construction/upgrade
- ErrDemolitionAlreadyInProgress: another demolition is already running in this village
- ErrDemolitionNotFound: (CompleteDemolitionCommand, CancelDemolitionCommand) demolition id is not pending

# Cancel

CancelDemolitionCommand (player) stops a pending demolition: the village must
exist and be the player's, and the demolition must be pending. It emits
BuildingDemolitionCancelled; the building keeps its level and the village
may start another demolition.
*/
package demolish_building
