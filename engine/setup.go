package engine

import (
	"context"
	"cqrs-travian/engine/processors/bot_decisions"
	"cqrs-travian/engine/processors/building_completion"
	"cqrs-travian/engine/processors/celebration_completion"
	"cqrs-travian/engine/processors/demolition_completion"
	"cqrs-travian/engine/processors/join_verified_users"
	"cqrs-travian/engine/processors/merchant_movement"
	"cqrs-travian/engine/processors/multihunter"
	"cqrs-travian/engine/processors/research_completion"
	"cqrs-travian/engine/processors/starvation"
	"cqrs-travian/engine/processors/trade_payment"
	"cqrs-travian/engine/processors/troop_movement"
	"cqrs-travian/engine/processors/troop_training_completion"
	"cqrs-travian/engine/processors/troop_upgrade_completion"
	"cqrs-travian/engine/processors/village_creation"
	"cqrs-travian/engine/processors/village_founding"
	"cqrs-travian/engine/processors/weekly_medals"
	"cqrs-travian/engine/processors/welcome_message"
	"cqrs-travian/engine/processors/world_progression"
	"cqrs-travian/engine/slices/accept_trade_offer"
	"cqrs-travian/engine/slices/accounts_by_email"
	"cqrs-travian/engine/slices/activate_plus"
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/advance_tick"
	"cqrs-travian/engine/slices/alliances"
	"cqrs-travian/engine/slices/archive_report"
	"cqrs-travian/engine/slices/authenticate_user"
	"cqrs-travian/engine/slices/award_medals"
	"cqrs-travian/engine/slices/battle_reports"
	"cqrs-travian/engine/slices/bot_players"
	"cqrs-travian/engine/slices/buildings_under_construction"
	"cqrs-travian/engine/slices/buy_gold"
	"cqrs-travian/engine/slices/cancel_building"
	"cqrs-travian/engine/slices/celebrations_in_progress"
	"cqrs-travian/engine/slices/change_diplomacy"
	"cqrs-travian/engine/slices/change_member_role"
	"cqrs-travian/engine/slices/change_profile"
	"cqrs-travian/engine/slices/complete_building"
	"cqrs-travian/engine/slices/complete_research"
	"cqrs-travian/engine/slices/complete_troop_training"
	"cqrs-travian/engine/slices/complete_troop_upgrade"
	"cqrs-travian/engine/slices/create_alliance"
	"cqrs-travian/engine/slices/create_trade_offer"
	"cqrs-travian/engine/slices/create_user_account"
	"cqrs-travian/engine/slices/create_village"
	"cqrs-travian/engine/slices/create_world"
	"cqrs-travian/engine/slices/culture_points"
	"cqrs-travian/engine/slices/delete_report"
	"cqrs-travian/engine/slices/demolish_building"
	"cqrs-travian/engine/slices/demolitions_in_progress"
	"cqrs-travian/engine/slices/destroy_building"
	"cqrs-travian/engine/slices/direct_links"
	"cqrs-travian/engine/slices/enlist_bot"
	"cqrs-travian/engine/slices/finish_construction"
	"cqrs-travian/engine/slices/found_village"
	"cqrs-travian/engine/slices/gold_balance"
	"cqrs-travian/engine/slices/hold_celebration"
	"cqrs-travian/engine/slices/invite_to_alliance"
	"cqrs-travian/engine/slices/join_world"
	"cqrs-travian/engine/slices/kick_member"
	"cqrs-travian/engine/slices/leave_alliance"
	"cqrs-travian/engine/slices/medals_due"
	"cqrs-travian/engine/slices/merchants_en_route"
	"cqrs-travian/engine/slices/messages"
	"cqrs-travian/engine/slices/npc_trade"
	"cqrs-travian/engine/slices/oases"
	"cqrs-travian/engine/slices/player_alliance"
	"cqrs-travian/engine/slices/player_medals"
	"cqrs-travian/engine/slices/player_notes"
	"cqrs-travian/engine/slices/player_profiles"
	"cqrs-travian/engine/slices/player_villages"
	"cqrs-travian/engine/slices/players_due_welcome"
	"cqrs-travian/engine/slices/players_without_village"
	"cqrs-travian/engine/slices/plus_features"
	preffered_quadrant "cqrs-travian/engine/slices/preferred_quadrant"
	"cqrs-travian/engine/slices/queue_building"
	"cqrs-travian/engine/slices/queue_troops"
	"cqrs-travian/engine/slices/read_report"
	"cqrs-travian/engine/slices/rename_village"
	"cqrs-travian/engine/slices/research_in_progress"
	"cqrs-travian/engine/slices/resolve_oasis_raid"
	"cqrs-travian/engine/slices/respond_to_invitation"
	"cqrs-travian/engine/slices/running_worlds"
	"cqrs-travian/engine/slices/save_direct_links"
	"cqrs-travian/engine/slices/save_notes"
	"cqrs-travian/engine/slices/send_back_reinforcement"
	"cqrs-travian/engine/slices/send_message"
	"cqrs-travian/engine/slices/send_resources"
	"cqrs-travian/engine/slices/send_troops"
	"cqrs-travian/engine/slices/session"
	"cqrs-travian/engine/slices/settlers_en_route"
	"cqrs-travian/engine/slices/spawn_oasis"
	"cqrs-travian/engine/slices/spawnable_tiles_collection"
	"cqrs-travian/engine/slices/start_research"
	"cqrs-travian/engine/slices/start_troop_upgrade"
	"cqrs-travian/engine/slices/starve_troops"
	"cqrs-travian/engine/slices/starving_villages"
	"cqrs-travian/engine/slices/statistics"
	"cqrs-travian/engine/slices/trade_offers"
	"cqrs-travian/engine/slices/trade_payments_due"
	"cqrs-travian/engine/slices/troop_arrival"
	"cqrs-travian/engine/slices/troop_upgrades_in_progress"
	"cqrs-travian/engine/slices/troops_en_route"
	"cqrs-travian/engine/slices/troops_in_training"
	"cqrs-travian/engine/slices/trusted_login"
	"cqrs-travian/engine/slices/update_alliance_description"
	"cqrs-travian/engine/slices/verified_users_to_join"
	"cqrs-travian/engine/slices/verify_user_account"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/slices/world_listing"
	"cqrs-travian/engine/slices/world_map"
	"cqrs-travian/engine/slices/worlds_without_multihunter"
	"cqrs-travian/screens/a2b"
	"cqrs-travian/screens/allianz"
	"cqrs-travian/screens/build"
	debug_console2 "cqrs-travian/screens/debug_console"
	"cqrs-travian/screens/discord_auth"
	"cqrs-travian/screens/dorf1"
	"cqrs-travian/screens/dorf2"
	"cqrs-travian/screens/guide"
	"cqrs-travian/screens/homepage"
	"cqrs-travian/screens/karte"
	"cqrs-travian/screens/karte_detail"
	"cqrs-travian/screens/layout"
	"cqrs-travian/screens/login"
	messages_screen "cqrs-travian/screens/messages"
	"cqrs-travian/screens/plus"
	"cqrs-travian/screens/reports"
	"cqrs-travian/screens/signup"
	"cqrs-travian/screens/spieler"
	"cqrs-travian/screens/statistiken"
	"cqrs-travian/screens/switch_village"
	"cqrs-travian/screens/tutorial"
	"cqrs-travian/screens/warsim"
	"cqrs-travian/screens/welcome"
	"net/http"
	"slices"
	"strings"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/automation"
	"github.com/terraskye/eventsourcing/dashboard"
	"github.com/terraskye/eventsourcing/projection"
)

