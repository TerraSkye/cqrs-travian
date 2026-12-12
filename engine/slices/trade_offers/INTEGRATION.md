# Trade offers: wiring into the main tree

The slice set ports the Marketplace's "Buy" and "Offer" tabs
(Templates/Build/17_1.tpl, 17_2.tpl, 17_menu.tpl; GameEngine/Market.php
addOffer / acceptOffer / procRemove). It was built on a worktree without
touching the shared files; this is what those files need.

## Packages

| Package | What |
|---|---|
| `engine/slices/create_trade_offer` | `Command` (put an offer on the Marketplace) and `CancelCommand`, on the offering village's stream |
| `engine/slices/accept_trade_offer` | `Command` (accept, on the **offering** village's stream, acceptor side-loaded) and `PayCommand` (the acceptor's merchants and stock, on the accepting village's stream) |
| `engine/slices/trade_payments_due` | todo list: accepted offers whose acceptor has not paid yet |
| `engine/processors/trade_payment` | processor: sends `accept_trade_offer.PayCommand` for each |
| `engine/slices/trade_offers` | read model: open offers per world, `Query` (what a viewer may accept) and `OwnQuery` (a village's own offers) |
| `engine/slices/trade_offers/ui` | templ components `Menu`, `Offers`, `OfferForm`, `ResourceIcon` |

Events: `TradeOfferCreated`, `TradeOfferAccepted`, `TradeOfferCancelled`
gained fields (none removed). `TradeOfferExpired` stays unused: the
original has no expiry (`maxtime` only filters who may accept).

`send_resources` now counts the merchants held by open offers
(TradeOfferCreated/Accepted/Cancelled in its evolve), as
`Database::totalMerchantUsed` did, and `TravelSeconds` delegates to the
new `support.MerchantTravelSeconds`.

## engine/setup.go

```go
// RegisterCommandHandlers
cqrs.Register(commandBus, create_trade_offer.NewCommandHandler(eventStore))
cqrs.Register(commandBus, create_trade_offer.NewCancelCommandHandler(eventStore))
cqrs.Register(commandBus, accept_trade_offer.NewCommandHandler(eventStore))
cqrs.Register(commandBus, accept_trade_offer.NewPayCommandHandler(eventStore))

// RegisterProjectors
s.runProjection(trade_offers.NewProjection())

// RegisterQueryHandlers
cqrs.RegisterQueryHandlerFunc(queryBus, trade_offers.HandleQuery)
cqrs.RegisterQueryHandlerFunc(queryBus, trade_offers.HandleOwnQuery)

// RegisterAutomations
{
	list := trade_payments_due.NewTodoList()
	todoList := s.runProjection(trade_payments_due.NewProjection(list))
	runAutomation(s, trade_payment.NewAutomation(list, todoList, commandBus))
}

// RegisterDebug (console)
debug_console2.RegisterCommand(registry, "create_trade_offer.Command", create_trade_offer.NewCommandHandler(eventStore))
debug_console2.RegisterCommand(registry, "create_trade_offer.CancelCommand", create_trade_offer.NewCancelCommandHandler(eventStore))
debug_console2.RegisterCommand(registry, "accept_trade_offer.Command", accept_trade_offer.NewCommandHandler(eventStore))
debug_console2.RegisterCommand(registry, "accept_trade_offer.PayCommand", accept_trade_offer.NewPayCommandHandler(eventStore))
debug_console2.RegisterQuery(registry, "trade_offers.Query", trade_offers.HandleQuery)
debug_console2.RegisterQuery(registry, "trade_offers.OwnQuery", trade_offers.HandleOwnQuery)
```

## The Marketplace page tabs

The legacy `build.php?id=<slot>&t=<n>` includes `Templates/Build/17_<n>.tpl`
(build.php:292-294); `17_menu.tpl` links them:

| URL | Tab | Rendered by |
|---|---|---|
| `/build?id=<slot>` | Send Resources (17.tpl) | existing `villageui.Market` |
| `/build?id=<slot>&t=1` | Buy (17_1.tpl) | `tradeui.Offers` |
| `/build?id=<slot>&t=2` | Offer (17_2.tpl) | `tradeui.OfferForm` |
| `&t=3` NPC trading, `&t=4` trade routes | gold / gold club | not ported |

`tradeui.Menu(worldPath, slot, tab)` renders the menu with the tab
selected; it belongs at the top of all three.

Suggested change in `screens/build`: `pageData` gets `Tab int` (from the
query string `t`, also from the form field `t` on errors), `Offers
[]trade_offers.Listing`, `Own []trade_offers.Offer`, `Merchants
tradeui.Merchants`. `villageui.BuildingDetails` keeps rendering the
heading and upgrade table; for a Marketplace slot it renders, instead of
`@Market(...)` alone:

```templ
@tradeui.Menu(worldPath, slot, d.Tab)
switch d.Tab {
	case tradeui.TabBuy:
		@tradeui.Offers(worldPath, slot, d.Offers, d.Error)
	case tradeui.TabOffer:
		@tradeui.OfferForm(worldPath, slot, d.Merchants, d.Own, d.Error)
	default:
		@Market(worldPath, v, slot, t)
}
```

(`village_overview/ui` is shared, so either `BuildingDetails` takes the
tab and the trade data, or the Marketplace branch is lifted into
`screens/build/template.templ`; the latter keeps `village_overview/ui`
free of the trade packages.)

### GET /build?id=<slot>&t=1 (Buy)

```go
own, _ := getOwn(ctx, trade_offers.OwnQuery{VillageID: v.VillageID})
rm, err := getOffers(ctx, trade_offers.Query{
	WorldID: v.WorldID,
	Viewer: trade_offers.Viewer{
		VillageID:          v.VillageID,
		Coordinate:         v.Coordinate,
		Tribe:              v.Tribe,
		AllianceID:         uuid.Nil, // the player's alliance once the alliance read model lands
		Stock:              v.Resources,
		MerchantsAvailable: v.MerchantsAvailable() - own.MerchantsReserved,
		MerchantCapacity:   v.MerchantCapacity(),
	},
})
d.Offers = rm.Offers
```

Each listing carries `Status` ("" / "Not enough resources" / "Not Enough
Merchant"), the viewer's travel time, the merchants it needs, the
offerer's player and village (with `TileID` for the map link) and the
`Distance`, so the page side-loads nothing else.

### GET /build?id=<slot>&t=2 (Offer)

```go
own, _ := getOwn(ctx, trade_offers.OwnQuery{VillageID: v.VillageID})
d.Own = own.Offers
d.Merchants = tradeui.Merchants{
	Available:  v.MerchantsAvailable() - own.MerchantsReserved,
	Total:      v.Merchants(),
	InAlliance: false, // true when the player is in an alliance (alliance read model)
}
```

### POST /build/create-offer (form in `OfferForm`)

Fields: `id` (slot), `m1` (offered amount), `rid1` (1 wood, 2 clay, 3
iron, 4 crop), `m2` (wanted amount), `rid2`, `d1` ("1" when the maximum
time applies), `d2` (hours), `ally` ("1" for own alliance only).

```go
maxHours := 0
if r.FormValue("d1") == "1" {
	maxHours, _ = strconv.Atoi(r.FormValue("d2"))
}
res, err := commandBus.Dispatch(ctx, create_trade_offer.Command{
	WorldID:       v.WorldID,
	VillageID:     v.VillageID,
	PlayerID:      v.PlayerID,
	Offered:       rid1 - 1,
	OfferedAmount: m1,
	Wanted:        rid2 - 1,
	WantedAmount:  m2,
	MaxHours:      maxHours,
	AllianceOnly:  r.FormValue("ally") == "1",
	AllianceID:    uuid.Nil, // the player's alliance once it lands; Nil drops the restriction as the original did
	CurrentTick:   v.CurrentTick,
})
```

On success wait for `village_overview` and `trade_offers` at
`res.GlobalPosition`, redirect to `/build?id=<slot>&t=2` (Market.php:
211). On an error render tab 2 with `rootCause(err).Error()` as the
message (the legacy e1/e2/e3 texts: "Not enough resources", "Invalid
offer", "Not Enough Merchant"; the slice errors say which rule failed).

### POST /build/delete-offer (delete icon in `OfferForm`)

Fields: `id`, `offer` (OfferID).

```go
create_trade_offer.CancelCommand{WorldID: v.WorldID, VillageID: v.VillageID, PlayerID: v.PlayerID, OfferID: offerID, CurrentTick: v.CurrentTick}
```

Redirect to `/build?id=<slot>&t=2` (Market.php:51).

### POST /build/accept-offer (accept link in `Offers`)

Fields: `id`, `offer`. The command runs on the **offering** village's
stream and takes the acceptor's figures side-loaded; the page finds the
offer in the same `trade_offers.Query` the Buy tab uses (it carries the
offering village and the distance):

```go
rm, _ := getOffers(ctx, trade_offers.Query{WorldID: v.WorldID, Viewer: viewer}) // viewer as on GET t=1
var listing *trade_offers.Listing
for i := range rm.Offers {
	if rm.Offers[i].OfferID == offerID {
		listing = &rm.Offers[i]
	}
}
if listing == nil { /* "Invalid offer" */ }
res, err := commandBus.Dispatch(ctx, accept_trade_offer.Command{
	WorldID:                    v.WorldID,
	VillageID:                  listing.VillageID, // the offerer
	OfferID:                    offerID,
	AcceptingVillageID:         v.VillageID,
	AcceptingPlayerID:          v.PlayerID,
	AcceptingTribe:             v.Tribe,
	AcceptorStock:              v.Resources,
	AcceptorMerchantsAvailable: viewer.MerchantsAvailable,
	AcceptorMerchantCapacity:   v.MerchantCapacity(),
	AcceptorAllianceID:         uuid.Nil, // the player's alliance once it lands
	Distance:                   listing.Distance,
	CurrentTick:                v.CurrentTick,
})
```

On success wait for `village_overview` and `trade_offers` at
`res.GlobalPosition` and redirect to `/build?id=<slot>` (Market.php:290
goes back to the send tab). On an error render tab 1 with the message.

The acceptor's own merchants and stock move a moment later: the
`trade_payment` automation (poll interval one second, nudged by its todo
list) sends `accept_trade_offer.PayCommand` on the acceptor's stream,
which emits `MerchantsSent` and `ResourcesConsumed`. If the page should
show the debit at once it may dispatch the same `PayCommand` itself from
the `TradeOfferAccepted` fields (it is idempotent by trade id); the
automation remains the guarantee.

## village_overview

`MerchantsAvailable()` does not know about offers. Until its projection
evolves `TradeOfferCreated` (reserve `MerchantCount`),
`TradeOfferAccepted` and `TradeOfferCancelled` (release), the screens
subtract `OwnReadModel.MerchantsReserved` as shown above; doing it in the
projection makes dorf1's movements and the send form agree with the
Marketplace tabs. `MerchantsSent` of the accept and the payment already
show up as outgoing shipments there, and the deliveries as incoming.

## economy part 2 (done)

`create_trade_offer` embeds `economy.Village` like `send_resources`: the
offered amount is checked against `Stock(CurrentTick)` with the side-loaded
`ProductionBonus`; `accept_trade_offer` checks the side-loaded
`AcceptorStock` (the read model's settled stock). Every event they emit
carries `Tick`.

## Debug console

```
create_trade_offer.Command   {"WorldID":..,"VillageID":..,"PlayerID":..,"Offered":0,"OfferedAmount":600,"Wanted":1,"WantedAmount":500,"MaxHours":2,"CurrentTick":..}
trade_offers.Query           {"WorldID":..,"Viewer":{"VillageID":..,"Coordinate":{"x":0,"y":0},"Tribe":"roman","Stock":[750,750,750,750],"MerchantsAvailable":2,"MerchantCapacity":500}}
accept_trade_offer.Command   {"WorldID":..,"VillageID":<offerer>,"OfferID":..,"AcceptingVillageID":..,"AcceptingPlayerID":..,"AcceptingTribe":"gual","AcceptorStock":[750,750,750,750],"AcceptorMerchantsAvailable":2,"AcceptorMerchantCapacity":750,"Distance":8,"CurrentTick":..}
trade_offers.OwnQuery        {"VillageID":..}
```

Smoke test on a fast world: two villages with a Marketplace; create an
offer from A (A's stock drops, `OwnQuery` lists it, A's free merchants
drop); `Query` as B lists it with the travel time; accept as B: the event
log shows TradeOfferAccepted + MerchantsSent (A to B) on A's stream, then
MerchantsSent + ResourcesConsumed on B's stream; both deliveries and
returns follow through `merchants_en_route`.
