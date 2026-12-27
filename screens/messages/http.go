// Package messages is the messages page (nachrichten): a player's inbox
// and sent list, one message, and the form to write one, with the actions
// that send, answer and delete through send_message.
package messages

import (
	"context"
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/alliances"
	"cqrs-travian/engine/slices/messages"
	"cqrs-travian/engine/slices/messages/ui"
	"cqrs-travian/engine/slices/player_alliance"
	"cqrs-travian/engine/slices/player_notes"
	"cqrs-travian/engine/slices/plus_features"
	"cqrs-travian/engine/slices/save_notes"
	"cqrs-travian/engine/slices/send_message"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
)

// MakeHttpHandler serves GET /nachrichten (the inbox; ?t=1 the write form,
// ?t=2 the sent list, ?id= one received message, ?t=2a&id= one sent
// message; with a running Plus account ?t=3 the archive and ?t=4 the
// notes; ?s= the page offset, ?o=1 oldest first) and POST /nachrichten
// with the legacy form's ft: m1 answers the message in the form (to the
// write form, prefilled), m2 sends the message in the form, m3 and m4
// delete the messages ticked in the inbox and the sent list (m3 with
// "archive" archives them instead), m5 deletes the ticked archived ones
// or ("start") moves them back to the inbox, m6 saves the notes.
func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, queryBus *cqrs.QueryBus, commandBus *cqrs.CommandBus) http.Handler {
	getSession := cqrs.NewQueryGateway[active_session.GetSessionQuery, *active_session.SessionReadModel](queryBus)
	getVillage := cqrs.NewQueryGateway[village_overview.Query, *village_overview.ReadModel](queryBus)
	getBox := cqrs.NewQueryGateway[messages.Query, *messages.ReadModel](queryBus)
	getMessage := cqrs.NewQueryGateway[messages.MessageQuery, *messages.MessageReadModel](queryBus)
	getPlayer := cqrs.NewQueryGateway[messages.PlayerQuery, *messages.PlayerReadModel](queryBus)
	getMembership := cqrs.NewQueryGateway[player_alliance.Query, *player_alliance.ReadModel](queryBus)
	getAlliance := cqrs.NewQueryGateway[alliances.Query, *alliances.ReadModel](queryBus)
	getPlus := cqrs.NewQueryGateway[plus_features.Query, *plus_features.ReadModel](queryBus)
	getNotes := cqrs.NewQueryGateway[player_notes.Query, *player_notes.ReadModel](queryBus)

	// circular is the alliance the player may send a circular to (opt7,
	// support.PermCircular), nil otherwise.
	circular := func(ctx context.Context, playerID uuid.UUID) *alliances.Alliance {
		me, err := getMembership(ctx, player_alliance.Query{PlayerID: playerID})
		if err != nil || !me.Member || !me.Permissions.Has(support.PermCircular) {
			return nil
		}
		a, err := getAlliance(ctx, alliances.Query{AllianceID: me.AllianceID})
		if err != nil {
			return nil
		}
		return a.Data
	}

	// load reads the session and the active village behind the request,
	// which names the player; Village stays nil for a session without one.
	load := func(ctx context.Context, worldID string) (pageData, error) {
		session, err := getSession(ctx, active_session.GetSessionQuery{SessionID: infra.GetSessionFromContext(ctx)})
		if err != nil {
			return pageData{}, err
		}
		d := pageData{WorldID: worldID, Username: session.Username}
		village, err := getVillage(ctx, village_overview.Query{VillageID: session.ActiveVillageID})
		switch {
		case err == nil:
			d.Village = village.Data
			d.PlayerID = village.Data.PlayerID
		case !errors.Is(err, village_overview.ErrVillageNotFound):
			return d, err
		}
		if d.PlayerID != uuid.Nil {
			plus, err := getPlus(ctx, plus_features.Query{PlayerID: d.PlayerID})
			if err != nil {
				return d, err
			}
			d.Plus = plus.Data.Active(support.PlusAccount)
		}
		return d, nil
	}

	render := func(w http.ResponseWriter, r *http.Request, d pageData) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page(d).Render(r.Context(), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}

	// loadBox fills the page with the player's boxes and the unread count.
	loadBox := func(ctx context.Context, d *pageData) error {
		if d.PlayerID == uuid.Nil {
			return nil
		}
		box, err := getBox(ctx, messages.Query{PlayerID: d.PlayerID})
		if err != nil {
			return err
		}
		d.Box = box
		return nil
	}

	// open shows one message the player has in a box, marking a received
	// one read on the first look (Message::loadMessage).
	open := func(ctx context.Context, d *pageData, messageID uuid.UUID) error {
		one, err := getMessage(ctx, messages.MessageQuery{PlayerID: d.PlayerID, MessageID: messageID})
		if err != nil || !one.Found {
			return err
		}
		m := one.Message
		if m.RecipientID == d.PlayerID && !m.Read {
			res, err := commandBus.Dispatch(ctx, send_message.ReadCommand{WorldID: m.WorldID, MessageID: m.MessageID, PlayerID: d.PlayerID, CurrentTick: d.Village.CurrentTick})
			if err != nil {
				return err
			}
			if err := infra.WaitForProjectionAt(ctx, messages.ProjectionName, res.GlobalPosition); err != nil {
				return err
			}
			m.Read = true
		}
		d.Message = &m
		return nil
	}

	r.Methods("GET").Path("/nachrichten").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		q := r.URL.Query()
		d.Tab = q.Get("t")
		d.Offset, _ = strconv.Atoi(q.Get("s"))
		d.Asc = q.Get("o") == "1"
		if err := loadBox(r.Context(), &d); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		messageID, _ := uuid.Parse(q.Get("id"))
		switch {
		case d.PlayerID == uuid.Nil:
			d.Tab = ""
		case d.Tab == "1":
			// Answering: the form prefilled from the message (write.tpl's
			// $message->reply).
			if replyTo, err := uuid.Parse(q.Get("mid")); err == nil {
				if one, err := getMessage(r.Context(), messages.MessageQuery{PlayerID: d.PlayerID, MessageID: replyTo}); err == nil && one.Found && one.Message.RecipientID == d.PlayerID && !one.Message.System {
					d.Write = ui.Reply(one.Message)
				}
			}
			// Writing to a player from the profile: the recipient filled in.
			if to, err := uuid.Parse(q.Get("id")); err == nil && d.Write.Recipient == "" {
				if p, err := getPlayer(r.Context(), messages.PlayerQuery{PlayerID: to}); err == nil && p.Found {
					d.Write.Recipient = p.Username
				}
			}
			d.Write.Circular = circular(r.Context(), d.PlayerID) != nil
		case d.Tab == "4" && d.Plus:
			notes, err := getNotes(r.Context(), player_notes.Query{PlayerID: d.PlayerID})
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			d.Notes = notes.Text
		case messageID != uuid.Nil && (d.Tab == "" || d.Tab == "2a"):
			if err := open(r.Context(), &d, messageID); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			if d.Message == nil {
				if d.Tab == "2a" {
					d.Tab = "2"
				}
			}
		}
		render(w, r, d)
	})

	// The write form's preview (new.js BBEditor.fetchPreview posts the
	// text to ajax.php?f=bb, relative to the page): the body as the read
	// page would show it, as JSON. The legacy's ajax.php had no such case,
	// so its preview never worked.
	r.Methods("POST").Path("/ajax.php").Queries("f", "bb").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(struct {
			Error bool   `json:"error"`
			Text  string `json:"text"`
		}{Text: ui.BBCode(r.PostFormValue("text"))})
	})

	r.Methods("POST").Path("/nachrichten").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		back := "/" + d.WorldID + "/nachrichten"
		if d.PlayerID == uuid.Nil {
			http.Redirect(w, r, back, http.StatusFound)
			return
		}
		switch r.FormValue("ft") {
		case "m1": // Answer
			if id, err := uuid.Parse(r.FormValue("id")); err == nil {
				back += "?t=1&mid=" + id.String()
			}
			http.Redirect(w, r, back, http.StatusFound)

		case "m2": // Send
			d.Tab = "1"
			d.Write = ui.WriteForm{Recipient: r.FormValue("an"), Subject: r.FormValue("be"), Body: r.FormValue("message")}
			if strings.EqualFold(strings.TrimSpace(d.Write.Recipient), ui.CircularRecipient) {
				// An alliance circular: one IGM per member, from the writer
				// (massmessage.php:406-407), for those with opt7.
				a := circular(r.Context(), d.PlayerID)
				if a == nil {
					d.Write.Error = "You may not send circulars to an alliance."
					render(w, r, d)
					return
				}
				var position uint64
				for _, m := range a.Members {
					res, err := commandBus.Dispatch(r.Context(), send_message.SendIGMCommand{
						WorldID:     d.Village.WorldID,
						MessageID:   uuid.New(),
						SenderID:    d.PlayerID,
						AllianceID:  a.AllianceID,
						RecipientID: m.PlayerID,
						Subject:     d.Write.Subject,
						Body:        d.Write.Body,
						CurrentTick: d.Village.CurrentTick,
					})
					if err != nil {
						d.Write.Error = rootCause(err).Error()
						render(w, r, d)
						return
					}
					position = max(position, res.GlobalPosition)
				}
				if err := infra.WaitForProjectionAt(r.Context(), messages.ProjectionName, position); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				http.Redirect(w, r, back+"?t=2", http.StatusFound)
				return
			}
			recipient, err := getPlayer(r.Context(), messages.PlayerQuery{WorldID: d.Village.WorldID, Username: d.Write.Recipient})
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			if !recipient.Found {
				d.Write.Error = "Name does not exist."
				render(w, r, d)
				return
			}
			box, err := getBox(r.Context(), messages.Query{PlayerID: d.PlayerID})
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			res, err := commandBus.Dispatch(r.Context(), send_message.Command{
				WorldID:      d.Village.WorldID,
				MessageID:    uuid.New(),
				SenderID:     d.PlayerID,
				RecipientID:  recipient.PlayerID,
				Subject:      d.Write.Subject,
				Body:         d.Write.Body,
				RecentlySent: box.SentLastMinute,
				CurrentTick:  d.Village.CurrentTick,
			})
			if err != nil {
				d.Write.Error = rootCause(err).Error()
				render(w, r, d)
				return
			}
			if err := infra.WaitForProjectionAt(r.Context(), messages.ProjectionName, res.GlobalPosition); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			http.Redirect(w, r, back+"?t=2", http.StatusFound)

		case "m6": // Save the notes
			res, err := commandBus.Dispatch(r.Context(), save_notes.Command{WorldID: d.Village.WorldID, PlayerID: d.PlayerID, Text: r.FormValue("notizen"), CurrentTick: d.Village.CurrentTick})
			if err != nil {
				d.Tab, d.Notes, d.NotesError = "4", r.FormValue("notizen"), rootCause(err).Error()
				render(w, r, d)
				return
			}
			if err := infra.WaitForProjectionAt(r.Context(), player_notes.ProjectionName, res.GlobalPosition); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			http.Redirect(w, r, back+"?t=4", http.StatusFound)

		case "m3", "m4", "m5": // Delete, archive or move back the ticked messages
			ft := r.FormValue("ft")
			archive := ft == "m3" && r.Form.Has("archive")
			unarchive := ft == "m5" && r.Form.Has("start")
			var position uint64
			for i := 1; i <= ui.PageSize; i++ {
				id, err := uuid.Parse(r.FormValue("n" + strconv.Itoa(i)))
				if err != nil {
					continue
				}
				var cmd cqrs.Command = send_message.DeleteCommand{WorldID: d.Village.WorldID, MessageID: id, PlayerID: d.PlayerID, CurrentTick: d.Village.CurrentTick}
				if archive || unarchive {
					cmd = send_message.ArchiveCommand{WorldID: d.Village.WorldID, MessageID: id, PlayerID: d.PlayerID, Archive: archive, Plus: d.Plus}
				}
				res, err := commandBus.Dispatch(r.Context(), cmd)
				if cause := rootCause(err); errors.Is(cause, send_message.ErrNotParticipant) || errors.Is(cause, send_message.ErrMessageNotFound) {
					continue // not this player's message: the legacy's "target IN (uid)" ignored it
				}
				if err != nil {
					http.Error(w, rootCause(err).Error(), http.StatusConflict)
					return
				}
				position = max(position, res.GlobalPosition)
			}
			if err := infra.WaitForProjectionAt(r.Context(), messages.ProjectionName, position); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			switch {
			case ft == "m4":
				back += "?t=2"
			case ft == "m5" && !unarchive:
				back += "?t=3"
			}
			http.Redirect(w, r, back, http.StatusFound)

		default:
			http.Redirect(w, r, back, http.StatusFound)
		}
	})
	return r
}

// rootCause unwraps the business rule behind a command bus error, for the
// form.
func rootCause(err error) error {
	for {
		inner := errors.Unwrap(err)
		if inner == nil {
			return err
		}
		err = inner
	}
}