// EventStore is an event store whose global log can be read, as the debug
// screens need.
type EventStore interface {
	cqrs.EventStore
	cqrs.GlobalReader
}

// Setup wires the slices, screens and background processes together.
type Setup struct {
	eventStore      EventStore
	projectionStore projection.Store
	automationStore automation.Store
	runners         map[string]*projection.Runner
	automations     []string
	background      []func(context.Context) error
}

// NewSetup wires against the stores: the automation store keeps the leases,
// pauses and statuses of the automations, and decides how far they reach.
func NewSetup(eventStore EventStore, projectionStore projection.Store, automationStore automation.Store) *Setup {
	return &Setup{
		eventStore:      eventStore,
		projectionStore: projectionStore,
		automationStore: automationStore,
		runners:         make(map[string]*projection.Runner),
	}
}

// Run runs every projection and automation registered until ctx is done or
// one of them fails, and returns the first failure.
func (s *Setup) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errc := make(chan error, len(s.background))
	for _, run := range s.background {
		go func() { errc <- run(ctx) }()
	}

	var first error
	for range s.background {
		if err := <-errc; err != nil && ctx.Err() == nil && first == nil {
			first = err
			cancel()
		}
	}
	return first
}

// NudgeAfterCommands returns command bus middleware that wakes every
// projection runner after a successful command, so a read model sees the
// command's events at once instead of at the runner's next poll. Register
// it before the command handlers; it looks the runners up at dispatch
// time, so it covers the projections registered later too.
func (s *Setup) NudgeAfterCommands() cqrs.CommandHandlerMiddleware {
	return func(next cqrs.CommandHandler[cqrs.Command]) cqrs.CommandHandler[cqrs.Command] {
		return func(ctx context.Context, command cqrs.Command) (cqrs.AppendResult, error) {
			result, err := next(ctx, command)
			if err == nil {
				for _, runner := range s.runners {
					runner.Nudge()
				}
			}
			return result, err
		}
	}
}

