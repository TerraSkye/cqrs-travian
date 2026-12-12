/*
Package battle_reports keeps each player's battle and scout reports, as the
original's berichte.php showed them.

# Business Rules (ported from Automation::sendunitsComplete addNotice, Templates/Notice/1.tpl)

  - BattleResolved: one entry for the attacker and one for the defender,
    with the troops before and the losses per side, the loot, the wall
    and building damage, the slots the catapults hit, and the chiefs'
    line (ChiefMessage: the loyalty lowered from X to Y, the village
    joining the attacker's empire, or why not). A conquest's report goes
    to the previous owner; the village's later reports to the new one
    (VillageConquered).
  - SpyMissionCompleted (legacy notice types 18-21): the attacker always
    gets a report, titled "<attacker> scouts <defender>", with what a
    surviving scout saw: the defender's troops and, by the option sent,
    the resources or the defences (wall, Residence or Palace, crannies);
    a party that died to the last scout reports nothing but its losses.
    The defender only gets the report when its own scouts noticed the
    party (Detected).
*/
package battle_reports
