package main

import (
	"context"
	"os"
	"os/signal"
	"runtime/debug"
	"strconv"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/spf13/pflag"

	"service-courier/internal/application"
	"service-courier/pkg/config"
	"service-courier/pkg/logger"
)

func main() {
	cfg := mustParseFlags()
	log := logger.Must(cfg.LogLevel)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	app := application.Must(ctx, cfg, log)
	defer app.Close()

	log.Info("Starting courier service")

	defer func() {
		if r := recover(); r != nil {
			log.Error("panic", logger.NewField("recover", r), logger.NewField("stack", string(debug.Stack())))
			os.Exit(1)
		}
	}()

	app.MustRun(ctx)

	log.Info("Courier service stopped successfully")
}

func mustParseFlags() *config.Config {
	_ = godotenv.Load()

	portFlag := pflag.String("port", "", "Server port")
	dbHostFlag := pflag.String("db-host", "", "Database host")
	dbPortFlag := pflag.String("db-port", "", "Database port")
	dbNameFlag := pflag.String("db-name", "", "Database name")
	dbUserFlag := pflag.String("db-user", "", "Database user")
	dbPasswordFlag := pflag.String("db-password", "", "Database password")
	logLevelFlag := pflag.String("log-level", "", "Log level (dev, prod, local)")
	courierReleaseIntervalFlag := pflag.Int("courier-release-interval", 0, "Courier release check interval in seconds")

	pflag.Parse()

	if *portFlag != "" {
		_ = os.Setenv("PORT", *portFlag)
	}
	if *dbHostFlag != "" {
		_ = os.Setenv("POSTGRES_HOST", *dbHostFlag)
	}
	if *dbPortFlag != "" {
		_ = os.Setenv("POSTGRES_PORT", *dbPortFlag)
	}
	if *dbNameFlag != "" {
		_ = os.Setenv("POSTGRES_DB", *dbNameFlag)
	}
	if *dbUserFlag != "" {
		_ = os.Setenv("POSTGRES_USER", *dbUserFlag)
	}
	if *dbPasswordFlag != "" {
		_ = os.Setenv("POSTGRES_PASSWORD", *dbPasswordFlag)
	}
	if *logLevelFlag != "" {
		_ = os.Setenv("LOG_LEVEL", *logLevelFlag)
	}
	if *courierReleaseIntervalFlag > 0 {
		_ = os.Setenv("COURIER_RELEASE_CHECK_INTERVAL_SEC", strconv.Itoa(*courierReleaseIntervalFlag))
	}

	cfg := config.MustLoad()
	return cfg
}
