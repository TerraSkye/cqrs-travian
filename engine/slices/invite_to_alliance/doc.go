/*
Package invite_to_alliance invites a player into an alliance, and
withdraws an invitation.

# Business Rules (ported from Alliance::sendInvite, GameEngine/Alliance.php:222-262,
Alliance::delInvite, Alliance.php:283-297, and Templates/Alliance/invite.tpl)

Command:

 1. The inviter needs the invite permission, opt4 (Alliance.php:226,
    NO_PERMISSION).
 2. A name is required (Alliance.php:228-229, NAME_EMPTY) and must be a
    player of the world (Alliance.php:230-231, NAME_NO_EXIST); the page
    side-loads InviteeID from the alliances read model's player lookup.
 3. Not oneself (Alliance.php:232-233, SAME_NAME).
 4. Not a player the alliance already invited (Alliance.php:234-235,
    Database::getInvitation2: a pending row for that player and alliance).
 5. Not a member of this alliance (Alliance.php:236-237, ALREADY_IN_ALLY)
    nor of any other (Alliance.php:238-239, ALREADY_IN_AN_ALLY);
    InviteeAllianceID is side-loaded from player_alliance.
 6. The invitation is a row until accepted, refused or deleted
    (Database::sendInvitation, Database.php:4316-4322); the legacy sent
    the invitee an IGM "Invitation to Alliance" (Alliance.php:247-259),
    which the messages slice can do from AllianceInvitationSent (see
    INTEGRATION.md).

WithdrawCommand:

 7. A member with opt4 deletes a pending invitation of their alliance
    (Alliance.php:288-290; the del link in invite.tpl:43).

Output: AllianceInvitationSent; AllianceInvitationDeclined with Withdrawn
set.
*/
package invite_to_alliance
