/*
Package complete_research handles automation completing Academy research
once its EndTick is reached.

# User Story

As the research automation,
I want to complete a village's active research once its timer expires,
So that the researched troop type becomes trainable.

# Acceptance Criteria

- Village must exist
- The completed troop type must match the currently active research
- Completing an already-researched troop type is idempotent (no-op)

# Business Rules

  - Mirrors complete_building/complete_research's design: the
    research_in_progress todo list tracks EndTick per village (at most one
    active research at a time, per the Academy's single-research rule) and
    the research_completion processor dispatches this command once reached.
  - Unlike complete_building's QueueID-based idempotency, there is no
    QueueID here (the Academy has no queue depth) — idempotency is keyed on
    "is this troop type already researched", which is permanent once true.

# Events

Input Events (evolve):
- VillageCreated: marks village as existing
- ResearchStarted: marks the active research (troop type)
- ResearchCompleted: marks the troop type as researched, clears active research

Output Events (decide):
- ResearchCompleted: records the research's completion

# Errors

- ErrVillageNotFound: village stream does not exist
- ErrNoActiveResearch: no research in progress matches the given troop type
*/
package complete_research
