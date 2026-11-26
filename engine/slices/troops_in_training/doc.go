/*
Package troops_in_training is a todo list: the troop training batches in flight, keyed by QueueID.

Units finish one at a time, every TicksPerUnit, and a building trains its batches in turn; an item is due whenever a unit is done and not yet recorded.

The troop_training_completion processor works it off. An item is due when its training has finished (EndTick reached).

# Events Consumed

  - TroopTrainingQueued adds a batch
  - TroopTrainingCompleted removes it
  - Tick tracks each world's current tick
  - WorldEnded removes every item of that world
*/
package troops_in_training
