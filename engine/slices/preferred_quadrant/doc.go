/*
Package preffered_quadrant provides a read projection that tracks each player's
preferred map quadrant for spawn placement.

This is a query-side projection (no commands, no events emitted). It records the
quadrant a player has indicated so that the join_world command handler can pass the
correct sector to spawnable_tiles_collection when looking for a free spawn tile.

# User Story

As a player registering for the game,
I want to choose which corner of the map I start in,
So that I can coordinate with alliance members or avoid certain opponents.

# What Is a Preferred Quadrant

The game map is divided into four quadrants around the centre (0, 0):
  - NW: x ≤ 0, y ≥ 0  (upper-left)
  - NE: x ≥ 0, y ≥ 0  (upper-right)
  - SW: x ≤ 0, y ≤ 0  (lower-left)
  - SE: x ≥ 0, y ≤ 0  (lower-right)
  - Random: no preference; the engine picks any available quadrant

# Business Rules

 1. A player's preferred quadrant is recorded at account creation or registration time.
 2. Preference is a hint, not a guarantee: if the preferred quadrant has no valid spawn
    tiles in the current ring, the engine falls back to other quadrants automatically
    (see spawnable_tiles_collection for the fallback order).
 3. Quadrant preference applies only to the initial capital village; subsequent village
    expansions are not constrained by this preference.

# Spawn Behaviour Impact

join_world reads this projection before requesting a tile from
spawnable_tiles_collection. The quadrant value is passed directly to
FindSpawnableTile so the tile search begins in the player's preferred sector.

# Events Consumed

  - PlayerJoinedWorld: records which quadrant was selected at join time (if embedded
    in the event) or defaults to Random if no preference was expressed

# Query

PreferredQuadrant(playerID uuid.UUID) returns the stored Quadrant for that player,
or QuadrantRandom if none has been recorded.
*/
package preffered_quadrant
