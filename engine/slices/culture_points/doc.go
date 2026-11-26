// Package culture_points keeps each player's culture points as a
// calculation, as the original kept them: every building level earns
// points per day (buidata 'cp'), so the points a player has are the
// integral of their villages' rate over the ticks, plus what celebrations
// added. The read model accrues point-seconds on every Tick and pays no
// events for it; found_village reads the total when a party of settlers
// leaves.
package culture_points
