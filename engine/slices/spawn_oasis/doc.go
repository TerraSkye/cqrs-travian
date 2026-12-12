/*
Package spawn_oasis starts an oasis's stream with the animals that hold
it.

# Business Rules (ported from var/db/datagen-oasis-troops-regen.sql and Database::regenerateOasisUnits)

 1. The legacy rolled every oasis's animals at the installation, by the
    oasis type (datagen-oasis-troops-regen.sql:107-549: a +25% lumber
    oasis gets 5-14 wild boars, 0-4 wolves and 0-4 bears, and so on,
    support.OasisAnimalRanges), and its odata row started with 800 of
    every resource (:59-72). Here an oasis's stream starts when the first
    raid reaches it: the troop_movement processor side-loads the animals
    (support.InitialOasisAnimals, rolled from the world's seed and the
    tile's id, so the map's tile page shows the same animals before the
    stream exists), the tile and the world's speed.
 2. The command is idempotent: an oasis already spawned stays as it is.
 3. The layout must be an oasis one (1-12) and the animals cannot be
    empty: every oasis type spawns at least its first animal.
*/
package spawn_oasis
