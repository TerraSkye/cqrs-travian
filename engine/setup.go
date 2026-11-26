package engine

import (
	"context"
	"cqrs-travian/engine/processors/building_completion"
	"cqrs-travian/engine/processors/celebration_completion"
	"cqrs-travian/engine/processors/culture_point_accrual"
	"cqrs-travian/engine/processors/demolition_completion"
	"cqrs-travian/engine/processors/join_verified_users"
	"cqrs-travian/engine/processors/merchant_movement"
	"cqrs-travian/engine/processors/multihunter"
	"cqrs-travian/engine/processors/research_completion"
	"cqrs-travian/engine/processors/resource_producer"
	"cqrs-travian/engine/processors/troop_movement"
	"cqrs-travian/engine/processors/troop_training_completion"
	"cqrs-travian/engine/processors/troop_upgrade_completion"
	"cqrs-travian/engine/processors/village_creation"
	"cqrs-travian/engine/processors/village_founding"
	"cqrs-travian/engine/processors/world_progression"
	"cqrs-travian/engine/slices/accounts_by_email"
	"cqrs-travian/engine/slices/accrue_culture_points"
	"cqrs-travian/engine/slices/active_session"
	"cqrs-travian/engine/slices/advance_tick"
	"cqrs-travian/engine/slices/authenticate_user"
	"cqrs-travian/engine/slices/battle_reports"
	"cqrs-travian/engine/slices/buildings_under_construction"
	"cqrs-travian/engine/slices/cancel_building"
	"cqrs-travian/engine/slices/celebrations_in_progress"
	"cqrs-travian/engine/slices/complete_building"
	"cqrs-travian/engine/slices/complete_research"
	"cqrs-travian/engine/slices/complete_troop_training"
	"cqrs-travian/engine/slices/complete_troop_upgrade"
	"cqrs-travian/engine/slices/create_user_account"
	"cqrs-travian/engine/slices/create_village"
	"cqrs-travian/engine/slices/create_world"
	"cqrs-travian/engine/slices/culture_points"
	"cqrs-travian/engine/slices/demolish_building"
	"cqrs-travian/engine/slices/demolitions_in_progress"
	"cqrs-travian/engine/slices/destroy_building"
	"cqrs-travian/engine/slices/found_village"
	"cqrs-travian/engine/slices/hold_celebration"
	"cqrs-travian/engine/slices/join_world"
	"cqrs-travian/engine/slices/merchants_en_route"
	"cqrs-travian/engine/slices/player_villages"
	"cqrs-travian/engine/slices/players_due_culture"
	"cqrs-travian/engine/slices/players_without_village"
	preffered_quadrant "cqrs-travian/engine/slices/preferred_quadrant"
	"cqrs-travian/engine/slices/queue_building"
	"cqrs-travian/engine/slices/queue_troops"
	"cqrs-travian/engine/slices/research_in_progress"
	"cqrs-travian/engine/slices/resource_production"
	"cqrs-travian/engine/slices/running_worlds"
	"cqrs-travian/engine/slices/send_resources"
	"cqrs-travian/engine/slices/send_troops"
	"cqrs-travian/engine/slices/session"
	"cqrs-travian/engine/slices/settlers_en_route"
	"cqrs-travian/engine/slices/spawnable_tiles_collection"
	"cqrs-travian/engine/slices/start_research"
	"cqrs-travian/engine/slices/start_troop_upgrade"
	"cqrs-travian/engine/slices/troop_arrival"
	"cqrs-travian/engine/slices/troop_upgrades_in_progress"
	"cqrs-travian/engine/slices/troops_en_route"
	"cqrs-travian/engine/slices/troops_in_training"
	"cqrs-travian/engine/slices/trusted_login"
	"cqrs-travian/engine/slices/verified_users_to_join"
	"cqrs-travian/engine/slices/verify_user_account"
	"cqrs-travian/engine/slices/village_overview"
	"cqrs-travian/engine/slices/villages_due_production"
	"cqrs-travian/engine/slices/world_listing"
	"cqrs-travian/engine/slices/world_map"
	"cqrs-travian/engine/slices/worlds_without_multihunter"
	"cqrs-travian/screens/build"
	debug_console2 "cqrs-travian/screens/debug_console"
	"cqrs-travian/screens/discord_auth"
	"cqrs-travian/screens/dorf1"
	"cqrs-travian/screens/dorf2"
	"cqrs-travian/screens/guide"
	"cqrs-travian/screens/homepage"
	"cqrs-travian/screens/karte"
	"cqrs-travian/screens/karte_detail"
	"cqrs-travian/screens/login"
	"cqrs-travian/screens/reports"
	"cqrs-travian/screens/signup"
	"cqrs-travian/screens/switch_village"
	"cqrs-travian/screens/tutorial"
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
	cqrs.RegisterQueryHandlerFunc(queryBus, world_map.HandleTileQuery)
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
	cqrs.Register(commandBus, accrue_culture_points.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, hold_celebration.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, hold_celebration.NewCompleteCommandHandler(eventStore))
	cqrs.Register(commandBus, send_resources.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, send_resources.NewDeliverCommandHandler(eventStore))
	cqrs.Register(commandBus, send_resources.NewReturnCommandHandler(eventStore))
	cqrs.Register(commandBus, send_troops.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, send_troops.NewReturnCommandHandler(eventStore))
	cqrs.Register(commandBus, troop_arrival.NewReinforceCommandHandler(eventStore))
	cqrs.Register(commandBus, troop_arrival.NewResolveBattleCommandHandler(eventStore))
	cqrs.Register(commandBus, cancel_building.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, complete_building.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, demolish_building.NewDemolishCommandHandler(eventStore))
	cqrs.Register(commandBus, demolish_building.NewCompleteDemolitionCommandHandler(eventStore))
	cqrs.Register(commandBus, demolish_building.NewCancelDemolitionCommandHandler(eventStore))
	cqrs.Register(commandBus, complete_research.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, complete_troop_training.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, complete_troop_upgrade.NewCommandHandler(eventStore))
	cqrs.Register(commandBus, resource_production.NewCommandHandler(eventStore))
}

