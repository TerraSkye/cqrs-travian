/*
Package buildings_under_construction is a todo list: the buildings under construction, at most one per village queue (resource fields, buildings).

The building_completion processor works it off. An item is due when its construction has finished (EndTick reached).

# Events Consumed

  - BuildingQueued adds a building
  - BuildingCompleted and BuildingCancelled remove it
  - Tick tracks each world's current tick
  - WorldEnded removes every item of that world
*/
package buildings_under_construction