func (s *Setup) runProjection(definition projection.Definition) *projection.Runner {
	runner := projection.NewRunner(definition, s.eventStore, s.projectionStore)
	s.runners[runner.Name()] = runner
	s.background = append(s.background, runner.Run)
	return runner
}

// runAutomation runs the automation d describes, on the setup's automation
// store.
func runAutomation[T any](s *Setup, d automation.Definition[T]) {
	d.Store = s.automationStore
	runner := automation.NewRunner(d)
	s.automations = append(s.automations, runner.Name())
	s.background = append(s.background, runner.Run)
}

func (s *Setup) RegisterQueryHandlers(queryBus *cqrs.QueryBus) {

	cqrs.RegisterQueryHandlerFunc(queryBus, world_listing.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, spawnable_tiles_collection.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, preffered_quadrant.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, active_session.HandleGetSessionQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, world_map.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, world_map.HandleClusterQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, world_map.HandleVillageLocationQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, village_overview.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, player_villages.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, culture_points.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, battle_reports.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, accounts_by_email.HandleFindAccountByEmailQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, world_map.HandleTileQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, world_map.HandleVillageByNameQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, oases.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, messages.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, messages.HandleMessageQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, messages.HandlePlayerQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, gold_balance.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, plus_features.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, player_profiles.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, direct_links.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, player_notes.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, player_medals.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, player_medals.HandleAllianceQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, statistics.HandleAllianceTop10Query)
	cqrs.RegisterQueryHandlerFunc(queryBus, statistics.HandlePageQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, statistics.HandlePlayerQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, statistics.HandleTop10Query)
	cqrs.RegisterQueryHandlerFunc(queryBus, statistics.HandleVillagePageQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, statistics.HandleGeneralQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, trade_offers.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, trade_offers.HandleOwnQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, alliances.HandleQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, alliances.HandleByTagQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, alliances.HandleListQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, alliances.HandleInvitationsQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, alliances.HandlePlayerQuery)
	cqrs.RegisterQueryHandlerFunc(queryBus, player_alliance.HandleQuery)
}

