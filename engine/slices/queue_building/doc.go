/*
Package queue_building handles queuing a building upgrade or new construction in a village.

# User Story

As a player,
I want to queue a building upgrade or construct a new building,
So that my village can grow stronger over time.

# Acceptance Criteria

- Player must own the village
- Village must have sufficient resources to pay the construction cost
- The build queue must not be full
- Building must not already be at maximum level
- Queuing deducts resources immediately

# Business Rules

 1. Village Ownership
    - Only the owning player can queue buildings in their village

 2. Resource Requirement
    - Resources are deducted immediately upon queuing
    - If resources are insufficient, the command is rejected

 3. Queue Capacity
    - Gauls and Teutons: 1 concurrent build job total
    - Romans: 1 concurrent job for resource fields (slots 1-18) AND
    1 concurrent job for buildings (slots 19-40) simultaneously
    - The waiting loop (Building::canBuild code 9): with a running Plus
    account (side-loaded, Command.Plus) or for the Wonder of the World a
    full track takes one more job, one per village; it starts when the
    job ahead is done (for Romans the job of its track, for the others
    the job at work: BuildingQueued.StartTick and WaitsFor), paid now;
    on a slot already in the queue it builds the level after. Legacy's
    extra 60/SPEED seconds between the two is left out. Cancelling the
    job ahead moves it up (cancel_building, BuildingRescheduled)

 4. Maximum Level
    - Each building type has a maximum level from the building data table
    - Cannot queue an upgrade beyond maximum level

 5. Slot Range
    - Slots 1-18: resource fields (Woodcutter, ClayPit, IronMine, Cropland)
    - Slots 19-40: town buildings

# Events

Input Events (evolve):
  - VillageCreated: marks village as existing, sets owner, tribe, initial resources
  - ResourcesConsumed/Received (and every slot, troop and guest event): evolve the
    embedded economy.Village, which settles the production to each event's tick;
    the cost is checked against Stock(CurrentTick) with the side-loaded Plus bonus
  - BuildingQueued: adds the job to the queue
  - BuildingCompleted: updates building level, takes the job out of the queue
    (a building completed without a job, such as a new village's Main
    Building, only sets the level)
  - BuildingCancelled: decrements queue count, refunds resources

Output Events (decide):
  - BuildingQueued: records the queued upgrade with cost and duration in
    ticks (support.TicksFor of the seconds support.BuildDuration gives:
    the table time, shortened by the Main Building, five times as long
    without one)
  - ResourcesConsumed: records the immediate resource deduction

# Errors

- ErrVillageNotFound: village stream does not exist
- ErrNotVillageOwner: player does not own this village
- ErrInvalidSlot: slot number is out of range (1-40)
- ErrInvalidBuildingType: building type not recognised
- ErrInsufficientResources: village lacks the required resources
- ErrQueueFull: no free queue slot available for this track
- ErrAlreadyMaxLevel: building is already at maximum level
*/
package queue_building
