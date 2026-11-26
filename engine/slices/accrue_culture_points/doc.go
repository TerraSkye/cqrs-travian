/*
Package accrue_culture_points records the culture points a player's villages
earn over time, on the player's stream.

The original added sum(village cp) × elapsed / day to the user every ten
minutes (Database::updateVSumField). Here the players_due_culture todo list
tracks each player's rate (the cp per day of every building in their
villages, at the world's speed) and the culture_point_accrual processor
sends a Command once a whole point is due; the fraction is carried in
CulturePointsEarned.Carry, as resource_production carries resources.
*/
package accrue_culture_points
