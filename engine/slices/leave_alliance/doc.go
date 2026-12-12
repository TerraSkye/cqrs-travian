/*
Package leave_alliance lets a member quit their alliance.

# Business Rules (ported from Alliance::quitally, GameEngine/Alliance.php:509-575,
Templates/Alliance/quitalli.tpl and Database::deleteAlliance, Database.php:3169-3182)

 1. Only a member quits (the options tab is the alliance's own).
 2. The legacy asked for the password again (Alliance.php:512-515,
    quitalli.tpl:69-79); the port's session has no password to check, so
    the form keeps the field and the rule is left out.
 3. A founder (legacy alidata.leader) leaving an alliance with other
    members must name a replacement (Alliance.php:519-526, "Founder was
    not selected.") who is a member and not themselves (Alliance.php:
    533-544, "Invalid founder."). The form only lists members whose
    Embassy reaches max(3, ceil(20/60 × members)) (quitalli.tpl:43-49,
    Database::getMinEmbassyLevel, Database.php:4897-4909); the page
    side-loads the chosen member's Embassy level and the command enforces
    it. The replacement gets every permission and the title "Alliance
    Leader" (Alliance.php:547-551); the legacy also sent them an IGM
    (Alliance.php:555-566, see INTEGRATION.md).
 4. Leaving removes the member and their permissions (Alliance.php:
    568-569); when nobody is left the alliance is deleted
    (Alliance.php:571, Database.php:3169-3182) — AllianceDisbanded.

The source has no disband command: an alliance ends when its last member
leaves or is kicked.

Output: AllianceMemberLeft (NewLeaderID when the founder handed over),
then AllianceDisbanded when the alliance is empty.
*/
package leave_alliance
