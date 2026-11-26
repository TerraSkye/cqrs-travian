/*
Package settlers_en_route is a todo list: every party of settlers on its way
to found a village, keyed by the village it will found, with who sends it
and where to, due at its arrival tick.

The village_founding processor works it off. An item is gone once the
village exists (VillageCreated of the new village) or the world ended.

# Events Consumed

  - WorldCreated remembers the world's speed
  - PlayerJoinedWorld remembers a player's username
  - VillageCreated remembers a village's owner and tribe, and removes the
    party that founded it
  - TroopsSent of MovementSettle adds a party
  - Tick tracks each world's current tick
  - WorldEnded removes every item of that world
*/
package settlers_en_route
