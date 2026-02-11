package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"service-courier/internal/application/order_worker"
	"service-courier/pkg/config"
	"service-courier/pkg/logger"
)

func main() {
	_ = godotenv.Load()

	cfg := config.MustLoad()
	log := logger.Must(cfg.LogLevel)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	worker := order_worker.Must(ctx, cfg, log)
	defer worker.Close()

	log.Info("Starting Kafka worker for order events")

	worker.MustRun(ctx)

	log.Info("Kafka worker stopped successfully")
}