func (s *Setup) RegisterCommandHandlers(commandBus *cqrs.CommandBus, eventStore cqrs.EventStore) {
	cqrs.Register(commandBus, create_world.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, create_user_account.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, verify_user_account.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, join_world.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, create_village.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, trusted_login.NewTrustedCommandHandler(eventStore))
	cqrs.Register(commandBus, session.NewSwitchActiveVillageCommandHandler(eventStore))
	cqrs.Register(commandBus, advance_tick.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, authenticate_user.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, queue_building.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, queue_troops.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, start_research.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, start_troop_upgrade.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, found_village.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, found_village.NewSettleCommandHandler(eventStore))
	cqrs.Register(commandBus, found_village.NewAnnounceCommandHandler(eventStore))
	cqrs.Register(commandBus, hold_celebration.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, hold_celebration.NewCompleteCommandHandler(eventStore))
	cqrs.Register(commandBus, send_resources.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, send_resources.NewDeliverCommandHandler(eventStore))
	cqrs.Register(commandBus, send_resources.NewReturnCommandHandler(eventStore))
	cqrs.Register(commandBus, send_troops.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, send_troops.NewReturnCommandHandler(eventStore))
	cqrs.Register(commandBus, send_troops.NewCancelCommandHandler(eventStore))
	cqrs.Register(commandBus, send_troops.NewRecordConquestCommandHandler(eventStore))
	cqrs.Register(commandBus, troop_arrival.NewReinforceCommandHandler(eventStore))
	cqrs.Register(commandBus, send_back_reinforcement.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, starve_troops.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, change_profile.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, save_direct_links.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, enlist_bot.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, rename_village.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, troop_arrival.NewResolveBattleCommandHandler(eventStore))
	cqrs.Register(commandBus, troop_arrival.NewScoutCommandHandler(eventStore))
	cqrs.Register(commandBus, spawn_oasis.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, resolve_oasis_raid.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, found_village.NewTurnBackCommandHandler(eventStore))
	cqrs.Register(commandBus, found_village.NewReturnCommandHandler(eventStore))
	cqrs.Register(commandBus, cancel_building.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, complete_building.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, demolish_building.NewDemolishCommandHandler(eventStore))
	cqrs.Register(commandBus, demolish_building.NewCompleteDemolitionCommandHandler(eventStore))
	cqrs.Register(commandBus, demolish_building.NewCancelDemolitionCommandHandler(eventStore))
	cqrs.Register(commandBus, complete_research.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, complete_troop_training.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, complete_troop_upgrade.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, send_message.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, send_message.NewReadCommandHandler(eventStore))
	cqrs.Register(commandBus, read_report.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, delete_report.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, archive_report.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, send_message.NewDeleteCommandHandler(eventStore))
	cqrs.Register(commandBus, send_message.NewArchiveCommandHandler(eventStore))
	cqrs.Register(commandBus, save_notes.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, award_medals.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, send_message.NewSendIGMCommandHandler(eventStore))
	cqrs.Register(commandBus, buy_gold.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, activate_plus.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, finish_construction.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, npc_trade.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, create_trade_offer.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, create_trade_offer.NewCancelCommandHandler(eventStore))
	cqrs.Register(commandBus, accept_trade_offer.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, accept_trade_offer.NewPayCommandHandler(eventStore))
	cqrs.Register(commandBus, create_alliance.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, invite_to_alliance.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, invite_to_alliance.NewWithdrawCommandHandler(eventStore))
	cqrs.Register(commandBus, respond_to_invitation.NewAcceptCommandHandler(eventStore))
	cqrs.Register(commandBus, respond_to_invitation.NewDeclineCommandHandler(eventStore))
	cqrs.Register(commandBus, leave_alliance.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, kick_member.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, change_member_role.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, update_alliance_description.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, update_alliance_description.NewRenameCommandHandler(eventStore))
	cqrs.Register(commandBus, change_diplomacy.NewOfferCommandHandler(eventStore))
	cqrs.Register(commandBus, change_diplomacy.NewRespondCommandHandler(eventStore))
	cqrs.Register(commandBus, change_diplomacy.NewCancelCommandHandler(eventStore))
}

// RegisterProjectors runs the projections that keep the read models up to date.
func (s *Setup) RegisterProjectors() {
	s.runProjection(processorDefinition(world_listing.ProjectionName, world_listing.NewProjector(), world_listing.Reset))
	s.runProjection(processorDefinition(spawnable_tiles_collection.ProjectionName, spawnable_tiles_collection.NewProjector(), spawnable_tiles_collection.Reset))
	s.runProjection(processorDefinition(preffered_quadrant.ProjectionName, preffered_quadrant.NewProjector(), preffered_quadrant.Reset))
	s.runProjection(accounts_by_email.NewProjection())
	s.runProjection(processorDefinition(active_session.ProjectionName, active_session.NewProjector(), active_session.Reset))
	s.runProjection(processorDefinition(world_map.ProjectionName, world_map.NewProjector(), world_map.Reset))
	s.runProjection(village_overview.NewProjection())
	s.runProjection(player_villages.NewProjection())
	s.runProjection(culture_points.NewProjection())
	s.runProjection(battle_reports.NewProjection())
	s.runProjection(oases.NewProjection())
	s.runProjection(messages.NewProjection())
	s.runProjection(gold_balance.NewProjection())
	s.runProjection(plus_features.NewProjection())
	s.runProjection(player_profiles.NewProjection())
	s.runProjection(direct_links.NewProjection())
	s.runProjection(player_notes.NewProjection())
	s.runProjection(player_medals.NewProjection())
	s.runProjection(statistics.NewProjection())
	s.runProjection(trade_offers.NewProjection())
	s.runProjection(alliances.NewProjection())
	s.runProjection(player_alliance.NewProjection())
}

