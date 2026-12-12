/*
Package player_alliance is the read model of a player's alliance
membership: the alliance they are in, their permission bits (legacy
ali_permission opt1..opt8) and title, and whether they lead it — what the
legacy kept in users.alliance and Database::getAlliPermissions, and every
page read as $session->alliance and $alliance->userPermArray.

Folded from the alliance streams: AllianceCreated (the founder leads),
AllianceMemberJoined, AllianceRoleChanged, AllianceMemberLeft and
AllianceMemberKicked (with the leader handing over through NewLeaderID);
WorldEnded forgets the world.

Commands side-load it: create_alliance and respond_to_invitation refuse a
player who is already in an alliance, invite_to_alliance refuses an
invitee who is.
*/
package player_alliance
