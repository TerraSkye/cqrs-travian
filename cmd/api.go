package cmd

import (
	"context"
	"cqrs-travian/engine"
	"cqrs-travian/engine/slices/create_user_account"
	"cqrs-travian/engine/slices/create_world"
	xerr "cqrs-travian/errors"
	lhttp "cqrs-travian/http"
	"cqrs-travian/infra"
	"cqrs-travian/screens/discord_auth"
	"errors"
	"fmt"
	"math/rand/v2"
	"mime"
	"net/http"
	"os"
	"time"

	"github.com/cenkalti/backoff/v4"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	cqrs "github.com/terraskye/eventsourcing"
	"github.com/terraskye/eventsourcing/memory"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

type Service interface {
	Run(cmd *cobra.Command, args []string)
}

type apiService struct {
	logger *logrus.Entry
}

func NewApiService(log *logrus.Entry) Service {
	return apiService{
		logger: log,
	}
}

func (s apiService) Run(cmd *cobra.Command, args []string) {
	s.logger.Info("service started")
	defer func() {
		s.logger.Info("service stopped")
	}()

	var commandBus = cqrs.NewCommandBus(100, 10)

	commandBus.Use(func(next cqrs.CommandHandler[cqrs.Command]) cqrs.CommandHandler[cqrs.Command] {

		return func(ctx context.Context, command cqrs.Command) (cqrs.AppendResult, error) {
			s.logger.WithFields(logrus.Fields{"command": fmt.Sprintf("%T", command)}).Info("handling command")
			return next(ctx, command)
		}
	})
	defer commandBus.Stop()

	eventStore := memory.NewEventStore()
	defer eventStore.Close()

	projectionStore := memory.NewProjectionStore()
	infra.SetProjectionStore(projectionStore)

	// One process, so leases and pauses stay in memory.
	automationStore := memory.NewAutomationStore()

	var queryBus = cqrs.NewQueryBus()

	queryBus.Use(
		func(next cqrs.QueryGateway[cqrs.Query, any]) cqrs.QueryGateway[cqrs.Query, any] {
			return func(ctx context.Context, qry cqrs.Query) (any, error) {

				return backoff.RetryWithData(func() (any, error) {
					result, err := next(ctx, qry)

					if errors.Is(err, xerr.ErrNotCaughtUp) {
						return result, err
					}

					return result, backoff.Permanent(err)

				}, backoff.NewConstantBackOff(time.Millisecond*10))
			}
		},
	)
	var router = mux.NewRouter()

	worldRouter := router.PathPrefix("/{worldId:[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}}").Subrouter()
	worldRouter.Use(
		infra.Session,
	)

	setup := engine.NewSetup(eventStore, projectionStore, automationStore)
	commandBus.Use(setup.NudgeAfterCommands())
	{
		discordCfg := discord_auth.Config{
			ClientID:     os.Getenv("DISCORD_CLIENT_ID"),
			ClientSecret: os.Getenv("DISCORD_SECRET_ID"),
			RedirectURI:  "http://localhost:9090/auth/discord/callback",
		}

		setup.RegisterCommandHandlers(commandBus, eventStore)
		setup.RegisterProjectors()
		setup.RegisterQueryHandlers(queryBus)
		setup.RegisterScreens(queryBus, commandBus, router, worldRouter, nil, discordCfg)
		setup.RegisterAutomations(queryBus, commandBus)
		setup.RegisterDebug(queryBus, router, nil)
	}

	if err := queryBus.Validate(); err != nil {
		s.logger.Fatal(err)
	}

	go func() {
		if err := setup.Run(cmd.Context()); err != nil {
			s.logger.WithError(err).Error("background processes stopped")
		}
	}()

	worldId := uuid.MustParse("149abb04-681d-4587-832a-64992d6d8bf3")
	res, err := commandBus.Dispatch(cmd.Context(), create_world.Command{
		WorldID:         worldId,
		Name:            "S1",
		Seed:            rand.Int64(),
		TicksPerMinute:  60,
		SpeedMultiplier: 500,
		MapSize:         14,
	})

	if err != nil {
		fmt.Println(res, err.Error())
	}

	time.Sleep(time.Second)
	res, err = commandBus.Dispatch(cmd.Context(), create_user_account.Command{
		WorldID:    worldId,
		Username:   "test",
		Email:      "test@example.com",
		Password:   "123456",
		Tribe:      "teutons",
		Quadrant:   "nw",
		AutoVerify: true,
	})

	if err != nil {
		fmt.Println(res, err.Error())
	}

	res, err = commandBus.Dispatch(cmd.Context(), create_user_account.Command{
		WorldID:    worldId,
		Username:   "test2",
		Email:      "tes2t@example.com",
		Password:   "123456",
		Tribe:      "teutons",
		Quadrant:   "nw",
		AutoVerify: true,
	})

	if err != nil {
		fmt.Println(res, err.Error())
	}

	router.Use(
		func(next http.Handler) http.Handler {
			spanNameFormatter := otelhttp.WithSpanNameFormatter(func(operation string, r *http.Request) string {
				route := mux.CurrentRoute(r)
				path, _ := route.GetPathTemplate()
				return r.Method + " " + path
			})

			return otelhttp.NewHandler(next, "http.server", spanNameFormatter)
		},
	)

	handler := router

	mx := http.NewServeMux()
	mx.Handle("/", handler)
	mime.AddExtensionType(".css", "text/css; charset=utf-8")
	mime.AddExtensionType(".js", "application/javascript; charset=utf-8")

	//assets with ETAG headers
	fs := http.FileServer(http.Dir("/home/afosto/go/src/github.com/terraskye/cqrs-travian/assets"))
	http.Handle("/assets/", lhttp.Etag(http.StripPrefix("/assets/", fs)))

	http.Handle("/", mx)

	errs := make(chan error, 2)

	go func() {
		httpAddr := ":9090"
		fmt.Println("serving on 0.0.0.0:9090")
		errs <- http.ListenAndServe(httpAddr, nil)
	}()

	<-cmd.Context().Done()

}
