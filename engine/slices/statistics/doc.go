// Package statistics is the read model behind the statistics pages
// (statistiken.php, Templates/Ranking/*.tpl, GameEngine/Ranking.php): per
// world, every player's name, tribe, villages, population, attack and
// defence points, and their rank in each ranking.
//
// Where the figures come from (legacy source in TravianZ, T3.6):
//
//   - Population and villages: SUM(vdata.pop) and COUNT(vdata.wref) per
//     owner (Ranking.php:224-233). Here a village's population is the sum
//     of support.Population over its buildings, moved on every
//     BuildingCompleted/Demolished/Destroyed; a VillageCreated adds the
//     village and its fields at level 0, a VillageConquered moves it to
//     the new owner.
//   - Attack points (users.apall): on every attack worked off by
//     sendunitsComplete, the attacker earns the upkeep ('pop' in
//     unitdata.php) of every defending unit killed, the village's own and
//     the reinforcements' alike (Automation.php:1711-1726, booked at
//     1758-1762). Defence points (users.dpall): the attacked village's
//     owner earns the upkeep of every attacking unit killed
//     (Automation.php:1734-1737, booked at 1752-1756). Both are read from
//     BattleResolved's troops before and after. The six points for a dead
//     hero (1727-1728, 1739) are not modelled, nor are alliance points
//     (1764-1774).
//   - Raided resources (users.RR): the loot the attacker's troops carry
//     home (Automation.php:2397); here BattleResolved.ResourcesLooted.
//
// Ordering (Ranking.php): population totalpop DESC, totalvillages DESC,
// userid DESC (244); attack apall DESC, pop DESC, userid DESC (384);
// defence dpall DESC, pop DESC, userid DESC (428); the per-tribe lists
// (procRankRaceArray, 296-361) are the population order filtered by tribe
// and numbered from 1. userid DESC is a newest-account-first tie-break;
// the order players were first seen stands in for the auto-increment id.
// Only players who joined the world (PlayerJoinedWorld) are ranked, as
// the legacy listed only users with a tribe (265-266).
//
// Paging (Ranking.php getStart, 163-178): a page holds 20 ranks; the page
// shown is the one holding the viewer's own rank (118-121), or the rank
// given (?rank=, 133-135, clamped to the last rank, 168-170), or the rank
// of the player called ?name= (136-138, searchRank 200-215: exact name).
// That rank's row gets class="hl" (overview.tpl:40). A name that is not
// found prints "The user "x" does not exist." and highlights nothing
// (overview.tpl:2-7). Back/forward links: ranksearch.tpl:18-26.
//
// Top 10 (player_top10.tpl): the boxes show the week's points (ap, dp,
// RR: WeekAttack, WeekDefence, RaidedResources, reset to 0 by the weekly
// medals, MedalsAwarded, Automation.php:4489), ordered points DESC, id
// DESC (player_top10.tpl:9, 70, 176); award_medals takes its top 10s
// from them. The
// climbers box (clp) needs rank snapshots and stays empty.
//
// Village ranking (?id=2): getVRanking (Database.php:5940-5944) lists
// every village of a player with a tribe; the legacy then multisorts by
// x, y, pop (Ranking.php:465), which is a bug (the page is "The largest
// villages"); this port orders by population DESC, name ASC.
//
// Ranks are recomputed at the first query after a change, not per tick.
package statistics
