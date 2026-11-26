/*
Package troop_upgrades_in_progress is a todo list: the smithy upgrades in progress, at most one per village and upgrade type.

The troop_upgrade_completion processor works it off. An item is due when its EndTick is reached.

# Events Consumed

  - TroopUpgradeStarted adds an upgrade
  - TroopUpgradeCompleted removes it
  - Tick tracks each world's current tick
  - WorldEnded removes every item of that world
*/
package troop_upgrades_in_progress
