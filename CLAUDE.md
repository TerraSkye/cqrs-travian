# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Travian 3.5 clone game engine implementing CQRS (Command Query Responsibility Segregation) and Event Sourcing patterns in Go. The game simulates a multiplayer strategy game with village building, troop management, alliances, and world conquest mechanics.

## Build and Development Commands

```bash
# Generate Go code from .templ files (run after editing any .templ file)
go generate ./...

# Build the project
go build

# Run all tests
go test ./...

# Run a single test file
go test ./world/tile_test.go ./world/tile.go

# Run specific test by name
go test ./world -run TestTileEncode

# Run with verbose output
go test -v ./...

# Run the server
go run .
```

## Architecture

### CQRS/Event Sourcing Flow

```
User Input → Commands → Command Bus → Command Handler → Events → Event Store → Projection Runners → Projections / Automations
```

- **Command Bus**: Queue capacity of 1000, dispatches commands to handlers
- **Event Store**: Memory-based persistence (stores all domain events)
- **Projection Runners**: `projection.Runner`s read the store's global log and keep each read model up to date (`engine.Setup.RegisterProjectors`); queries wait for their read model via `infra.WaitForProjection`
- **Automations**: a todo-list slice under `engine/slices/` (e.g. `buildings_under_construction`: an in-memory `infra.TodoList`, its projection and its `Claim`) is worked off by a processor under `engine/processors/` (e.g. `building_completion`): a `processor` struct whose `execute` method sends the command through the command bus, like a projector's handlers. Wired in `engine.Setup.RegisterAutomations`
- **Dashboard**: `/debug/dashboard/` shows every projection and the event log with correlation chains
- **Command Handler**: Processes commands, generates events, updates aggregates
- **Economy**: `engine/economy.Village` is the village's balance sheet (slots, troops, balance as of a tick): there are no production events; aggregates and the `village_overview` read model embed it, evolve it with `Apply`, and settle the production on access with `Stock(tick)` / `CanAfford(cost, tick)` from the commands' side-loaded `CurrentTick` (and `ProductionBonus` for Plus)

### Key Directories

- `engine/events/` - 103 event definitions (BuildingQueued, VillageCreated, TickEvent, etc.)
- `engine/support/` - Domain value types: BuildingType (44 types), TroopType (40+ types), Resources, Tribe
- `screens/` - HTTP API endpoints
- `world/` - Map generation and tile system with bit-packed uint64 encoding
- `cmd/` - Application commands

### Event Pattern

All events implement this interface and self-register in `init()`:

```go
type Event interface {
    EventType() string      // Returns event type name
    AggregateID() string    // Returns aggregate root ID (UUID)
}

func init() {
    cqrs.RegisterEvent(&MyEvent{})
}
```

### World/Map System

- Coordinates: x, y system with bounds checking
- Tile encoding: Bit-packed uint64 containing boosts, layout IDs, and tile type
- 12 predefined resource layouts (e.g., "3-3-3-9", "4-4-4-6")
- World size: 400x400 tiles

## Dependencies

The project uses a local sibling module:
- `github.com/terraskye/eventsourcing` at `../eventsourcing`

Main dependencies: google/uuid, sirupsen/logrus, OpenTelemetry

## Templating

HTML rendering is migrating from `html/template` (the `embed.FS` + `template.html`
pattern still used by existing screens) to [templ](https://templ.guide). templ is
pinned as a `go.mod` tool dependency (`go tool templ ...`); run `go generate ./...`
after editing any `.templ` file to regenerate the corresponding `_templ.go` file.

Planned composition pattern (not yet applied to existing screens): each slice under
`engine/slices/<slice>/` gets its own `ui` package/component rendering that slice's
read model. A screen under `screens/<screen>/` composes the relevant slice `ui`
components into the full page, rather than owning one monolithic template.

## Game Domain

- **Tribes**: Roman, Gaul, Teuton (tribe-specific units)
- **Buildings**: 44 types from resource production to Wonder of the World
- **Resources**: Wood, Clay, Iron, Crop (stored as `[4]int64`)
- **Troops**: 40+ unit types including nature creatures and Natar units
- **Systems**: Hero, Alliance, Marketplace, Oasis, Combat, Adventures

## Status

Work in progress. Event definitions are comprehensive, but application handlers and projections are incomplete. The `engine/processors/` and `engine/slices/` directories are placeholders for future implementation.