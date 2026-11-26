/*
Package found_village lets a player found a new village with settlers.

# User Story

As a player with a Residence or Palace, I want to send three settlers to a
free tile, so that I get a second village there.

# Business Rules (ported from a2b.php, Technology.php and
Automation::sendSettlersComplete)

 1. Village ownership: only the owner sends settlers.
 2. Expansion slot: a Residence at level 10 allows one village, at level 20
    two; a Palace one at 10, two at 15, three at 20. Each party of settlers
    sent takes a slot (legacy exp1-exp3).
 3. Settlers: three of the tribe's settlers must be at home; they leave with
    the party.
 4. Target: another tile than the village's own. Whether it is a free
    village tile is checked on arrival, as the legacy automation did; the
    page refuses obviously bad targets before sending.
 5. Travel: settlers move 5 fields per hour; the distance is side-loaded by
    the caller, who knows the world's size.
 6. Culture points: the player's total (culture_points read model) must
    reach the threshold for one village more (support.CulturePointsNeeded,
    cp.php), both side-loaded by the page.

The party is a TroopsSent of MovementSettle on the source village's stream,
with the new village's ID as the destination. The settlers_en_route todo
list and the village_founding processor complete it on arrival:
AnnounceCommand on the world's stream emits VillageFounded (the fact the
world's own readers, join_world and session, keep), then SettleCommand on
the new village's stream emits VillageCreated and its level 1 Main
Building, so the village exists like any other. Settlers arriving at a taken tile are lost; the legacy game
returned them, which needs the troop movement domain.

# Events

Input (source village): VillageCreated, BuildingCompleted/Demolished/
Destroyed (Residence and Palace levels), TroopTrainingCompleted (settlers),
TroopsSent (settlers leaving, slots used).

Output: TroopsSent (settle); AnnounceCommand: VillageFounded (world
stream); SettleCommand: VillageCreated, BuildingCompleted (Main Building 1).
*/
package found_village
