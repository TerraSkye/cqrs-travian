/*
Package complete_troop_upgrade handles automation completing a Blacksmith
(weapon) or Armoury (armor) upgrade once its EndTick is reached.

# User Story

As the smithy automation,
I want to complete a village's active weapon/armor upgrade once its timer expires,
So that the troop type's combat stats improve village-wide (and retroactively
apply to already-trained units, per T3.6 rules).

# Acceptance Criteria

- Village must exist
- The completed (troop type, upgrade type) must match the currently active upgrade
- Completing an already-applied level is idempotent (no-op)

# Business Rules

  - Mirrors complete_building/complete_research's design: the
    troop_upgrades_in_progress todo list tracks EndTick per (village,
    upgrade type) and the troop_upgrade_completion processor dispatches
    this command once reached.
  - Blacksmith and Armoury run independently — a village may have both a
    weapon and an armor upgrade in flight simultaneously, each tracked
    separately.
  - Idempotency is keyed on "has this level (or beyond) already been
    recorded for this troop type/upgrade type", since there is no QueueID
    (the smithy has no queue depth in this project's model).

# Events

Input Events (evolve):
- VillageCreated: marks village as existing
- TroopUpgradeStarted: marks the relevant smithy as having an active upgrade
- TroopUpgradeCompleted: records the new level, clears the active upgrade

Output Events (decide):
- TroopUpgradeCompleted: records the upgrade's completion

# Errors

- ErrVillageNotFound: village stream does not exist
- ErrNoActiveUpgrade: no upgrade in progress matches (troop type, upgrade type)
*/
package complete_troop_upgrade