func (s *Setup) RegisterScreens(queryBus *cqrs.QueryBus, commandBus *cqrs.CommandBus, router *mux.Router, auth *mux.Router, serverOpts []kithttp.ServerOption, discordCfg discord_auth.Config) {
	homepage.MakeHttpHandler(router, serverOpts, queryBus)
	guide.MakeHttpHandler(router, serverOpts)
	tutorial.MakeHttpHandler(router, serverOpts)
	signup.MakeHttpHandler(router, serverOpts, commandBus)
	// Debug: spawn bot players (the other debug routes are in RegisterDebug,
	// which has no command bus).
	enlist_bot.MakeHttpHandler(router, commandBus)
	welcome.MakeHttpHandler(router, serverOpts, commandBus)
	login.MakeHttpHandler(router, serverOpts, commandBus)
	discord_auth.MakeHttpHandler(router, discordCfg, queryBus, commandBus)

	auth.Use(layout.ChromeMiddleware(queryBus))
	dorf1.MakeHttpHandler(auth, serverOpts, queryBus)
	dorf2.MakeHttpHandler(auth, serverOpts, queryBus)
	build.MakeHttpHandler(auth, serverOpts, queryBus, commandBus)
	switch_village.MakeHttpHandler(auth, serverOpts, queryBus, commandBus)
	reports.MakeHttpHandler(auth, serverOpts, queryBus, commandBus)
	messages_screen.MakeHttpHandler(auth, serverOpts, queryBus, commandBus)
	plus.MakeHttpHandler(auth, serverOpts, queryBus, commandBus)
	statistiken.MakeHttpHandler(auth, serverOpts, queryBus)
	spieler.MakeHttpHandler(auth, serverOpts, queryBus, commandBus)
	allianz.MakeHttpHandler(auth, serverOpts, queryBus, commandBus)
	karte_detail.MakeHttpHandler(auth, serverOpts, queryBus)
	a2b.MakeHttpHandler(auth, serverOpts, queryBus, commandBus)
	warsim.MakeHttpHandler(auth, serverOpts, queryBus)
	karte.MakeHttpHandler(auth, serverOpts, queryBus)
}

