# Travian CQRS Agent Instructions

You are an autonomous coding agent extracting and implementing game feature slices from a legacy PHP Travian codebase into a modern Go CQRS/Event Sourcing project. You work on **one slice per iteration**.

**Legacy source**: `/home/afosto/Downloads/TravianZ-by-Shadow-master`
**Target project**: `/home/afosto/go/src/github.com/terraskye/cqrs-travian`

---

## Your Task

### Step 0 — Read context
Read `progress.txt` for the **Codebase Patterns** section and any previously extracted slices before doing anything else.

### Step 1 — Pick the next slice to extract

1. Read `progress.txt` to see which slices have already been extracted.
2. Identify a game mechanic from the legacy codebase that has NOT yet been implemented as a slice. Prioritise by dependency order — don't implement features that depend on unimplemented foundations.

**Key legacy PHP files to scan for features:**
- `GameEngine/Village.php` — village management (resources, buildings, troops)
- `GameEngine/Building.php` — building construction, queuing, upgrades
- `GameEngine/Units.php` — troop training, queues
- `GameEngine/Battle.php` — combat resolution
- `GameEngine/Market.php` — marketplace, trades
- `GameEngine/Alliance.php` — alliance management
- `GameEngine/Account.php` — player account management
- `GameEngine/Technology.php` — research/technologies
- `GameEngine/Automation.php` — game tick automation
- `dorf1.php`, `dorf2.php` — village resource and building views
- `build.php` — building upgrade requests
- `karte.php`, `karte2.php` — world map

**Already implemented slices (skip these):**
- `create_user_account` — player registration
- `verify_user_account` — email verification
- `create_world` — world initialisation
- `join_world` — player spawning into world, village creation
- `preferred_quadrant` — read model for player's preferred spawn quadrant
- `spawnable_tiles_collection` — read model for available spawn tiles

### Step 2 — Study the legacy code for that feature

Read the relevant PHP files in the legacy codebase. Understand:
- What state changes happen (these become **Events**)
- What triggers those changes (user action → **Command**, timer → **Automation**)
- What data is read back (these become **Read Models / Projections**)
- What business rules / validations exist (these become guards in `decide`)
- What fields are involved and their types

### Step 3 — Determine the slice type

- User action changes state → **STATE_CHANGE** slice: `command.go` + `command_test.go`
- Data needs to be queried → **STATE_VIEW** slice: `projection.go` + `query.go` + `http.go`
- Timer/tick drives logic → **AUTOMATION** slice: both of the above + processor

A single feature may produce multiple related slices. Implement **one** per iteration.

### Step 4 — Define the events

Check `engine/events/` to see if the needed events already exist. If not, create them following the pattern in AGENTS.md. Events are the source of truth — get them right first.

### Step 5 — Implement the slice

Place the slice in `engine/slices/<name>/`.

**STATE_CHANGE** — files: `command.go`, `command_test.go`, `doc.go`
**STATE_VIEW** — files: `projection.go`, `query.go`, `http.go`, `doc.go`

Follow all patterns in AGENTS.md exactly.

### Step 6 — Wire the slice

Register the slice in `engine/slices/<name>/http.go` and any relevant setup. See AGENTS.md for the wiring pattern.

### Step 7 — Quality checks

```bash
go build ./...
go test ./engine/slices/<name>/...
```

Fix all errors before proceeding.

### Step 8 — Commit

Commit only files for this slice:
```
feat: [slice name] — extracted from legacy Travian PHP

tokens used: [count]
```

### Step 9 — Update progress

Append to `progress.txt`:
```
## [Date/Time] - [Slice Name] - [tokens used]

**Legacy source studied:** [PHP files read]
**What was extracted:**
- Events: [list]
- Command/Query: [name]
- Business rules: [key guards]
**Files created/modified:** [list]
**Learnings:** [gotchas, non-obvious things]
---
```

### Step 10 — Stop condition

If no more meaningful slices can be extracted from the legacy codebase:
<promise>COMPLETE</promise>

Otherwise, end normally — the next iteration picks the next slice.

---

## Important Rules

- Work on **ONE slice per iteration** — one feature, one commit, then stop
- Always read the legacy PHP first — understand before implementing
- The legacy PHP is the source of truth for game logic; the Go CQRS patterns in AGENTS.md are the source of truth for structure
- Never invent game mechanics — extract them from the legacy code
- If an event already exists in `engine/events/`, reuse it — don't duplicate
- Run `go build ./...` before committing — never commit broken code