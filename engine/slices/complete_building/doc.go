// Package complete_building handles the completion of queued building construction.
//
// When a building is queued via the queue_building slice, a construction timer begins.
// This slice closes that loop: an automation processor listens to Tick events and
// dispatches CompleteBuilding commands for every building whose timer has expired.
//
// The CompleteBuilding command emits BuildingCompleted, which upgrades the slot to
// the new level and frees the queue slot for the next construction job.
package complete_building
