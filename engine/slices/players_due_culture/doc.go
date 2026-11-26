/*
Package players_due_culture is a todo list: every player, with the culture
points per day their villages' buildings earn (at the world's speed), the
last tick paid for and the fraction carried since.

The culture_point_accrual processor works it off. A player is due once at
least MinAccrualInterval ticks have passed since the last payout and a whole
point is earned, as the original recounted every ten minutes.

# Events Consumed

  - WorldCreated remembers the world's speed
  - PlayerJoinedWorld adds the player
  - VillageCreated assigns a village to its player
  - BuildingCompleted, BuildingDemolished, BuildingDestroyed change a village's cp per day
  - CulturePointsEarned records the tick paid for and the carry
  - Tick tracks each world's current tick
  - WorldEnded removes every item of that world
*/
package players_due_culture
