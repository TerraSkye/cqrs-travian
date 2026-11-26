/*
Package complete_troop_training handles automation completing a queued troop
training batch once its timer expires.

# User Story

As the training queue automation,
I want to complete a queued training batch once its total training time has elapsed,
So that the trained units become available in the village.

# Acceptance Criteria

- Village must exist
- The batch must currently be pending (queued, not yet completed)
- Completing an already-completed batch is idempotent (no-op)

# Business Rules

 1. This slice mirrors complete_building's design exactly: the
    troops_in_training todo list tracks endTick per queued batch and the
    troop_training_completion processor dispatches this command once the
    tick is reached; the command itself simply validates
    and emits the completion — it does not compute timing.

 2. Duration is per-unit (TroopTrainingQueued.DurationTicks); the total
    batch duration used by the todo list is DurationTicks * Amount. The
    units complete one by one: each command records the units done since the last, in one TroopTrainingCompleted event per step, until the batch is empty
    rather than unit-by-unit. (EVENTMODELING.md describes production
    training as completing "one-by-one, sequential within a queue" at the
    legacy/UI level; this project models the queued batch as a single
    atomic unit of work, consistent with how complete_building resolves an
    entire queued upgrade in one BuildingCompleted event rather than
    per-sub-step events. Revisit if per-unit granularity becomes required,
    e.g. for a "next unit ETA" read model.)

 3. Unlike complete_building's per-track (field/building) single-job model,
    queue_troops places no cap on concurrent batches per building slot, so
    any number of batches may be in flight per village at once — the
    todo list tracks jobs by QueueID globally rather than one-per-track.

# Events

Input Events (evolve):
- VillageCreated: marks village as existing
- TroopTrainingQueued: records the pending batch (troop type, amount)
- TroopTrainingCompleted: removes the batch from pending (idempotency guard)

Output Events (decide):
- TroopTrainingCompleted: records the batch's arrival in the village

# Errors

- ErrVillageNotFound: village stream does not exist
- ErrNotInQueue: QueueID is not a pending training batch
*/
package complete_troop_training
