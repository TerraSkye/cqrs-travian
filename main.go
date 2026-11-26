package main

//go:generate go tool templ generate

import (
	"context"
	"cqrs-travian/cmd"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var RootCmd = &cobra.Command{
	Use:   "app",
	Short: "A brief description of your application",
	Long: `A longer description that spans multiple lines and likely contains
			examples and usage of using your application. For example:
			Cobra is a CLI library for Go that empowers applications.
			This application is a tool to generate the needed files
			to quickly create a Cobra application.`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	//	Run: func(cmd *cobra.Command, args []string) { },
}

func init() {
	if err := godotenv.Load(); err != nil {
		slog.Warn("Did not load .env file", "build", BuildNumber)
	}
}

func main() {
	RootCmd.AddCommand(
		&cobra.Command{
			Use:   "serve",
			Short: "starts a server",
			Long:  `starts a configured server`,
			Run:   cmd.NewApiService(logrus.WithField("service", "api").WithField("build", BuildNumber)).Run,
		},
	)

	shutdown, err := setupOTelSDK(context.Background())
	if err != nil {
		slog.Error(err.Error())
	}

	if err := RootCmd.Execute(); err != nil {
		shutdown(context.Background())
		slog.Error(err.Error())
		os.Exit(1)
	}
}
