/*
Package start_research handles a player starting Academy research for a troop
type.

# User Story

As a player,
I want to research a new troop type at my Academy,
So that I can train it once the research completes.

# Acceptance Criteria

- Player must own the village
- Troop type must require research (basic infantry and settlers do not)
- Troop type must belong to the player's tribe
- Troop type must not already be researched
- The Academy can only research one troop type at a time per village
- Academy level and a secondary building's level must meet the requirement
- Resources are deducted immediately upon starting research

# Business Rules (ported from GameEngine/Technology.php meetRRequirement/researchTech, GameEngine/Data/resdata.php)

 1. Requirement table: each researchable troop type needs a minimum Academy
    level AND a minimum level of one secondary building (Armoury, Blacksmith,
    Stable, Workshop, RallyPoint, Barracks, or Main Building, depending on
    the unit) — see engine/data/research.go for the full ported table.

 2. Cost and duration are looked up per troop type from the ported resdata.php
    table (engine/data/research.go). The legacy formula additionally scales
    duration by the Academy's construction-speed attribute; this project's
    building slices do not model that per-level speed bonus either, so it
    is omitted here for consistency (documented simplification).

 3. Once researched, a troop type remains researched permanently (matches
    the Kingdoms note quoted in EVENTMODELING.md: research survives even
    Academy demolition — there is no "un-research" event).

 4. CurrentTick is side-loaded by the caller (read from the ServerClock read
    model at dispatch time), per the project's tick-scheduling convention.

# Events

Input Events (evolve):
- VillageCreated: marks village as existing, sets owner, tribe, initial resources
- ResourcesConsumed/Received (and every slot, troop and guest event): evolve the embedded economy.Village, which settles the production to each event's tick
- BuildingCompleted: tracks building levels (Academy + secondary buildings)
- BuildingDemolished: tracks building levels after a demolition
- ResearchStarted: marks a research as active (only one at a time)
- ResearchCompleted: marks the troop type as researched, clears active flag

Output Events (decide):
- ResearchStarted: records the new research with cost, start/end tick
- ResourcesConsumed: records the immediate resource deduction

# Errors

- ErrVillageNotFound: village stream does not exist
- ErrNotVillageOwner: player does not own this village
- ErrInvalidTroopType: troop type does not require research (or unrecognised)
- ErrWrongTribe: troop type does not belong to player's tribe
- ErrAlreadyResearched: troop type is already researched
- ErrResearchAlreadyInProgress: another research is currently running
- ErrRequirementsNotMet: Academy or secondary building level too low
- ErrInsufficientResources: village lacks the required resources
*/
package start_research
