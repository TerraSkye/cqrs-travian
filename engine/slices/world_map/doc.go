/*
Package world_map is a read-only projection of a world's map: its tile
geometry (World), generated tile layout (Map), and which villages sit where.

# Queries

  - Query{WorldId}: the raw *world.World geometry (size only) — pre-existing,
    used by join_world/join_verified_users for spawn placement.
  - ClusterQuery{WorldID, X, Y, Zoom}: an enriched, zoom×zoom square of tiles
    centered on (X, Y), each carrying whatever village sits on it, if any.
    Used by the karte screen.
  - VillageLocationQuery{WorldID, VillageID}: resolves a village's coordinate
    — used to center karte on the player's active village.

# Events Consumed

  - WorldCreated: builds the World geometry and generates the tile Map from the same seed
  - WorldEnded: discards all state for that world
  - PlayerJoinedWorld: resolves PlayerID -> Username (VillageCreated/Founded only carry PlayerID)
  - VillageCreated / VillageFounded: records the village at its coordinate

Village removal on VillageDestroyed is not handled — that event carries no
coordinate, matching the same limitation already noted in
spawnable_tiles_collection and session.
*/
package world_map