// RegisterDebug registers the debug screens, among them the projection
// dashboard with the event log. Call it last: the dashboard shows the runners
// registered before it.
func (s *Setup) RegisterDebug(queryBus *cqrs.QueryBus, router *mux.Router, serverOpts []kithttp.ServerOption) {
	eventStore := s.eventStore

	create_world.MakeHttpHandler(router, serverOpts, eventStore)
	join_world.MakeHttpHandler(router, serverOpts, eventStore)
	{
		runners := make([]*projection.Runner, 0, len(s.runners))
		for _, runner := range s.runners {
			runners = append(runners, runner)
		}
		slices.SortFunc(runners, func(a, b *projection.Runner) int { return strings.Compare(a.Name(), b.Name()) })

		d := dashboard.New(s.projectionStore,
			dashboard.WithTitle("cqrs-travian"),
			dashboard.WithRunners(runners...),
			dashboard.WithReset(),
			dashboard.WithAutomations(s.automationStore, s.automations...),
			dashboard.WithPause(),
			dashboard.WithEvents(eventStore),
		)
		router.PathPrefix("/debug/dashboard/").Handler(http.StripPrefix("/debug/dashboard", d))
		router.Path("/debug/game-events").Handler(http.RedirectHandler("/debug/dashboard/", http.StatusFound))
	}
	session.MakeDebugHttpHandler(router, serverOpts, queryBus, eventStore)

	{
		registry := debug_console2.NewRegistry()

		debug_console2.RegisterCommand(registry, "create_world.Command", create_world.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "create_user_account.Command", create_user_account.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "verify_user_account.Command", verify_user_account.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "join_world.Command", join_world.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "create_village.Command", create_village.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "trusted_login.TrustedCommand", trusted_login.NewTrustedCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "session.SwitchActiveVillageCommand", session.NewSwitchActiveVillageCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "advance_tick.Command", advance_tick.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "authenticate_user.Command", authenticate_user.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "queue_building.Command", queue_building.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "cancel_building.Command", cancel_building.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "complete_building.Command", complete_building.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "demolish_building.DemolishBuildingCommand", demolish_building.NewDemolishCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "demolish_building.CompleteDemolitionCommand", demolish_building.NewCompleteDemolitionCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "demolish_building.CancelDemolitionCommand", demolish_building.NewCancelDemolitionCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "found_village.Command", found_village.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "found_village.SettleCommand", found_village.NewSettleCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "found_village.AnnounceCommand", found_village.NewAnnounceCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "hold_celebration.Command", hold_celebration.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "send_resources.Command", send_resources.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "send_troops.Command", send_troops.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "send_back_reinforcement.Command", send_back_reinforcement.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "enlist_bot.Command", enlist_bot.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "troop_arrival.ResolveBattleCommand", troop_arrival.NewResolveBattleCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "troop_arrival.ScoutCommand", troop_arrival.NewScoutCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "spawn_oasis.Command", spawn_oasis.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "resolve_oasis_raid.Command", resolve_oasis_raid.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "send_troops.RecordConquestCommand", send_troops.NewRecordConquestCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "found_village.TurnBackCommand", found_village.NewTurnBackCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "found_village.ReturnCommand", found_village.NewReturnCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "destroy_building.Command", destroy_building.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "queue_troops.Command", queue_troops.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "start_troop_upgrade.Command", start_troop_upgrade.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "complete_troop_upgrade.Command", complete_troop_upgrade.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "complete_troop_training.Command", complete_troop_training.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "start_research.Command", start_research.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "complete_research.Command", complete_research.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "send_message.Command", send_message.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "send_message.ReadCommand", send_message.NewReadCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "read_report.Command", read_report.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "delete_report.Command", delete_report.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "send_message.DeleteCommand", send_message.NewDeleteCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "send_message.SendIGMCommand", send_message.NewSendIGMCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "buy_gold.Command", buy_gold.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "activate_plus.Command", activate_plus.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "award_medals.Command", award_medals.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "finish_construction.Command", finish_construction.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "npc_trade.Command", npc_trade.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "create_trade_offer.Command", create_trade_offer.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "create_trade_offer.CancelCommand", create_trade_offer.NewCancelCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "accept_trade_offer.Command", accept_trade_offer.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "accept_trade_offer.PayCommand", accept_trade_offer.NewPayCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "create_alliance.Command", create_alliance.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "invite_to_alliance.Command", invite_to_alliance.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "respond_to_invitation.AcceptCommand", respond_to_invitation.NewAcceptCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "leave_alliance.Command", leave_alliance.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "kick_member.Command", kick_member.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "change_member_role.Command", change_member_role.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "update_alliance_description.Command", update_alliance_description.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "change_diplomacy.OfferCommand", change_diplomacy.NewOfferCommandHandler(eventStore))

		debug_console2.RegisterQuery(registry, "world_listing.Query", world_listing.HandleQuery)
		debug_console2.RegisterQuery(registry, "spawnable_tiles_collection.Query", spawnable_tiles_collection.HandleQuery)
		debug_console2.RegisterQuery(registry, "preferred_quadrant.Query", preffered_quadrant.HandleQuery)
		debug_console2.RegisterQuery(registry, "active_session.GetSessionQuery", active_session.HandleGetSessionQuery)
		debug_console2.RegisterQuery(registry, "world_map.Query", world_map.HandleQuery)
		debug_console2.RegisterQuery(registry, "world_map.ClusterQuery", world_map.HandleClusterQuery)
		debug_console2.RegisterQuery(registry, "world_map.VillageLocationQuery", world_map.HandleVillageLocationQuery)
		debug_console2.RegisterQuery(registry, "accounts_by_email.FindAccountByEmailQuery", accounts_by_email.HandleFindAccountByEmailQuery)
		debug_console2.RegisterQuery(registry, "village_overview.Query", village_overview.HandleQuery)
		debug_console2.RegisterQuery(registry, "player_villages.Query", player_villages.HandleQuery)
		debug_console2.RegisterQuery(registry, "culture_points.Query", culture_points.HandleQuery)
		debug_console2.RegisterQuery(registry, "battle_reports.Query", battle_reports.HandleQuery)
		debug_console2.RegisterQuery(registry, "world_map.TileQuery", world_map.HandleTileQuery)
		debug_console2.RegisterQuery(registry, "world_map.VillageByNameQuery", world_map.HandleVillageByNameQuery)
		debug_console2.RegisterQuery(registry, "oases.Query", oases.HandleQuery)
		debug_console2.RegisterQuery(registry, "messages.Query", messages.HandleQuery)
		debug_console2.RegisterQuery(registry, "messages.MessageQuery", messages.HandleMessageQuery)
		debug_console2.RegisterQuery(registry, "messages.PlayerQuery", messages.HandlePlayerQuery)
		debug_console2.RegisterQuery(registry, "gold_balance.Query", gold_balance.HandleQuery)
		debug_console2.RegisterQuery(registry, "plus_features.Query", plus_features.HandleQuery)
		debug_console2.RegisterQuery(registry, "statistics.PageQuery", statistics.HandlePageQuery)
		debug_console2.RegisterQuery(registry, "statistics.PlayerQuery", statistics.HandlePlayerQuery)
		debug_console2.RegisterQuery(registry, "statistics.Top10Query", statistics.HandleTop10Query)
		debug_console2.RegisterQuery(registry, "statistics.VillagePageQuery", statistics.HandleVillagePageQuery)
		debug_console2.RegisterQuery(registry, "statistics.GeneralQuery", statistics.HandleGeneralQuery)
		debug_console2.RegisterQuery(registry, "trade_offers.Query", trade_offers.HandleQuery)
		debug_console2.RegisterQuery(registry, "trade_offers.OwnQuery", trade_offers.HandleOwnQuery)
		debug_console2.RegisterQuery(registry, "alliances.Query", alliances.HandleQuery)
		debug_console2.RegisterQuery(registry, "alliances.ByTagQuery", alliances.HandleByTagQuery)
		debug_console2.RegisterQuery(registry, "alliances.ListQuery", alliances.HandleListQuery)
		debug_console2.RegisterQuery(registry, "alliances.InvitationsQuery", alliances.HandleInvitationsQuery)
		debug_console2.RegisterQuery(registry, "alliances.PlayerQuery", alliances.HandlePlayerQuery)
		debug_console2.RegisterQuery(registry, "player_alliance.Query", player_alliance.HandleQuery)

		debug_console2.MakeHttpHandler(router, registry)
	}
}

