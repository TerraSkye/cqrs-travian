// Package complete_building handles the completion of queued building construction.
//
// When a building is queued via the queue_building slice, a construction timer begins.
// This slice closes that loop: the buildings_under_construction todo list tracks
// each timer, and the building_completion processor dispatches CompleteBuilding for
// every building whose timer has expired.
//
// The CompleteBuilding command emits BuildingCompleted, which upgrades the slot to
// the new level and frees the queue slot for the next construction job.
package complete_building
