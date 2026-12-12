/*
Package start_troop_upgrade handles a player starting a Blacksmith (weapon)
or Armoury (armor) upgrade for a troop type.

# User Story

As a player,
I want to upgrade a troop type's weapon or armor level,
So that my units hit harder or survive longer in combat.

# Acceptance Criteria

  - Player must own the village
  - Troop type must belong to the player's tribe and be upgradeable (expansion
    units — Chief, Settler — have no weapon/armor track)
  - Troop type must be researched, unless it's the tribe's basic unit
    (TroopType % 10 == 1), which needs no research
  - The Blacksmith and Armoury are independent queues, each processing one
    upgrade at a time
  - The new level cannot exceed the relevant smithy's own building level
  - Resources are deducted immediately upon starting

# Business Rules (ported from GameEngine/Technology.php upgradeSword/upgradeArmour, GameEngine/Data/resdata.php)

 1. Blacksmith (weapon/attack) and Armoury (armor/defence) are separate
    buildings with separate queues (see EVENTMODELING.md "CORRECTION:
    Blacksmith vs Armoury" — there is no single "Smithy").

 2. This project does not model the Plus-account extra queue depth (legacy:
    up to 2 concurrent upgrades with Plus, vs 1 without) — consistent with
    queue_building's existing simplification, only one upgrade may be in
    progress per smithy at a time.

 3. Cost and duration for a given troop type's upgrade are looked up from
    the SAME per-unit table regardless of whether it's a weapon or armor
    upgrade — this mirrors the legacy source exactly (both upgradeSword and
    upgradeArmour read `$ab{unit}`), which is presumably a simplification in
    the original game rather than a design choice, but is ported faithfully.

 4. Upgrade level is capped at the smithy's own building level (cannot
    upgrade a unit's weapon past Blacksmith level N), and at
    data.MaxTroopUpgradeLevel (20) overall.

# Events

Input Events (evolve):
- VillageCreated: marks village as existing, sets owner, tribe, initial resources
- ResourcesConsumed/Received (and every slot, troop and guest event): evolve the embedded economy.Village, which settles the production to each event's tick
- BuildingCompleted: tracks Blacksmith/Armoury levels
- BuildingDemolished: tracks Blacksmith/Armoury levels after a demolition
- ResearchCompleted: tracks which troop types are researched
- TroopUpgradeStarted: marks the relevant smithy as busy
- TroopUpgradeCompleted: clears the busy flag, records the new level

Output Events (decide):
- TroopUpgradeStarted: records the new upgrade with cost, start/end tick
- ResourcesConsumed: records the immediate resource deduction

# Errors

- ErrVillageNotFound: village stream does not exist
- ErrNotVillageOwner: player does not own this village
- ErrInvalidTroopType: troop type is not upgradeable (or unrecognised)
- ErrWrongTribe: troop type does not belong to player's tribe
- ErrNotResearched: troop type must be researched first
- ErrAlreadyMaxLevel: troop type is already at level 20
- ErrUpgradeCapReached: smithy level does not permit a further upgrade
- ErrUpgradeAlreadyInProgress: another upgrade is running at this smithy
- ErrInsufficientResources: village lacks the required resources
*/
package start_troop_upgrade
