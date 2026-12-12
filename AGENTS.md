# Agent Knowledge Base — cqrs-travian

## Before Starting Each Iteration
- Read `progress.txt` → **Codebase Patterns** section first
- Check which slices are already implemented (listed in progress.txt)
- Run `go build ./...` to confirm the baseline compiles

## Before Committing
- Run `go build ./...` — must compile
- Run `go test ./engine/slices/<name>/...` — tests must pass
- Append learnings to AGENTS.md (only if genuinely reusable)
- Append progress entry to `progress.txt`

---

## Architecture Patterns

### CQRS/Event Sourcing Flow
```
User Input → Command → Command Handler → Events → Event Store → Event Bus → Projections
Timer/Tick → Automation → Command → ...
```

### Event Pattern
Location: `engine/events/<event_name>.go` — one file per event.

```go
package events

import (
    cqrs "github.com/terraskye/eventsourcing"
)

var _ cqrs.Event = (*EventName)(nil)

func init() { cqrs.RegisterEvent(&EventName{}) }

type EventName struct {
    // fields
}

func (e *EventName) AggregateID() string { return e.SomeID.String() }
func (e *EventName) EventType() string   { return cqrs.TypeName(e) }
```

- Always use `cqrs.TypeName(e)` for `EventType()` — never hardcode strings
- `AggregateID()` returns the aggregate root ID (the stream key)
- Register in `init()` so the event is known to the deserializer
- All 100+ events are in `engine/events/` — always check before creating a new one

### STATE_CHANGE Slice Structure
Location: `engine/slices/<name>/`

