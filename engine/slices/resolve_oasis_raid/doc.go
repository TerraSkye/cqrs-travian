/*
Package resolve_oasis_raid fights a raid that reaches an unoccupied oasis:
the raiders meet the oasis's animals and take from its stock.

# Business Rules (ported from Automation::sendunitsComplete, Battle::calculateBattle, Automation::updateORes)

 1. The animals defend with the normal battle (Battle.php:296-335: the
    nature "tribe" has no armoury levels, Automation.php:1053-1070: an
    oasis has no wall, Residence or crannies, and no population, so the
    defender's population is 0 and the morale bonus is the attacker's).
    Only raids reach an oasis (send_troops refuses the rest), so the
    losses are raid losses and the siege engines idle.
 2. The animals as the raid finds them are the last checkpoint's
    (OasisAnimalsSpawned, the previous OasisRaided) grown back by
    support.RegrownAnimals over the NATURE_REGTIME periods since
    (Automation::regenerateOasisTroops, every 12 hours by the installer's
    default), as a calculation.
 3. The stock is the last checkpoint's grown by the oasis production
    (Automation.php:2985-2992: OASIS_*_PRODUCTION per hour, the
    installer's 40 × speed) capped at 800 (support.OasisStock). The
    survivors take what they can carry, split evenly over the resources
    (support.Loot with no cranny: Automation.php:1808-1826 set the cranny
    efficiency to 0 for an oasis), and the oasis loses it
    (Automation.php:2393 modifyOasisResource).
 4. The result is BattleResolved on the oasis's stream (the defender is
    the oasis), as a village's battle, so the attacker's village turns the
    party round with the loot and gets its report, and OasisRaided with
    the animals killed, the loot and the oasis's new checkpoint.
 5. A movement is fought once; an oasis that was never spawned refuses.
 6. Not ported: the hero, oasis conquest and raids on an oasis a village
    holds (Automation.php:1810-1817 took 10% of the owner's stock).
*/
package resolve_oasis_raid
