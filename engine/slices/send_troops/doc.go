/*
Package send_troops sends troops from the Rally Point to another village:
to reinforce it, to attack it, or to raid it.

# Business Rules (ported from a2b.php / Units::procUnits and Generator::procDistanceTime)

 1. Village ownership; a Rally Point at level 1 or higher.
 2. Only the tribe's own units, and no more than are at home.
 3. Attacks and raids go to another village; reinforcements may go to any
    village, including the player's own.
 4. Travel: the slowest unit's speed (fields per hour), raised by the
    Tournament Square beyond 30 fields (+10% per level, T3.6); the
    distance is side-loaded by the page.
 5. ReturnCommand brings survivors and loot home (TroopsReturned); the
    troops_en_route todo list and troop_movement processor send it after
    the battle, with the same travel time.

Catapult targets are gated by the Rally Point level in the original; here
the target building is chosen on the form when catapults are sent.
*/
package send_troops
