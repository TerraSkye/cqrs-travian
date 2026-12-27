package layout

import (
	"context"
	"cqrs-travian/engine/events"
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/battle_reports"
	"cqrs-travian/engine/slices/direct_links"
	"cqrs-travian/engine/slices/gold_balance"
	"cqrs-travian/engine/slices/messages"
	"cqrs-travian/engine/slices/player_villages"
	"cqrs-travian/engine/slices/plus_features"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"cqrs-travian/infra/activity"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
)

// Chrome is what the page chrome shows of the player behind the request,
// on every screen: the unread icon (header.tpl), the Plus button
// (header.tpl), the gold in the resource bar (res.tpl) and the village
// list beside the content (multivillage.tpl).
type Chrome struct {
	Unread   Unread
	Plus     bool // the Plus account runs
	Gold     int
	Villages []player_villages.Village
	Active   uuid.UUID           // the village the player is in
	PlayerID uuid.UUID           // for the Profile link
	Links    []events.DirectLink // the player's direct links (links.tpl)
	// Hour pins the hour the day/night icon is picked for, for render
	// tests; nil is the clock's.
	Hour *int
}

// Unread is what the header icon shows: whether the player has unread
// messages and unread reports (Templates/header.tpl picked the class of
// #n5 from the two counts).
type Unread struct {
	Messages bool
	Reports  bool
}

// Class is the CSS class of #n5 for these flags: i2 unread messages, i3
// unread reports, i1 both, i4 none.
func (u Unread) Class() string {
	switch {
	case u.Messages && u.Reports:
		return "i1"
	case u.Messages:
		return "i2"
	case u.Reports:
		return "i3"
	}
	return "i4"
}

type chromeKey struct{}

type startKey struct{}

// ChromeMiddleware resolves the Chrome of the player behind the request's
// session, lazily and once per request, for the layout components to read
// from the context; the screens need no change for it. It also notes when
// the request started, for ServerTime's "Calculated in", and records the
// player's activity (infra/activity).
func ChromeMiddleware(queryBus *cqrs.QueryBus) mux.MiddlewareFunc {
	getSession := cqrs.NewQueryGateway[active_session.GetSessionQuery, *active_session.SessionReadModel](queryBus)
	getVillage := cqrs.NewQueryGateway[village_overview.Query, *village_overview.ReadModel](queryBus)
	getBox := cqrs.NewQueryGateway[messages.Query, *messages.ReadModel](queryBus)
	getPlus := cqrs.NewQueryGateway[plus_features.Query, *plus_features.ReadModel](queryBus)
	getGold := cqrs.NewQueryGateway[gold_balance.Query, *gold_balance.ReadModel](queryBus)
	getVillages := cqrs.NewQueryGateway[player_villages.Query, *player_villages.ReadModel](queryBus)
	getReports := cqrs.NewQueryGateway[battle_reports.Query, *battle_reports.ReadModel](queryBus)
	getLinks := cqrs.NewQueryGateway[direct_links.Query, *direct_links.ReadModel](queryBus)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), startKey{}, time.Now())
			// Every request of a player counts as activity (the legacy
			// users.timestamp), for the alliance's online column.
			session, err := getSession(ctx, active_session.GetSessionQuery{SessionID: infra.GetSessionFromContext(ctx)})
			if err == nil && session.Found {
				activity.Touch(session.WorldID, session.Username, time.Now())
			}
			var (
				once   sync.Once
				chrome Chrome
			)
			resolve := func() Chrome {
				once.Do(func() {
					if err != nil {
						return
					}
					village, err := getVillage(ctx, village_overview.Query{VillageID: session.ActiveVillageID})
					if err != nil {
						return
					}
					player := village.Data.PlayerID
					chrome.Active, chrome.PlayerID = village.Data.VillageID, player
					if list, err := getVillages(ctx, player_villages.Query{PlayerID: player}); err == nil {
						chrome.Villages = list.Data
					}
					if box, err := getBox(ctx, messages.Query{PlayerID: player}); err == nil {
						chrome.Unread.Messages = box.Unread > 0
					}
					if list, err := getReports(ctx, battle_reports.Query{PlayerID: player}); err == nil {
						chrome.Unread.Reports = list.Unread > 0
					}
					if plus, err := getPlus(ctx, plus_features.Query{PlayerID: player}); err == nil {
						chrome.Plus = plus.Data.Active(support.PlusAccount)
					}
					if gold, err := getGold(ctx, gold_balance.Query{PlayerID: player}); err == nil {
						chrome.Gold = gold.Data.Gold
					}
					if links, err := getLinks(ctx, direct_links.Query{PlayerID: player}); err == nil {
						chrome.Links = links.Data
					}
				})
				return chrome
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(ctx, chromeKey{}, resolve)))
		})
	}
}

// WithChrome sets the chrome on ctx outright, for pages rendered outside
// the middleware (tests, or a screen that already knows it).
func WithChrome(ctx context.Context, c Chrome) context.Context {
	return context.WithValue(ctx, chromeKey{}, func() Chrome { return c })
}

// chrome is what the layout components read: the chrome the middleware
// resolves, or none.
func chrome(ctx context.Context) Chrome {
	if resolve, ok := ctx.Value(chromeKey{}).(func() Chrome); ok {
		return resolve()
	}
	return Chrome{}
}

// calculatedIn is the milliseconds since the middleware saw the request,
// 0 outside it.
func calculatedIn(ctx context.Context) string {
	start, ok := ctx.Value(startKey{}).(time.Time)
	if !ok {
		return "0"
	}
	return itoa(int(time.Since(start).Milliseconds()))
}
