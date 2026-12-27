// Package allianz is the alliance page (allianz.php): the overview, the
// attacks and news tabs, the options with their forms, and, for a player
// without an alliance, the Embassy's found / join tables.
package allianz

import (
	"context"
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/alliances"
	"cqrs-travian/engine/slices/alliances/ui"
	"cqrs-travian/engine/slices/battle_reports"
	"cqrs-travian/engine/slices/change_diplomacy"
	"cqrs-travian/engine/slices/change_member_role"
	"cqrs-travian/engine/slices/create_alliance"
	"cqrs-travian/engine/slices/invite_to_alliance"
	"cqrs-travian/engine/slices/kick_member"
	"cqrs-travian/engine/slices/leave_alliance"
	"cqrs-travian/engine/slices/player_alliance"
	"cqrs-travian/engine/slices/player_medals"
	"cqrs-travian/engine/slices/respond_to_invitation"
	"cqrs-travian/engine/slices/update_alliance_description"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/support"
	"cqrs-travian/infra"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
)

// MaxAttackRows is attacks.tpl's LIMIT 20.
const MaxAttackRows = 20

type pageData struct {
	WorldID      string
	Username     string
	Village      *village_overview.Village
	PlayerID     uuid.UUID
	Me           *player_alliance.ReadModel
	Alliance     *alliances.Alliance // the own one, or the one asked for with aid=
	Foreign      bool                // Alliance is not the player's
	Tab          string              // s=
	Option       string              // o=
	Msg          string
	Member       *alliances.Member // the member whose position is edited
	Invitations  []alliances.PlayerInvitation
	EmbassyLevel int
	Attacks      []ui.AttackRow
	Filter       string
	Values       ui.Values
	Errs         map[string]string
	Medals       []player_medals.Medal // Alliance's, newest first
}

func (d *pageData) tick() int64 {
	if d.Village == nil {
		return 0
	}
	return d.Village.CurrentTick
}

