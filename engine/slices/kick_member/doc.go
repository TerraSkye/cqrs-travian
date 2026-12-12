/*
Package kick_member expels a member from an alliance.

# Business Rules (ported from Alliance::kickAlliUser, GameEngine/Alliance.php:454-479,
and Templates/Alliance/kick.tpl)

 1. The kicker needs the kick permission, opt2 (Alliance.php:458,
    NO_PERMISSION).
 2. The player must be a member of the kicker's alliance
    (Alliance.php:460-461, USER_NOT_IN_YOUR_ALLY).
 3. Not oneself: the form omits the kicker (kick.tpl:27) and the handler
    does nothing for them (Alliance.php:462).
 4. The member loses their alliance and permissions (Alliance.php:
    463-464). The leader can be kicked by anyone with opt2; then the
    member with the most population becomes leader with every
    permission (Alliance.php:468-474, Database::getAllMember2 →
    getAllMember ordered by population, Database.php:5983-5997); the
    page side-loads that member as SuccessorID.
 5. The legacy called deleteAlliance (Alliance.php:465), which only
    removes an alliance without members; a kick never empties one, since
    the kicker stays.

Output: AllianceMemberKicked (NewLeaderID when the leader was kicked).
*/
package kick_member
