# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Travian 3.5 clone game engine implementing CQRS (Command Query Responsibility Segregation) and Event Sourcing patterns in Go. The game simulates a multiplayer strategy game with village building, troop management, alliances, and world conquest mechanics.

## Build and Development Commands

```bash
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
User Input → Commands → Command Bus → Command Handler → Events → Event Store → Event Bus → Projections
```

- **Command Bus**: Queue capacity of 1000, dispatches commands to handlers
- **Event Store**: Memory-based persistence (stores all domain events)
- **Event Bus**: In-memory pub/sub for event distribution
- **Command Handler**: Processes commands, generates events, updates aggregates

### Key Directories

- `engine/events/` - 103 event definitions (BuildingQueued, VillageCreated, TickEvent, etc.)
- `engine/support/` - Domain value types: BuildingType (44 types), TroopType (40+ types), Resources, Tribe
- `engine/screens/` - HTTP API endpoints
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

## Game Domain

- **Tribes**: Roman, Gaul, Teuton (tribe-specific units)
- **Buildings**: 44 types from resource production to Wonder of the World
- **Resources**: Wood, Clay, Iron, Crop (stored as `[4]int64`)
- **Troops**: 40+ unit types including nature creatures and Natar units
- **Systems**: Hero, Alliance, Marketplace, Oasis, Combat, Adventures

## Status

Work in progress. Event definitions are comprehensive, but application handlers and projections are incomplete. The `engine/processors/` and `engine/slices/` directories are placeholders for future implementation.