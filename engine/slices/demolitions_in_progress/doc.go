/*
Package demolitions_in_progress is a todo list: the demolitions in progress, at most one per village.

The demolition_completion processor works it off. An item is due when its timer has expired (EndTick reached).

# Events Consumed

  - BuildingDemolitionQueued adds a demolition
  - BuildingDemolished removes it
  - Tick tracks each world's current tick
  - WorldEnded removes every item of that world
*/
package demolitions_in_progress
