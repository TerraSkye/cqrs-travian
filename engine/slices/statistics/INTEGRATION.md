# Integrating the statistics slice

The slice is self-contained; the integrator wires it in four places. None
of the files below were touched on the slice branch.

## 1. Projection (`engine/setup.go`, `RegisterProjectors`)

```go
import "cqrs-travian/engine/slices/statistics"

s.runProjection(statistics.NewProjection())
```

## 2. Query handlers (`engine/setup.go`, `RegisterQueryHandlers`)

```go
cqrs.RegisterQueryHandlerFunc(queryBus, statistics.HandlePageQuery)
cqrs.RegisterQueryHandlerFunc(queryBus, statistics.HandlePlayerQuery)
cqrs.RegisterQueryHandlerFunc(queryBus, statistics.HandleTop10Query)
cqrs.RegisterQueryHandlerFunc(queryBus, statistics.HandleVillagePageQuery)
cqrs.RegisterQueryHandlerFunc(queryBus, statistics.HandleGeneralQuery)
```

## 3. Debug console (`engine/setup.go`, `RegisterDebug`)

```go
debug_console2.RegisterQuery(registry, "statistics.PageQuery", statistics.HandlePageQuery)
debug_console2.RegisterQuery(registry, "statistics.PlayerQuery", statistics.HandlePlayerQuery)
debug_console2.RegisterQuery(registry, "statistics.Top10Query", statistics.HandleTop10Query)
debug_console2.RegisterQuery(registry, "statistics.VillagePageQuery", statistics.HandleVillagePageQuery)
debug_console2.RegisterQuery(registry, "statistics.GeneralQuery", statistics.HandleGeneralQuery)
```

## 4. Screen route (`engine/setup.go`, `RegisterScreens`, on the
authenticated router)

```go
import "cqrs-travian/screens/statistiken"

statistiken.MakeHttpHandler(auth, serverOpts, queryBus)
```

The route is `GET /{worldId}/statistiken` with the legacy parameters
`id` (tab), `rank`, `name`, plus `page`; the top nav already links it
(`screens/layout/layout.templ`, id n4). The player links go to
`/{worldId}/spieler?uid=<playerId>`, which has no screen yet.

## Smoke check

After `join_world` and a few `complete_building` / `troop_arrival.
ResolveBattleCommand` runs on the debug console, `statistics.PageQuery`
with `{"WorldID": "...", "Ranking": 0}` lists the players with ranks, and
`/{worldId}/statistiken?id=31` shows the attackers with the viewer's row
highlighted.
