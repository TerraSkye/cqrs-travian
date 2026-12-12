/*
Package alliances is the read model of a world's alliances: tag, name,
description and notice, the members with their positions, permissions,
population and villages, the pending invitations, the diplomacy rows and
the alliance news, as allianz.php and Templates/Alliance/*.tpl showed them.

It folds every alliance stream (AllianceCreated, AllianceRenamed,
AllianceDescriptionUpdated, AllianceInvitationSent/Accepted/Declined,
AllianceMemberJoined/Left/Kicked, AllianceRoleChanged,
AllianceDiplomacyChanged, AllianceDisbanded) and, for the figures the
legacy read from the users and vdata tables, PlayerJoinedWorld (usernames)
and VillageCreated / BuildingCompleted / BuildingDemolished /
BuildingDestroyed (population per member via support.Population, as
culture_points folds buildings; villages per member; the highest Embassy
per player).

Derived as the legacy did:

  - Points are the members' population (overview.tpl:18-24, getVSumField
    pop); Rank is the position among the world's alliances by points
    (Ranking::getAllianceRank); the member list is by population
    (Database::getAllMember, Database.php:5992).
  - MaxMembers is the leader's Embassy capacity (Automation::updateMax,
    Automation.php:4014-4040; support.AllianceCapacity), so it follows
    the leader's buildings and a change of leader.
  - News lines are the legacy insertAlliNotice texts (Alliance.php:246,
    273, 291, 314, 369, 395, 418, 439, 467, 572, 592-600), newest first.
  - The diplomacy split into own offers, foreign offers and existing
    relationships (chgdiplo.tpl:83-159).

Queries: Query (one alliance), ByTagQuery (Database::getAllianceID),
ListQuery (the ranking, the tags and names in use, the count for the
welcome message's %ALLI%), InvitationsQuery (a player's pending
invitations, Database::getInvitation) and PlayerQuery (a username in a
world, for the invitation form).
*/
package alliances
