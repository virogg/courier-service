package application

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"

	trmpgx "github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"
	"github.com/avito-tech/go-transaction-manager/trm/v2/manager"
	"github.com/jackc/pgx/v5/pgxpool"

	"service-courier/internal/domain/factory"
	// "service-courier/internal/infrastructure/gateway/orders"
	pgrepo "service-courier/internal/infrastructure/repository/postgres"
	"service-courier/internal/infrastructure/transport/http"
	"service-courier/internal/services/background"
	"service-courier/internal/services/courier"
	"service-courier/internal/services/delivery"
	"service-courier/pkg/clock"
	"service-courier/pkg/config"
	"service-courier/pkg/logger"
	"service-courier/pkg/postgres"
)

type App struct {
	server               *http.Server
	pprofServer          *http.PProfServer
	pool                 *pgxpool.Pool
	log                  logger.Logger
	courierReleaseWorker *background.CourierReleaseWorker
	// orderWorker          *background_service.OrderWorker
	// orderGateway *orders.Gateway
}

func New(ctx context.Context, cfg *config.Config, log logger.Logger) (*App, error) {
	pool, err := postgres.NewPool(ctx, cfg.DB.GetDSN(), log)
	if err != nil {
		log.Error("Failed to connect to database", logger.NewField("error", err))
		return nil, err
	}

	c := trmpgx.DefaultCtxGetter
	trManager := manager.Must(trmpgx.NewDefaultFactory(pool))

	courierRepo := pgrepo.NewCourierPostgresRepository(pool, c)
	deliveryRepo := pgrepo.NewDeliveryPostgresRepository(pool, c)

	clk := clock.NewReal()
	courierService := courier.NewCourierService(courierRepo, clk)

	timeFactory := factory.NewDeliveryTimeFactory()
	deliveryService := delivery.NewDeliveryService(trManager, courierRepo, deliveryRepo, timeFactory, clk)

	router := http.NewRouter(log, courierService, deliveryService, cfg.RateLimit)
	server := http.NewServer(log, cfg.ServerPort, router)

	var pprofServer *http.PProfServer
	if cfg.PProfEnabled {
		pprofServer = http.NewPProfServer(log, cfg.PProfPort)
	}

	courierReleaseWorker := background.NewCourierReleaseWorker(log, courierRepo, cfg.CourierReleaseCheckInterval)

	// orderGW, err := orders.NewGateway(cfg.OrderServiceGRPCAddress)
	// if err != nil {
	//	 log.Error("Failed to connect to gRPC server", logger.NewField("error", err))
	//	 return nil, err
	// }
	// orderWorker := background_service.NewOrderWorker(log, orderGW, deliveryService, clk)

	return &App{
		server:               server,
		pprofServer:          pprofServer,
		pool:                 pool,
		log:                  log,
		courierReleaseWorker: courierReleaseWorker,
		// orderWorker:          orderWorker,
		// orderGateway: orderGW,
	}, nil
}

func Must(ctx context.Context, cfg *config.Config, log logger.Logger) *App {
	app, err := New(ctx, cfg, log)
	if err != nil {
		panic(err)
	}
	return app
}

func (a *App) Run(ctx context.Context) error {
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	var wg sync.WaitGroup

	wg.Go(func() {
		a.courierReleaseWorker.Start(ctx)
	})
	// wg.Go(func() {
	//  	a.orderWorker.Start(ctx)
	// })

	if a.pprofServer != nil {
		wg.Go(func() {
			if err := a.pprofServer.Start(ctx); err != nil {
				a.log.Error("PProf server error", logger.NewField("error", err))
			}
		})
	}

	err := a.server.Start(ctx)
	if err != nil {
		a.log.Error("Server error", logger.NewField("error", err))
		cancel()
	}

	a.log.Info("Shutting down application")

	wg.Wait()
	a.log.Info("All background workers stopped")
	return nil
}

func (a *App) MustRun(ctx context.Context) {
	if err := a.Run(ctx); err != nil {
		a.log.Error("failed to run application", logger.NewField("error", err))
		panic(err)
	}
}

func (a *App) Close() {
	a.log.Info("Closing gRPC connection to order service")
	// if a.orderGateway != nil {
	//	 if err := a.orderGateway.Close(); err != nil {
	//		 a.log.Error("Failed to close order service gateway", logger.NewField("error", err))
	//	 }
	// }

	a.log.Info("Closing database connection pool")
	a.pool.Close()
}
