/*
Package research_in_progress is a todo list: the Academy research in progress, at most one per village.

The research_completion processor works it off. An item is due when its EndTick is reached.

# Events Consumed

  - ResearchStarted adds a research
  - ResearchCompleted removes it
  - Tick tracks each world's current tick
  - WorldEnded removes every item of that world
*/
package research_in_progress
