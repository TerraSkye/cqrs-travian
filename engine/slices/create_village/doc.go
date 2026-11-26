/*
Package create_village creates a village as its own aggregate.

# User Story

As the village creation automation,
I want to create the capital village of a player who joined a world,
So that the village has a stream of its own, which every village command
(building, training, production) loads.

# Business Rules

  - join_world decides where the player starts, in the world's stream, and
    records the capital's VillageID on PlayerJoinedWorld; this command then
    creates the village in its own stream. The world and the village are
    separate aggregates, so this step is eventually consistent.
  - Creating a village that already exists is idempotent (no-op).

# Events

Input Events (evolve):
- VillageCreated: marks the village as existing

Output Events (decide):
- VillageCreated: the village exists, with its resource field layout
*/
package create_village
