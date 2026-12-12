/*
Package send_troops sends troops from the Rally Point to another village:
to reinforce it, to attack it, to raid it, or to scout it.

# Business Rules (ported from a2b.php / Units::procUnits and Generator::procDistanceTime)

 1. Village ownership; a Rally Point at level 1 or higher. A conquered
    village (VillageConquered) obeys its new owner and trains that
    owner's tribe.
 2. Only the tribe's own units, and no more than are at home.
 3. Every mission goes to another village (Units.php:196-197 refused the
    village the troops are in, whatever the mission); reinforcements may
    go to any other village, the player's own included.
 4. Travel: the slowest unit's speed (fields per hour), raised by the
    Tournament Square beyond 30 fields (+10% per level, T3.6); the
    distance is side-loaded by the page.
 5. Scouting (MovementSpy, legacy attack type 1): only scouts (Equites
    Legati, Scout, Pathfinder) go; ScoutOption says what they look for,
    resources (the legacy default, "spy" 1) or defences (2). The refusal
    of a mixed party (ErrOnlyScouts) is this port's: the legacy form made
    the mission a scouting one only when nothing but scouts was ticked
    (Templates/a2b/attack.tpl:17-24) and sent a mixed party as a normal
    attack.
 6. Catapult targets (Units::procUnits, support.CatapultTargetAllowed):
    with a Rally Point below 3 catapults only hit at random; from 3 the
    Warehouse, Granary, Great Warehouse, Great Granary and Wonder may be
    chosen (Units.php:315-319 marks 1-37 invalid but 10 and 11); from 5
    also the fields and the production buildings; from 10 everything but
    the Cranny, the walls, the Stonemason's Lodge, the Trapper and the
    Horse Drinking Trough (Units.php:316, ctar > 40). A target needs
    catapults in the party. A Teuton village with a Brewery cannot aim
    its catapults (Units.php:347-369 reset ctar1 to 0 and ctar2 to 99,
    random), though two random rows still fire. A second target
    (TwoCatapultRows) needs the Rally Point at 20 and at least 20
    catapults; each row then does half the damage. The legacy silently
    reset a disallowed choice to random; here the command refuses it, so
    the form only offers what the Rally Point allows.
 7. Raids ignore the catapult target: siege engines idle in a raid.
 8. ReturnCommand brings survivors and loot home (TroopsReturned); the
    troops_en_route todo list and troop_movement processor send it after
    the battle, with the same travel time.
 9. RecordConquestCommand (ConquestCompleted) records that a chief attack
    took its target: the party does not return, one chief settled there
    and the rest stay as the conquered village's reinforcement, and the
    village has used an expansion slot (legacy exp1-exp3; found_village
    counts it).
 10. An unoccupied oasis (TargetIsOasis, TargetVillageID its oasis id from
    the world_map tile query) takes only a raid: a2b.php:53-59 disabled
    the reinforcement and the normal attack for an unconquered oasis and
    Units::checkErrors refused them (ErrOasisRaidOnly). The party reaches
    the oasis's stream (resolve_oasis_raid) and comes back as from a
    village.
*/
package send_troops
