/*
Package troop_arrival handles troops reaching a village: reinforcements are
stationed there, attacks and raids are fought.

# Business Rules (ported from Automation::sendreinfunitsComplete and sendunitsComplete, Battle::calculateBattle)

  - ReinforceCommand stations the troops (ReinforcementArrived); they
    defend with the village's own troops and keep their home village's
    armour levels.
  - ResolveBattleCommand fights with support.Battle: the attacker's troops
    and weapon levels, tribe and population are side-loaded by the
    troop_movement processor from the troops_en_route read model; the
    village's troops, reinforcements, armour levels, wall, Residence or
    Palace, Stonemason's Lodge, resources, crannies and population come
    from its own stream. The result is persisted in BattleResolved: losses
    per side (TroopsKilled for the village's own troops), the loot
    (ResourcesRaided, beyond the crannies, as much as the survivors carry),
    the wall after the rams (WallDamaged) and the catapult target's level
    (BuildingDestroyed).
  - Scouting, heroes, artifacts and conquest are not fought yet.
*/
package troop_arrival
