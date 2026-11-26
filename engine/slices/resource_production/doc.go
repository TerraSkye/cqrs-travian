// Package resource_production implements tick-driven resource production for villages.
//
// The villages_due_production todo list tracks every village's buildings and the last tick
// it produced for; the resource_producer processor dispatches a Command once a village has a
// whole unit of some resource due, which emits ResourcesProduced into the village event
// stream. A tick is one game second (support.SecondsPerTick); production is an hourly rate
// paid out in whole units, with the fraction carried in ResourcesProduced.Carry.
//
// Production rate source: GameEngine/Village.php getWoodProd / getClayProd / getIronProd / getCropProd.
// Field layout data: GameEngine/Database/db_MYSQLi.php addResourceFields().
package resource_production
