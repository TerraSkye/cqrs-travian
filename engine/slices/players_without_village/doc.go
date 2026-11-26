/*
Package players_without_village is a todo list: the players that joined a world and have no capital village yet.

The village_creation processor works it off. An item is due as soon as it is listed.

# Events Consumed

  - PlayerJoinedWorld adds a player, with the VillageID of their capital
  - VillageCreated removes them
  - WorldEnded removes every item of that world
*/
package players_without_village
