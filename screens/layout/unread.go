package layout

import (
	"context"
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/messages"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/infra"
	"net/http"
	"sync"

	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
)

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

type unreadKey struct{}

// UnreadMiddleware resolves the unread flags of the player behind the
// request's session, lazily and once per request, for TopNav to read
// from the context; the screens need no change for it. Unread reports
// stay false until battle_reports has a read mark (ReportRead exists as
// an event but nothing emits it yet).
func UnreadMiddleware(queryBus *cqrs.QueryBus) mux.MiddlewareFunc {
	getSession := cqrs.NewQueryGateway[active_session.GetSessionQuery, *active_session.SessionReadModel](queryBus)
	getVillage := cqrs.NewQueryGateway[village_overview.Query, *village_overview.ReadModel](queryBus)
	getBox := cqrs.NewQueryGateway[messages.Query, *messages.ReadModel](queryBus)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			var (
				once  sync.Once
				flags Unread
			)
			resolve := func() Unread {
				once.Do(func() {
					session, err := getSession(ctx, active_session.GetSessionQuery{SessionID: infra.GetSessionFromContext(ctx)})
					if err != nil {
						return
					}
					village, err := getVillage(ctx, village_overview.Query{VillageID: session.ActiveVillageID})
					if err != nil {
						return
					}
					box, err := getBox(ctx, messages.Query{PlayerID: village.Data.PlayerID})
					if err != nil {
						return
					}
					flags.Messages = box.Unread > 0
				})
				return flags
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(ctx, unreadKey{}, resolve)))
		})
	}
}

// WithUnread sets the flags on ctx outright, for pages rendered outside
// the middleware (tests, or a screen that already knows them).
func WithUnread(ctx context.Context, u Unread) context.Context {
	return context.WithValue(ctx, unreadKey{}, func() Unread { return u })
}

// unread is what TopNav reads: the flags the middleware resolves, or none.
func unread(ctx context.Context) Unread {
	if resolve, ok := ctx.Value(unreadKey{}).(func() Unread); ok {
		return resolve()
	}
	return Unread{}
}
