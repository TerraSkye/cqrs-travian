# Gold features: what the integrator registers

The gold slices (`gold_balance`, `buy_gold`, `activate_plus`,
`plus_features`, `finish_construction`, `npc_trade`) and the `screens/plus`
page register nothing themselves. Everything below goes into the shared
files this branch did not touch.

## engine/setup.go

Imports:

```go
"cqrs-travian/engine/slices/activate_plus"
"cqrs-travian/engine/slices/buy_gold"
"cqrs-travian/engine/slices/finish_construction"
"cqrs-travian/engine/slices/gold_balance"
"cqrs-travian/engine/slices/npc_trade"
"cqrs-travian/engine/slices/plus_features"
"cqrs-travian/screens/plus"
```

`RegisterCommandHandlers`:

```go
cqrs.Register(commandBus, buy_gold.NewCommandHandler(eventStore))
cqrs.Register(commandBus, activate_plus.NewCommandHandler(eventStore))
cqrs.Register(commandBus, finish_construction.NewCommandHandler(eventStore))
cqrs.Register(commandBus, npc_trade.NewCommandHandler(eventStore))
```

`RegisterProjectors`:

```go
s.runProjection(gold_balance.NewProjection())
s.runProjection(plus_features.NewProjection())
```

`RegisterQueryHandlers`:

```go
cqrs.RegisterQueryHandlerFunc(queryBus, gold_balance.HandleQuery)
cqrs.RegisterQueryHandlerFunc(queryBus, plus_features.HandleQuery)
```

`RegisterScreens` (authenticated router):

```go
plus.MakeHttpHandler(auth, serverOpts, queryBus, commandBus)
```

It serves `GET /{worldId}/plus?id=<tab>` (tabs: none/1 tariffs, 2
advantages, 3 gold, 4 FAQ, 5 earn gold, `statement`, `npc`) and
`POST /{worldId}/plus/buy`, `/plus/activate`, `/plus/finish`, `/plus/npc`.
The TopNav's Plus link (`/plus`) already points there.

`RegisterDebug` console:

```go
debug_console2.RegisterCommand(registry, "buy_gold.Command", buy_gold.NewCommandHandler(eventStore))
debug_console2.RegisterCommand(registry, "activate_plus.Command", activate_plus.NewCommandHandler(eventStore))
debug_console2.RegisterCommand(registry, "finish_construction.Command", finish_construction.NewCommandHandler(eventStore))
debug_console2.RegisterCommand(registry, "npc_trade.Command", npc_trade.NewCommandHandler(eventStore))

debug_console2.RegisterQuery(registry, "gold_balance.Query", gold_balance.HandleQuery)
debug_console2.RegisterQuery(registry, "plus_features.Query", plus_features.HandleQuery)
```

`buy_gold.Command` from the console is the admin way to grant gold:
`WorldID`, `PlayerID`, `Amount`, `TransactionID` (any unique string;
the same id twice credits once), optional `Package`, `CurrentTick`.

## Side-loaded fields the callers must fill

Every gold-spending command carries `Gold` (the player's balance from
`gold_balance.HandleQuery`) and `CurrentTick` (the village's
`CurrentTick`). `screens/plus` fills them from the active village; the
console caller must too. (`activate_plus.Command` no longer takes a `Speed`:
the legacy added PLUS_TIME to the clock unscaled, 8.tpl:10-12.)

## Build queue: "finish now for 2 gold"

`finish_construction/ui.FinishNow(worldPath, gold, back)` renders the
link (POST `/plus/finish`); `back` is `"dorf1"` or `"dorf2"` for the page
the player lands on afterwards (empty sends them to the Plus menu's Gold
page). To show it under the build queue on dorf1/dorf2:

1. `screens/dorf1` and `screens/dorf2` query `gold_balance.Query{PlayerID:
   village.PlayerID}` and hand `Gold` to the template.
2. Below `@villageui.BuildQueue(worldPath, d.Village, timers)` add, when
   `len(d.Village.Queue) > 0`:

   ```templ
   @finishui.FinishNow(worldPath, d.Gold, "dorf1")
   ```

   with `finishui "cqrs-travian/engine/slices/finish_construction/ui"`.

Nothing in `village_overview` needs a new field: the completions are the
same `BuildingCompleted` events the timer emits (with `Tick` set), so the
queue empties and the slots rise as they do today. `GoldCompletion` is a
record for the dashboard and the statement, nothing consumes it.

## Marketplace page: the NPC tab

The legacy Marketplace had an "NPC" tab (`build.php?gid=17&t=3`). The form
lives at `/{worldId}/plus?id=npc` (`npc_trade/ui.Form`). To link it from
`village_overview/ui.Market`, add next to "Send resources":

```templ
<a href={ templ.URL(worldPath + "/plus?id=npc") }>NPC merchant</a>
```

or compose `npcui.Form(worldPath, v, gold, false, "")` on the build page
when `t=3`.

## economy: the production bonuses

`plus_features.Features.ProductionBonus()` returns `[4]int` percentages
(25 for an active bonus, 0 otherwise) at the read model's current tick.
When economy part 2 lands:

- `economy.Village.Rate()` should multiply each resource's production sum
  by `(100 + bonus[i]) / 100` (the original added the bonus to the sum of
  the production, not per field: `Templates/Plus/2.tpl` "Production bonus
  for lumber"). The per-player bonus must be side-loaded into the village
  commands that settle production, or `village_overview`/the economy can
  read `plus_features.HandleQuery` at settle time. Expiry is a tick
  comparison (`Until[feature] > tick`), so a rate change at the expiry
  tick needs the end tick in the state, not a processor.
- `npc_trade` emits `ResourcesConsumed{Amount: old, Tick}` then
  `ResourcesReceived{Amount: new, Tick}`; `economy.Village.Apply` already
  settles to `Tick` and applies both, so the trade needs nothing new. The
  `NPCTradeCompleted` event (also with `Tick`) is the record.
- The Plus account's own comfort features (build queue loop, 13x13 map,
  archives) are not gated anywhere yet; `Features.Active(support.PlusAccount)`
  is the switch when they are.

## Events touched (shared)

- `GoldPurchased`: `Package`, `Tick` added.
- `GoldSpent`: `Tick` added; appended on the spending command's stream
  (player or village), `AggregateID` stays the player.
- `GoldCompletion`: now `PlayerID`, `QueueIDs`, `GoldSpent`, `Tick`.
- `NPCTradeCompleted`: `PlayerID`, `Tick` added.
- `PlusAccountActivated`: `Feature support.PlusFeature` added (empty
  means the Plus account for older events).

`engine/support/gold.go` holds the prices, durations, features and shop
packages with the legacy source lines.