// MakeHttpHandler serves GET /allianz (tabs s=1,3,4,5; aid=<alliance>
// for another alliance's overview; a=2|3&d=<invitation> refuse / accept
// from the Embassy page; o=4&s=5&d=<invitation> deletes an invitation),
// POST /allianz (the option forms, o= and a= as the legacy) and POST
// /allianz/found (the Embassy's found-alliance form).
func MakeHttpHandler(r *mux.Router, options []kithttp.ServerOption, queryBus *cqrs.QueryBus, commandBus *cqrs.CommandBus) http.Handler {
	getSession := cqrs.NewQueryGateway[active_session.GetSessionQuery, *active_session.SessionReadModel](queryBus)
	getVillage := cqrs.NewQueryGateway[village_overview.Query, *village_overview.ReadModel](queryBus)
	getAlliance := cqrs.NewQueryGateway[alliances.Query, *alliances.ReadModel](queryBus)
	getMedals := cqrs.NewQueryGateway[player_medals.AllianceQuery, *player_medals.ReadModel](queryBus)
	getByTag := cqrs.NewQueryGateway[alliances.ByTagQuery, *alliances.ReadModel](queryBus)
	getList := cqrs.NewQueryGateway[alliances.ListQuery, *alliances.ListReadModel](queryBus)
	getInvitations := cqrs.NewQueryGateway[alliances.InvitationsQuery, *alliances.InvitationsReadModel](queryBus)
	getPlayer := cqrs.NewQueryGateway[alliances.PlayerQuery, *alliances.PlayerReadModel](queryBus)
	getMembership := cqrs.NewQueryGateway[player_alliance.Query, *player_alliance.ReadModel](queryBus)
	getReports := cqrs.NewQueryGateway[battle_reports.Query, *battle_reports.ReadModel](queryBus)

	// load reads the session, the active village, the player's membership
	// and their alliance or invitations.
	load := func(ctx context.Context, worldID string) (*pageData, error) {
		session, err := getSession(ctx, active_session.GetSessionQuery{SessionID: infra.GetSessionFromContext(ctx)})
		if err != nil {
			return nil, err
		}
		d := &pageData{WorldID: worldID, Username: session.Username, Values: ui.Values{}, Errs: map[string]string{}}
		village, err := getVillage(ctx, village_overview.Query{VillageID: session.ActiveVillageID})
		switch {
		case err == nil:
			d.Village = village.Data
		case !errors.Is(err, village_overview.ErrVillageNotFound):
			return nil, err
		}
		if d.Village == nil {
			return d, nil
		}
		d.PlayerID = d.Village.PlayerID
		for slot := 1; slot <= village_overview.MaxSlot; slot++ {
			if s := d.Village.Slots[slot]; s.Type == support.Embassy && s.Level > d.EmbassyLevel {
				d.EmbassyLevel = s.Level
			}
		}
		if d.Me, err = getMembership(ctx, player_alliance.Query{PlayerID: d.PlayerID}); err != nil {
			return nil, err
		}
		if d.Me.Member {
			a, err := getAlliance(ctx, alliances.Query{AllianceID: d.Me.AllianceID})
			if err != nil && !errors.Is(err, alliances.ErrAllianceNotFound) {
				return nil, err
			}
			if err == nil {
				d.Alliance = a.Data
			}
		} else if inv, err := getInvitations(ctx, alliances.InvitationsQuery{PlayerID: d.PlayerID}); err == nil {
			d.Invitations = inv.Data
		}
		return d, nil
	}

	render := func(w http.ResponseWriter, r *http.Request, d *pageData) {
		if d.Alliance != nil {
			medals, err := getMedals(r.Context(), player_medals.AllianceQuery{AllianceID: d.Alliance.AllianceID})
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			d.Medals = medals.Data
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page(d).Render(r.Context(), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}

	// settle waits for the read models to have the command's events, then
	// reloads the page data so the page shows the change.
	settle := func(r *http.Request, res cqrs.AppendResult, d *pageData) *pageData {
		for _, name := range []string{alliances.ProjectionName, player_alliance.ProjectionName} {
			if err := infra.WaitForProjectionAt(r.Context(), name, res.GlobalPosition); err != nil {
				return d
			}
		}
		fresh, err := load(r.Context(), d.WorldID)
		if err != nil {
			return d
		}
		fresh.Tab, fresh.Option, fresh.Msg = d.Tab, d.Option, d.Msg
		return fresh
	}

	// can reports whether the player's permissions allow the option
	// (allianz.php:218-283 redirect otherwise).
	can := func(d *pageData, option string) bool {
		if d.Me == nil || !d.Me.Member {
			return false
		}
		switch option {
		case ui.OptionAssign:
			return d.Me.Permissions.Has(support.PermAssignPositions)
		case ui.OptionKick:
			return d.Me.Permissions.Has(support.PermKick)
		case ui.OptionDescription, ui.OptionChangeName:
			return d.Me.Permissions.Has(support.PermEditDescription)
		case ui.OptionInvite:
			return d.Me.Permissions.Has(support.PermInvite)
		case ui.OptionDiplomacy, ui.OptionCancelOffer, ui.OptionDenyOffer, ui.OptionAcceptOffer, ui.OptionEndRelation:
			return d.Me.Permissions.Has(support.PermDiplomacy)
		}
		return true
	}

	// attacks lists the members' battles for the attacks tab.
	attacks := func(ctx context.Context, d *pageData, filter string) {
		var rows []ui.AttackRow
		for _, m := range d.Alliance.Members {
			list, err := getReports(ctx, battle_reports.Query{PlayerID: m.PlayerID})
			if err != nil {
				continue
			}
			for _, rep := range list.Data {
				if filter == "31" && !rep.AttackerSide || filter == "32" && rep.AttackerSide {
					continue
				}
				other := rep.Defender.PlayerID
				if !rep.AttackerSide {
					other = rep.Attacker.PlayerID
				}
				row := ui.AttackRow{ReportID: rep.ReportID, Title: rep.Title(), Player: m.Username, OtherAlliance: "-", Tick: rep.Tick, Defending: !rep.AttackerSide}
				if ms, err := getMembership(ctx, player_alliance.Query{PlayerID: other}); err == nil && ms.Member {
					if a, err := getAlliance(ctx, alliances.Query{AllianceID: ms.AllianceID}); err == nil {
						row.OtherAlliance = a.Data.Name
					}
				}
				rows = append(rows, row)
			}
		}
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].Tick > rows[j].Tick })
		if len(rows) > MaxAttackRows {
			rows = rows[:MaxAttackRows]
		}
		d.Attacks, d.Filter = rows, filter
	}

	redirect := func(w http.ResponseWriter, r *http.Request, d *pageData, query string) {
		http.Redirect(w, r, "/"+d.WorldID+"/allianz"+query, http.StatusSeeOther)
	}

	r.Methods("GET").Path("/allianz").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if d.Village == nil {
			render(w, r, d)
			return
		}
		q := r.URL.Query()

		// The Embassy page's refuse / accept links (Alliance::procAlliance,
		// Alliance.php:61-70).
		if a, id := q.Get("a"), q.Get("d"); (a == "2" || a == "3") && id != "" && !d.Me.Member {
			invitationID, _ := uuid.Parse(id)
			for _, inv := range d.Invitations {
				if inv.InvitationID != invitationID {
					continue
				}
				var res cqrs.AppendResult
				var err error
				if a == "3" {
					var max int
					if alliance, aerr := getAlliance(r.Context(), alliances.Query{AllianceID: inv.AllianceID}); aerr == nil {
						max = alliance.Data.MaxMembers
					}
					res, err = commandBus.Dispatch(r.Context(), respond_to_invitation.AcceptCommand{
						WorldID: d.Village.WorldID, AllianceID: inv.AllianceID, InvitationID: inv.InvitationID, PlayerID: d.PlayerID,
						EmbassyLevel: d.EmbassyLevel, MaxMembers: max, CurrentTick: d.tick(),
					})
				} else {
					res, err = commandBus.Dispatch(r.Context(), respond_to_invitation.DeclineCommand{
						WorldID: d.Village.WorldID, AllianceID: inv.AllianceID, InvitationID: inv.InvitationID, PlayerID: d.PlayerID, CurrentTick: d.tick(),
					})
				}
				if err != nil {
					d.Errs["ally_accept"] = rootCause(err).Error()
					render(w, r, d)
					return
				}
				settle(r, res, d)
				break
			}
			redirect(w, r, d, "")
			return
		}

		// Another alliance's overview (allianz.php?aid=).
		if aid, err := uuid.Parse(q.Get("aid")); err == nil && (d.Alliance == nil || aid != d.Alliance.AllianceID) {
			a, err := getAlliance(r.Context(), alliances.Query{AllianceID: aid})
			if err != nil {
				redirect(w, r, d, "")
				return
			}
			d.Alliance, d.Foreign = a.Data, true
			render(w, r, d)
			return
		}
		if d.Alliance == nil {
			render(w, r, d) // the Embassy's found / join tables
			return
		}

		// Deleting one of the alliance's invitations (invite.tpl:43).
		if id := q.Get("d"); q.Get("o") == ui.OptionInvite && id != "" {
			if !can(d, ui.OptionInvite) {
				redirect(w, r, d, "")
				return
			}
			invitationID, _ := uuid.Parse(id)
			d.Tab, d.Option = ui.TabOptions, ui.OptionInvite
			res, err := commandBus.Dispatch(r.Context(), invite_to_alliance.WithdrawCommand{
				WorldID: d.Alliance.WorldID, AllianceID: d.Alliance.AllianceID, PlayerID: d.PlayerID, InvitationID: invitationID, CurrentTick: d.tick(),
			})
			if err != nil {
				d.Msg = rootCause(err).Error()
			} else {
				d = settle(r, res, d)
			}
			render(w, r, d)
			return
		}

		d.Tab = q.Get("s")
		if d.Tab == ui.TabAttacks {
			attacks(r.Context(), d, q.Get("f"))
		}
		render(w, r, d)
	})

	r.Methods("POST").Path("/allianz").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if d.Village == nil || d.Alliance == nil {
			redirect(w, r, d, "")
			return
		}
		d.Tab, d.Option = ui.TabOptions, r.FormValue("o")
		if !can(d, d.Option) {
			redirect(w, r, d, "")
			return
		}
		a := r.FormValue("a")
		world, alliance := d.Alliance.WorldID, d.Alliance.AllianceID
		var res cqrs.AppendResult
		var done string // the legacy success line
		err = nil

		switch d.Option {
		case ui.OptionAssign:
			memberID, _ := uuid.Parse(r.FormValue("a_user"))
			if a == "1" {
				res, err = commandBus.Dispatch(r.Context(), change_member_role.Command{
					WorldID: world, AllianceID: alliance, PlayerID: d.PlayerID, MemberID: memberID,
					Title: r.FormValue("a_titel"), Permissions: ui.PermissionsFromForm(r.FormValue), CurrentTick: d.tick(),
				})
				done = "Permissions updated"
			}
			if m, ok := d.Alliance.Member(memberID); ok {
				d.Member = &m
			}
		case ui.OptionKick:
			if a == "2" {
				memberID, _ := uuid.Parse(r.FormValue("a_user"))
				name := ""
				if m, ok := d.Alliance.Member(memberID); ok {
					name = m.Username
				}
				res, err = commandBus.Dispatch(r.Context(), kick_member.Command{
					WorldID: world, AllianceID: alliance, PlayerID: d.PlayerID, MemberID: memberID,
					SuccessorID: d.Alliance.Successor(memberID), CurrentTick: d.tick(),
				})
				done = name + " has been kicked from the alliance"
			}
		case ui.OptionDescription:
			if a == "3" {
				res, err = commandBus.Dispatch(r.Context(), update_alliance_description.Command{
					WorldID: world, AllianceID: alliance, PlayerID: d.PlayerID,
					Description: r.FormValue("be1"), Notice: r.FormValue("be2"), CurrentTick: d.tick(),
				})
			}
		case ui.OptionInvite:
			if a == "4" {
				name := strings.TrimSpace(r.FormValue("a_name"))
				cmd := invite_to_alliance.Command{WorldID: world, AllianceID: alliance, InviterID: d.PlayerID, InvitationID: uuid.New(), InviteeName: name, CurrentTick: d.tick()}
				if pl, perr := getPlayer(r.Context(), alliances.PlayerQuery{WorldID: world, Username: name}); perr == nil && pl.Found {
					cmd.InviteeID, cmd.InviteeAllianceID = pl.PlayerID, pl.AllianceID
				}
				res, err = commandBus.Dispatch(r.Context(), cmd)
				done = "Invite sent"
			}
		case ui.OptionDiplomacy:
			if a == "6" {
				tag := strings.TrimSpace(r.FormValue("a_name"))
				legacy, _ := strconv.Atoi(r.FormValue("dipl"))
				kind, _ := support.DiplomacyTypeOf(legacy)
				cmd := change_diplomacy.OfferCommand{
					WorldID: world, AllianceID: alliance, PlayerID: d.PlayerID, DiplomacyID: uuid.New(), TargetTag: tag, Type: kind,
					OffersMade: d.Alliance.OffersMade(kind), OffersReceived: d.Alliance.OffersReceived(kind), CurrentTick: d.tick(),
				}
				if r.FormValue("dipl") == "" {
					cmd.TargetTag = "" // NAME_OR_DIPL_EMPTY
				}
				if target, terr := getByTag(r.Context(), alliances.ByTagQuery{WorldID: world, Tag: tag}); terr == nil {
					cmd.TargetAllianceID = target.Data.AllianceID
					cmd.AlreadyRelated = d.Alliance.RelatedTo(target.Data.AllianceID)
				}
				res, err = commandBus.Dispatch(r.Context(), cmd)
				done = "Invite sent"
			}
		case ui.OptionCancelOffer, ui.OptionEndRelation:
			id, _ := uuid.Parse(r.FormValue("id"))
			res, err = commandBus.Dispatch(r.Context(), change_diplomacy.CancelCommand{
				WorldID: world, AllianceID: alliance, PlayerID: d.PlayerID, DiplomacyID: id, CurrentTick: d.tick(),
			})
			d.Option = ui.OptionDiplomacy
		case ui.OptionDenyOffer, ui.OptionAcceptOffer:
			id, _ := uuid.Parse(r.FormValue("id"))
			cmd := change_diplomacy.RespondCommand{WorldID: world, AllianceID: alliance, PlayerID: d.PlayerID, DiplomacyID: id, Accept: d.Option == ui.OptionAcceptOffer, CurrentTick: d.tick()}
			for _, rel := range d.Alliance.ForeignOffers() {
				if rel.DiplomacyID == id {
					cmd.ProposerAllianceID, cmd.Type = rel.ProposerID, rel.Type
				}
			}
			res, err = commandBus.Dispatch(r.Context(), cmd)
			d.Option = ui.OptionDiplomacy
		case ui.OptionQuit:
			if a == "11" {
				cmd := leave_alliance.Command{WorldID: world, AllianceID: alliance, PlayerID: d.PlayerID, CurrentTick: d.tick()}
				if id, perr := uuid.Parse(r.FormValue("new_founder")); perr == nil {
					cmd.NewFounderID = id
					if m, ok := d.Alliance.Member(id); ok {
						cmd.NewFounderEmbassyLevel = m.EmbassyLevel
					}
				}
				res, err = commandBus.Dispatch(r.Context(), cmd)
				if err == nil {
					settle(r, res, d)
					redirect(w, r, d, "")
					return
				}
			}
		case ui.OptionChangeName:
			if a == "100" {
				tag, name := strings.TrimSpace(r.FormValue("ally1")), strings.TrimSpace(r.FormValue("ally2"))
				cmd := update_alliance_description.RenameCommand{WorldID: world, AllianceID: alliance, PlayerID: d.PlayerID, Tag: tag, Name: name, CurrentTick: d.tick()}
				if list, lerr := getList(r.Context(), alliances.ListQuery{WorldID: world}); lerr == nil {
					cmd.TagTaken, cmd.NameTaken = list.Tags[tag], list.Names[name]
				}
				res, err = commandBus.Dispatch(r.Context(), cmd)
				done = "Name or Tag changed"
			}
		}

		switch {
		case err != nil:
			d.Msg = rootCause(err).Error()
		case res.GlobalPosition > 0:
			d.Msg = done
			member := d.Member
			d = settle(r, res, d)
			if member != nil {
				if m, ok := d.Alliance.Member(member.PlayerID); ok {
					d.Member = &m
				}
			}
		}
		render(w, r, d)
	})

	r.Methods("POST").Path("/allianz/found").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := load(r.Context(), mux.Vars(r)["worldId"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if d.Village == nil {
			render(w, r, d)
			return
		}
		tag, name := strings.TrimSpace(r.FormValue("ally1")), strings.TrimSpace(r.FormValue("ally2"))
		d.Values["ally1"], d.Values["ally2"] = tag, name
		cmd := create_alliance.Command{
			WorldID: d.Village.WorldID, AllianceID: uuid.New(), PlayerID: d.PlayerID, Name: name, Tag: tag,
			EmbassyLevel: d.EmbassyLevel, MemberOfAllianceID: d.Me.AllianceID, CurrentTick: d.tick(),
		}
		if list, lerr := getList(r.Context(), alliances.ListQuery{WorldID: d.Village.WorldID}); lerr == nil {
			cmd.TagTaken, cmd.NameTaken = list.Tags[tag], list.Names[name]
		}
		res, err := commandBus.Dispatch(r.Context(), cmd)
		if err != nil {
			cause := rootCause(err)
			switch {
			case errors.Is(cause, create_alliance.ErrTagEmpty), errors.Is(cause, create_alliance.ErrTagTaken), errors.Is(cause, create_alliance.ErrTagTooLong):
				d.Errs["ally1"] = cause.Error()
			case errors.Is(cause, create_alliance.ErrNameEmpty), errors.Is(cause, create_alliance.ErrNameTaken), errors.Is(cause, create_alliance.ErrNameTooLong):
				d.Errs["ally2"] = cause.Error()
			case errors.Is(cause, create_alliance.ErrAlreadyMember):
				d.Errs["ally3"] = cause.Error()
			default:
				d.Errs["ally4"] = cause.Error()
			}
			render(w, r, d)
			return
		}
		settle(r, res, d)
		redirect(w, r, d, "")
	})
	return r
}

func rootCause(err error) error {
	for {
		inner := errors.Unwrap(err)
		if inner == nil {
			return err
		}
		err = inner
	}
}