// RegisterProjectors runs the projections that keep the read models up to date.
func (s *Setup) RegisterProjectors() {
	s.runProjection(processorDefinition(world_listing.ProjectionName, world_listing.NewProjector(), world_listing.Reset))
	s.runProjection(processorDefinition(spawnable_tiles_collection.ProjectionName, spawnable_tiles_collection.NewProjector(), spawnable_tiles_collection.Reset))
	s.runProjection(processorDefinition(preffered_quadrant.ProjectionName, preffered_quadrant.NewProjector(), preffered_quadrant.Reset))
	//s.runProjection(processorDefinition("authenticate_user_lookup", accounts_by_email.NewLookupProjector()))
	s.runProjection(processorDefinition(active_session.ProjectionName, active_session.NewProjector(), active_session.Reset))
	s.runProjection(processorDefinition(world_map.ProjectionName, world_map.NewProjector(), world_map.Reset))
	s.runProjection(village_overview.NewProjection())
	s.runProjection(player_villages.NewProjection())
	s.runProjection(culture_points.NewProjection())
	s.runProjection(battle_reports.NewProjection())
}

func (s *Setup) RegisterScreens(queryBus *cqrs.QueryBus, commandBus *cqrs.CommandBus, router *mux.Router, auth *mux.Router, serverOpts []kithttp.ServerOption, discordCfg discord_auth.Config) {
	homepage.MakeHttpHandler(router, serverOpts, queryBus)
	guide.MakeHttpHandler(router, serverOpts)
	tutorial.MakeHttpHandler(router, serverOpts)
	signup.MakeHttpHandler(router, serverOpts, commandBus)
	welcome.MakeHttpHandler(router, serverOpts, commandBus)
	login.MakeHttpHandler(router, serverOpts, commandBus)
	discord_auth.MakeHttpHandler(router, discordCfg, queryBus, commandBus)

	dorf1.MakeHttpHandler(auth, serverOpts, queryBus)
	dorf2.MakeHttpHandler(auth, serverOpts, queryBus)
	build.MakeHttpHandler(auth, serverOpts, queryBus, commandBus)
	switch_village.MakeHttpHandler(auth, serverOpts, queryBus, commandBus)
	reports.MakeHttpHandler(auth, serverOpts, queryBus)
	karte_detail.MakeHttpHandler(auth, serverOpts, queryBus)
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
		debug_console2.RegisterCommand(registry, "troop_arrival.ResolveBattleCommand", troop_arrival.NewResolveBattleCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "destroy_building.Command", destroy_building.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "queue_troops.Command", queue_troops.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "start_troop_upgrade.Command", start_troop_upgrade.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "complete_troop_upgrade.Command", complete_troop_upgrade.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "complete_troop_training.Command", complete_troop_training.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "start_research.Command", start_research.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "complete_research.Command", complete_research.NewCommandHandler(eventStore))
		debug_console2.RegisterCommand(registry, "resource_production.Command", resource_production.NewCommandHandler(eventStore))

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
		runAutomation(s, troop_movement.NewAutomation(list, todoList, commandBus))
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
		list := players_due_culture.NewTodoList()
		todoList := s.runProjection(players_due_culture.NewProjection(list))
		runAutomation(s, culture_point_accrual.NewAutomation(list, todoList, commandBus))
	}
	{
		list := villages_due_production.NewTodoList()
		todoList := s.runProjection(villages_due_production.NewProjection(list))
		runAutomation(s, resource_producer.NewAutomation(list, todoList, commandBus))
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
