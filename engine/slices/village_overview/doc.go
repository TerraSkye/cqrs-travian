// Package village_overview keeps the read model behind the village pages:
// dorf1 (resource fields) and dorf2 (village centre). It is a STATE_VIEW
// slice: one Village per VillageID with its stock of resources, its storage
// capacity, its hourly production, the building in each of its 40 slots and
// the construction queue.
//
// The legacy client read all of this from the vdata and fdata tables
// (Templates/field.tpl, res.tpl, production.tpl, dorf2.tpl); here it is
// built from the events of the village:
//
//   - VillageCreated starts the village with 750 of each resource and the
//     resource field layout of its tile at level 0, as addVillage did.
//   - ResourcesReceived, ResourcesConsumed and ResourcesRaided move the
//     stock, each after the embedded economy.Village has settled the
//     production up to the event's tick; the query settles it to the
//     current tick with the player's Plus bonus (folded in from
//     PlusAccountActivated). A stock never exceeds the storage capacity,
//     as Village.php capped it.
//   - BuildingQueued puts a job in the queue and marks the slot as being
//     upgraded; BuildingCompleted and BuildingCancelled take it out again.
//   - BuildingCompleted, BuildingDemolished and BuildingDestroyed set the
//     slot's level; a town building at level 0 leaves an empty slot.
//   - BuildingDemolitionQueued records the demolition in progress, which
//     the Main Building page shows, until BuildingDemolished ends it.
//   - TroopTrainingQueued and TroopTrainingCompleted keep the training
//     batches and the troops at home; ResearchCompleted the researched
//     units, which decide what a Barracks, Stable or Workshop page offers.
//   - ResearchStarted and TroopUpgradeStarted/Completed keep the Academy's
//     research and the smithies' upgrades and levels.
//   - MerchantsSent/Arrived/Returned keep the trades from and to the
//     village, so the Marketplace knows its free merchants.
//   - TroopsSent takes the troops that left; a settling party counts as a
//     used expansion slot until VillageFounded names the village it made.
//
// The ui package renders the pieces of this read model the screens compose.
package village_overview
