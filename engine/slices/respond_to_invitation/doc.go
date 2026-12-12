/*
Package respond_to_invitation accepts or refuses an alliance invitation
from the Embassy page.

# Business Rules (ported from Alliance::acceptInvite, GameEngine/Alliance.php:301-331,
Alliance::rejectInvite, Alliance.php:267-280, and Templates/Build/18.tpl:35-57)

AcceptCommand:

 1. The invitation must be pending and addressed to the player
    (Alliance.php:305).
 2. The player is in no alliance (Alliance.php:304: only when
    $session->alliance == 0); MemberOfAllianceID is side-loaded from
    player_alliance.
 3. The Embassy page only offers the join table from Embassy level 1
    (18.tpl:35); EmbassyLevel is side-loaded by the page.
 4. The alliance has room: members < max (Alliance.php:306-309, else
    "The alliance can contain only N members at this moment",
    Alliance.php:321). max is the leader's Embassy capacity, kept current
    by Automation::updateMax (Automation.php:4014-4040) on every Embassy
    change; the page side-loads MaxMembers from the alliances read model,
    which computes it from the leader's highest Embassy
    (support.AllianceCapacity).
 5. The new member has no permissions and no title (Alliance.php:312).

DeclineCommand:

 6. The invitation must be pending and addressed to the player
    (Alliance.php:270); the row is removed.

Output: AllianceInvitationAccepted + AllianceMemberJoined;
AllianceInvitationDeclined.
*/
package respond_to_invitation