// RegisterAutomations runs the automations, each with the projection that
// keeps its todo list. Call it after RegisterProjectors: join_verified_users
// waits for the read models it queries.
func (s *Setup) RegisterAutomations(queryBus *cqrs.QueryBus, commandBus *cqrs.CommandBus) {
	{
		list := verified_users_to_join.NewTodoList()
		todoList := s.runProjection(verified_users_to_join.NewProjection(list))
		waitFor := []automation.Dependency{
			s.runners[world_map.ProjectionName],
			s.runners[preffered_quadrant.ProjectionName],
			s.runners[spawnable_tiles_collection.ProjectionName],
		}
		runAutomation(s, join_verified_users.NewAutomation(list, todoList, waitFor, commandBus, queryBus))
	}
	{
		list := players_without_village.NewTodoList()
		todoList := s.runProjection(players_without_village.NewProjection(list))
		runAutomation(s, village_creation.NewAutomation(list, todoList, commandBus))
	}
	{
		list := running_worlds.NewTodoList()
		todoList := s.runProjection(running_worlds.NewProjection(list))
		runAutomation(s, world_progression.NewAutomation(list, todoList, commandBus))
	}
	{
		list := worlds_without_multihunter.NewTodoList()
		todoList := s.runProjection(worlds_without_multihunter.NewProjection(list))
		runAutomation(s, multihunter.NewAutomation(list, todoList, commandBus))
	}
	{
		list := buildings_under_construction.NewTodoList()
		todoList := s.runProjection(buildings_under_construction.NewProjection(list))
		runAutomation(s, building_completion.NewAutomation(list, todoList, commandBus))
	}
	{
		list := demolitions_in_progress.NewTodoList()
		todoList := s.runProjection(demolitions_in_progress.NewProjection(list))
		runAutomation(s, demolition_completion.NewAutomation(list, todoList, commandBus))
	}
	{
		list := research_in_progress.NewTodoList()
		todoList := s.runProjection(research_in_progress.NewProjection(list))
		runAutomation(s, research_completion.NewAutomation(list, todoList, commandBus))
	}
	{
		list := troops_in_training.NewTodoList()
		todoList := s.runProjection(troops_in_training.NewProjection(list))
		runAutomation(s, troop_training_completion.NewAutomation(list, todoList, commandBus))
	}
	{
		list := troop_upgrades_in_progress.NewTodoList()
		todoList := s.runProjection(troop_upgrades_in_progress.NewProjection(list))
		runAutomation(s, troop_upgrade_completion.NewAutomation(list, todoList, commandBus))
	}
	{
		list := settlers_en_route.NewTodoList()
		todoList := s.runProjection(settlers_en_route.NewProjection(list))
		waitFor := []automation.Dependency{s.runners[world_map.ProjectionName]}
		runAutomation(s, village_founding.NewAutomation(list, todoList, waitFor, commandBus, queryBus))
	}
	{
		list := troops_en_route.NewTodoList()
		todoList := s.runProjection(troops_en_route.NewProjection(list))
		waitFor := []automation.Dependency{s.runners[culture_points.ProjectionName], s.runners[plus_features.ProjectionName], s.runners[world_map.ProjectionName]}
		runAutomation(s, troop_movement.NewAutomation(list, todoList, waitFor, commandBus, queryBus))
	}
	{
		list := merchants_en_route.NewTodoList()
		todoList := s.runProjection(merchants_en_route.NewProjection(list))
		runAutomation(s, merchant_movement.NewAutomation(list, todoList, commandBus))
	}
	{
		list := celebrations_in_progress.NewTodoList()
		todoList := s.runProjection(celebrations_in_progress.NewProjection(list))
		runAutomation(s, celebration_completion.NewAutomation(list, todoList, commandBus))
	}
	{
		list := medals_due.NewTodoList()
		todoList := s.runProjection(medals_due.NewProjection(list))
		waitFor := []automation.Dependency{s.runners[statistics.ProjectionName]}
		runAutomation(s, weekly_medals.NewAutomation(list, todoList, waitFor, commandBus, queryBus))
	}
	{
		list := starving_villages.NewTodoList()
		todoList := s.runProjection(starving_villages.NewProjection(list))
		runAutomation(s, starvation.NewAutomation(list, todoList, commandBus))
	}
	{
		list := bot_players.NewTodoList()
		todoList := s.runProjection(bot_players.NewProjection(list))
		getVillage := cqrs.NewQueryGateway[village_overview.Query, *village_overview.ReadModel](queryBus)
		runAutomation(s, bot_decisions.NewAutomation(list, todoList, commandBus, bot_decisions.VillageQuery(getVillage), s.runners[village_overview.ProjectionName]))
	}
	{
		list := players_due_welcome.NewTodoList()
		todoList := s.runProjection(players_due_welcome.NewProjection(list))
		runAutomation(s, welcome_message.NewAutomation(list, todoList, commandBus))
	}
	{
		list := trade_payments_due.NewTodoList()
		todoList := s.runProjection(trade_payments_due.NewProjection(list))
		runAutomation(s, trade_payment.NewAutomation(list, todoList, commandBus))
	}
}

// processorDefinition describes a projection kept by processor; reset
// empties its read model so the dashboard can rebuild it.
func processorDefinition(name string, processor *cqrs.EventGroupProcessor, reset func(context.Context) error) projection.Definition {
	return projection.Definition{
		Name:       name,
		Handler:    processor,
		EventTypes: processor.StreamFilter(),
		Reset:      reset,
	}
}