Files:
- `command.go` — Command struct, state struct, evolve, decide, NewCommandHandler
- `command_test.go` — table-driven tests
- `doc.go` — package doc comment
- `http.go` — HTTP handler (if there's an API endpoint)

```go
// command.go skeleton
package <name>

type Command struct {
    // fields — AggregateID drives the stream
}

func (c Command) AggregateID() string { return c.SomeID.String() }

type state struct { /* fields tracking what decide needs to validate */ }

var initialState = state{ /* zero/empty values */ }

func evolve(s state, envelope *cqrs.Envelope) state {
    switch event := envelope.Event.(type) {
    case *events.SomeEvent:
        // update s from event
    }
    return s
}

func decide(s state, cmd Command) ([]cqrs.Event, error) {
    // guards first, then return events
    return []cqrs.Event{ &events.SomethingHappened{...} }, nil
}

func NewCommandHandler(eventStore cqrs.EventStore) func(ctx context.Context, cmd Command) (cqrs.AppendResult, error) {
    return cqrs.NewCommandHandler(eventStore, initialState, evolve, decide,
        cqrs.WithStreamState(cqrs.StreamExists{})) // or cqrs.Any{} for create
}
```

#### decide / evolve rules
- Signatures are fixed — never add parameters
- All data needed by decide must flow through `state`
- Check guards from most specific to most general
- Return `nil, nil` for idempotent no-ops (already in desired state)

#### State Tracking Patterns

**Boolean toggle:**
```go
type state struct{ active bool }
// guard: if s.active → "already.active"
```

**UUID set:**
```go
type state struct{ ids map[uuid.UUID]struct{} }
func initialState() state { return state{ids: make(map[uuid.UUID]struct{})} }
```

**Multi-step workflow:**
```go
type state struct { queued, started, completed, cancelled bool }
```

### STATE_VIEW Slice Structure
Location: `engine/slices/<name>/`

Files:
- `projection.go` — EventGroupProcessor with OnEvent handlers
- `query.go` — Query struct + QueryHandler
- `http.go` — HTTP GET endpoint
- `doc.go` — package doc comment

The projection listens to events and builds a read model in memory or via a repository.

### Command Handler Wiring
Commands are registered in the application startup. HTTP handlers call command handlers directly. See existing slices like `join_world` and `create_user_account` for examples.

---

## Legacy PHP → CQRS Mapping Guide

### How to read the legacy codebase

| Legacy PHP concept | CQRS equivalent |
|---|---|
| INSERT / UPDATE in PHP function | Event (something happened) |
| PHP function called on user action | Command + Command Handler |
| SELECT query for display | Read Model + Projection + Query |
| Cron job / scheduled task | Automation + Tick event |
| PHP session/state variables | State in `evolve` |
| Validation in PHP (`if !condition die()`) | Guard in `decide` |

### Key legacy files and what they cover

| File | Game domain |
|---|---|
| `GameEngine/Village.php` | Village resources, production, storage |
| `GameEngine/Building.php` | Building queue, upgrade logic, construction times |
| `GameEngine/Units.php` | Troop training queues, unit stats |
| `GameEngine/Battle.php` | Attack mechanics, combat resolution, losses |
| `GameEngine/Market.php` | Trade routes, marketplace offers |
| `GameEngine/Alliance.php` | Alliance creation, membership, diplomacy |
| `GameEngine/Account.php` | Account creation, login, profile |
| `GameEngine/Technology.php` | Research trees, prerequisites |
| `GameEngine/Automation.php` | Tick processing, resource production |
| `GameEngine/Game/` | Game data constants (unit stats, building costs) |
| `dorf1.php` | Village overview (resources, fields) |
| `dorf2.php` | Village buildings view |
| `build.php` | Building upgrade request handler |
| `karte.php` | World map |

### Event naming convention
Use past tense, describe what happened from the domain perspective:
- `BuildingQueued` not `QueueBuilding`
- `TroopTrainingStarted` not `StartTroopTraining`
- `ResourcesConsumed` not `ConsumeResources`

### Aggregate boundaries
| Aggregate | Stream key | Notes |
|---|---|---|
| World | WorldID | World-wide events (map, tick) |
| Village | VillageID | Most game actions target a village |
| Player | PlayerID | Account, stats, hero |
| Alliance | AllianceID | Alliance events |

---

## Testing Patterns

### STATE_CHANGE test structure
```go
func TestCommand(t *testing.T) {
    tests := []struct {
        name    string
        given   []cqrs.Event
        command Command
        want    []cqrs.Event
        wantErr error
    }{
        {
            name:    "happy path",
            given:   []cqrs.Event{ /* prerequisite events */ },
            command: Command{ /* valid command */ },
            want:    []cqrs.Event{ /* expected events */ },
        },
        {
            name:    "guard: some error condition",
            given:   []cqrs.Event{},
            command: Command{},
            wantErr: ErrSomething,
        },
    }
    // run with cqrs test helpers or manual evolve+decide
}
```

- One test per guard in `decide`
- At least one happy path test
- Use `cqrs.NewTestEventStore` or manually apply evolve to build state

---

## Implementation Checklist

### All slices
- [ ] `go build ./...` passes
- [ ] `go test ./engine/slices/<name>/...` passes
- [ ] Events created/reused in `engine/events/`
- [ ] `progress.txt` updated
- [ ] AGENTS.md updated with new learnings (if any)

### STATE_CHANGE slices
- [ ] All guards in `decide` have a test case
- [ ] `decide` / `evolve` signatures unchanged

### STATE_VIEW slices
- [ ] All inbound events have an `OnEvent` handler
- [ ] One test per event dependency

---

## Codebase Patterns
<!-- Agents: add reusable patterns discovered during implementation here -->
- `cqrs.TypeName(e)` generates the event type string — always use it, never hardcode
- `cqrs.WithStreamState(cqrs.StreamExists{})` for commands on existing aggregates; `cqrs.Any{}` for create commands
- World aggregate streams store all world-scoped events; village streams store village-scoped events
- Resources are `[4]int64` — index 0=wood, 1=clay, 2=iron, 3=crop
- Building types defined in `engine/support/` as `BuildingType` constants (44 types)
- Troop types defined in `engine/support/` as `TroopType` constants (40+ types)
- Tribe is `support.Tribe` — values: Roman, Gaul, Teuton
- Screen tests run the page against the in-process engine (memory event store, projection runners nudged by a command-bus middleware, session cookie): see `screens/a2b/http_test.go`; an automation's work is run by hand (`list.Claim` + `definition.Work`) after appending a `Tick`, no runner needed
- `infra/htmltest` parses a rendered page (`golang.org/x/net/html`) for structure assertions: `ByID`, `All(tag, class)`, `Children`, `Inputs`, `TimerIDs`/`Contiguous`, `CheckLinks` (href="#" needs `return false`, no nested forms)
- Randomness an aggregate needs before any event exists (an oasis's first animals) can be rolled deterministically from the world seed and the tile id (`support.InitialOasisAnimals`) so every reader agrees without an event per tile; the roll is still side-loaded into the command
