/*
Package troop_arrival handles troops reaching a village: reinforcements are
stationed there, scouts look around, attacks and raids are fought, and
chiefs lower the loyalty until the village changes hands.

# Business Rules (ported from Automation::sendreinfunitsComplete and sendunitsComplete, Battle::calculateBattle and getDataDefScout, Automation::loyaltyRegeneration)

  - ReinforceCommand stations the troops (ReinforcementArrived); they
    defend with the village's own troops and keep their home village's
    armour levels.
  - ScoutCommand (legacy attack type 1) fights with support.Scouting:
    only the village's and its reinforcements' scouts defend (20 each,
    raised by their armour level, by the wall and by 10), the party
    attacks with 35 per scout raised by its weapon level and Brewery, and
    loses min((defence × morale / attack)^1.5, 1) of itself when the
    defender has scouts at all, nothing otherwise; the defender loses
    nothing. SpyMissionCompleted keeps what a surviving scout saw: the
    defender's troops (own and stationed) and, by the option sent, the
    resources in stock or the defences (wall, Residence or Palace levels,
    the crannies' capacity, doubled for Gauls). A party that died to the
    last scout reports nothing.
  - ResolveBattleCommand fights with support.Battle: the attacker's troops
    and weapon levels, tribe, Brewery and the players' populations are
    side-loaded by the troop_movement processor from the troops_en_route
    read model; the village's troops, reinforcements, armour levels, wall,
    Residence or Palace, Stonemason's Lodge, resources, crannies and
    celebration come from its own stream. The result is persisted in
    BattleResolved: losses per side (TroopsKilled for the village's own
    troops), the loot (ResourcesRaided, beyond the crannies, as much as
    the survivors carry), the wall after the rams (WallDamaged).
  - Catapults (Automation::sendunitsComplete, resolveCatapultsDestruction):
    only in a normal attack. The row's target is a slot of the chosen
    building type that still stands; when none does, or the target is
    random, any standing building but the wall; the side-loaded roll picks
    among them (CatapultTargets and CatapultRolls in BattleResolved). Two
    rows each do half the damage (BuildingDestroyed per hit).
  - Chiefs (Senator, Chief, Chieftain) surviving a normal attack lower the
    loyalty, ChiefOutcome in BattleResolved telling why not when they do
    not: nothing in a raid; the attacker needs the culture points for one
    village more (support.CulturePointsNeeded), a free expansion slot in
    the attacking village, and a target that is neither a capital nor its
    owner's last village; the target's Residence or Palace must be gone
    (after this attack's catapults). Each surviving chief takes its
    side-loaded roll (Romans 20-30, others 20-25) off the loyalty, +5 with
    a great celebration in the attacking village, −5 with one in the
    target, divided by the morale bonus, halved for Teutons with a
    Brewery (support.LoyaltyReduction); LoyaltyChanged persists the rolls.
  - Loyalty starts at 100 and regenerates one point per hour per level of
    the Residence or Palace (support.LoyaltyRegenerated), up to 100; it is
    worked out when a chief arrives, from the last LoyaltyChanged and the
    level standing then. The legacy ran the regeneration periodically with
    the level of the moment; this port applies the current level to the
    whole interval.
  - At loyalty 0 the village is conquered (VillageConquered): it belongs
    to the attacker with the attacker's tribe, loyalty 0, no troops of
    its own (the reinforcements stationed in it stay: Automation.php
    :2001-2003 only dropped the ones it had sent elsewhere), no armour
    upgrades, no research, no smithy upgrades and an empty training queue (EVENTMODELING_CORRECTIONS.md #4: the
    queues are cancelled). The wall is destroyed (WallDamaged); when the
    attacking player's population exceeds the defender's every building
    loses a level and the tribe buildings (Brewery, Trapper, Horse
    Drinking Trough) vanish (BuildingDestroyed per slot). One chief
    settles there; the other survivors stay as the village's
    reinforcement from the attacker's village (ReinforcementArrived) and
    the attacking village records the conquest (send_troops
    .RecordConquestCommand) instead of a return.
  - Heroes, artifacts and traps are not fought yet; the expansion slot
    of the village that founded the conquered one is not freed. Raids on
    unoccupied oases are resolve_oasis_raid's.
*/
package troop_arrival
