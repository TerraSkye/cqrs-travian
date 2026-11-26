/*
Package running_worlds is a todo list: the running worlds with their last tick.

The world_progression processor works it off. An item is due when its tick interval has passed since its last tick.

# Events Consumed

  - WorldCreated adds a world
  - Tick records its last tick and when it happened
  - WorldEnded removes it
*/
package running_worlds
