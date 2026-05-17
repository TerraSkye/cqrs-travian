// Package resource_production implements tick-driven resource production for villages.
//
// Each game tick the automation processor calculates the hourly production rate for every
// known village (based on its resource field building types and levels), then dispatches a
// ProduceResources command which emits ResourcesProduced into the village event stream.
//
// Production rate source: GameEngine/Village.php getWoodProd / getClayProd / getIronProd / getCropProd.
// Field layout data: GameEngine/Database/db_MYSQLi.php addResourceFields().
// Tick-to-seconds mapping: SecondsPerTick constant (default 3600 = hourly ticks).
package resource_production
