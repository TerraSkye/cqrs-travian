/*
Package finish_construction completes the village's building queue at once
for gold ("Complete construction orders and researches in this village
now", Templates/Plus/3.tpl:395-399).

# Business Rules (ported from Building::procBuild and Building::finishAll)

 1. It costs 2 gold (Building.php:167 lets it through at gold >= 2;
    finishAll charges 2 at Building.php:784-786), once for the whole
    queue, however many jobs it holds.
 2. Every job in the village's queue finishes now: its level is set and the
    job removed (Building.php:697-773). Here each job becomes a
    BuildingCompleted with Tick = the side-loaded CurrentTick, the same
    event the building_completion processor emits when the timer runs
    out, so the queue read models and the village states need nothing new.
 3. The Residence, the Palace and the Wonder of the World are never
    finished for gold (Building.php:702: types 25, 26 and 40 are skipped;
    3.tpl:396 "does not work for Palace and Residence"). If only such jobs
    are queued there is nothing to finish and no gold is charged.
 4. A village holding a Wonder of the World cannot use it at all
    (Building.php:700, f99t != 40).
 5. Village ownership; sitters were excluded (Building.php:167, sit == 0)
    but this port has no sitters.

Left out: finishAll also finished a demolition in progress and the
Academy's research (Building.php:776-781), and the Master Builder's
queued jobs for 1 gold each (Gold Club); neither is ported here.

# Stream

The command lives on the village's stream: the queue is the village's, and
the BuildingCompleted events must be where queue_building, cancel_building
and complete_building rebuild their state from. Gold is the player's, so
the balance is side-loaded from the gold_balance read model and the
GoldSpent (AggregateID = PlayerID) is appended on the village's stream;
gold_balance sums spends from the global log whichever stream holds them.
*/
package finish_construction
