/*
Package settlers_en_route is a todo list: every party of settlers on its way
to found a village, keyed by the village it will found, with who sends it
and where to, due at its arrival tick; and, when the tile was taken, on
its way back, due when it is home.

The village_founding processor works it off. An item is gone once the
village exists (VillageCreated of the new village), the party is home
(TroopsReturned of its movement) or the world ended.

# Events Consumed

  - PlayerJoinedWorld remembers a player's username
  - VillageCreated remembers a village's owner and tribe, and removes the
    party that founded it
  - VillageConquered moves a village to its new owner and tribe
  - TroopsSent of MovementSettle adds a party
  - SettlersTurnedBack turns a party around, due at its arrival home
  - TroopsReturned removes a party that is home
  - Tick tracks each world's current tick
  - WorldEnded removes every item of that world
*/
package settlers_en_route
