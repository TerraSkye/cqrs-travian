/*
Package cancel_building handles a player cancelling a queued building upgrade
or new construction before it completes.

# User Story

As a player,
I want to cancel an item in my build queue,
So that I can recover the majority of the resources I spent if I change my mind.

# Acceptance Criteria

- Player must own the village
- The queue item must exist and still be pending (not completed, not already cancelled)
- Cancellation is allowed at any time before completion (no time window restriction)
- Resources are refunded at a flat percentage of the original cost

# Business Rules (verified T3.6 rule, see EVENTMODELING.md)

 1. New construction (toLevel == 1): 100% refund, wasNewBuilding: true.
    The queued slot reverts to unbuilt (level 0) — since BuildingQueued never
    incremented the building's level, no additional "revert" event is needed.

 2. Upgrade (toLevel > 1): 75% refund (25% loss penalty, anti resource-hiding),
    wasNewBuilding: false. Building remains at its current (pre-upgrade) level.

 3. Refund is a flat percentage of resourceCost — NOT time-based, NOT
    level-difference-based. An earlier time-proportional refund model was
    considered and discarded as incorrect for T3.6.

Legacy source studied: GameEngine/Building.php removeBuilding() and
GameEngine/Database.php removeBuilding()/addBuilding(). The legacy engine's
refund logic is entangled with "Plus" multi-item queue continuation (the
loopcon/master bookkeeping) which this project's queue_building slice does
not yet model (queue capacity here is always 1 item per track). The verified
T3.6 percentage-refund rule from EVENTMODELING.md is used instead, since it
is the confirmed ground truth and is independent of that queue-depth detail.

# Events

Input Events (evolve):
- VillageCreated: marks village as existing, sets owner
- BuildingQueued: records the queue item (slot, type, toLevel, cost) as pending
- BuildingCompleted: removes the queue item from pending (can no longer cancel)
- BuildingCancelled: removes the queue item from pending (idempotency guard)

Output Events (decide):
- BuildingCancelled: records the cancellation with refund amount, refund rate, wasNewBuilding
- ResourcesReceived: credits the refunded resources back to the village

# Errors

- ErrVillageNotFound: village stream does not exist
- ErrNotVillageOwner: player does not own this village
- ErrQueueItemNotFound: queue item does not exist, or is no longer pending
*/
package cancel_building
