/*
Package villages_due_production is a todo list: every village, with its buildings, the last tick it produced for and the fraction carried since.

The resource_producer processor works it off. An item is due when at least MinProductionInterval ticks have passed since it last produced and a whole unit of some resource is to be paid. A tick is one game second; the hourly rate is net of the population's crop.

# Events Consumed

  - VillageCreated adds a village
  - BuildingCompleted, BuildingDemolished, BuildingDestroyed update its buildings
  - ResourcesProduced records the tick it produced for and the carry
  - Tick tracks each world's current tick
  - WorldEnded removes every item of that world
*/
package villages_due_production
