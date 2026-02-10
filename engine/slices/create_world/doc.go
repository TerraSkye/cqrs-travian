/*
Package create_world handles the creation of a new game world.

# User Story

As a game administrator,
I want to create a new game world with configurable settings,
So that players can join and compete in a fresh game environment.

# Acceptance Criteria

- World is created with a unique identifier
- World has a display name
- World map is generated deterministically from a seed
- Game speed is configurable via speed multiplier
- Tick rate is configurable

# Business Rules

1. World ID Uniqueness
  - Each world must have a unique ID
  - Cannot create a world with an ID that already exists

2. Map Size
  - MapSize defines the radius of the world (-MapSize to +MapSize)
  - Must be a positive integer
  - Typical sizes: 100 (small), 200 (medium), 400 (large)

3. Seed
  - Seed is used for deterministic world generation
  - Same seed + size always produces identical map layout
  - Allows reproducible worlds for testing

4. Speed Settings
  - SpeedMultiplier: Game speed (1x, 2x, 3x, etc.)
  - TicksPerMinute: How often the game advances (default 60 = 1/second)

5. World Name
  - Human-readable name for the world
  - Displayed to players when selecting a world

# Events

Input Events (evolve):
- WorldCreatedEvent: Marks world as existing

Output Events (decide):
- WorldCreatedEvent: Emitted when world is successfully created

# Errors

- ErrWorldAlreadyExists: A world with this ID already exists
- ErrInvalidMapSize: Map size must be positive
- ErrInvalidSpeedMultiplier: Speed multiplier must be positive
- ErrInvalidTicksPerMinute: Ticks per minute must be positive
*/
package create_world
