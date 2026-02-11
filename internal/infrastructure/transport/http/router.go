package http

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"service-courier/internal/infrastructure/transport/http/handlers"
	courierhandlers "service-courier/internal/infrastructure/transport/http/handlers/courier"
	deliveryhandlers "service-courier/internal/infrastructure/transport/http/handlers/delivery"
	"service-courier/internal/infrastructure/transport/http/middlewares"
	"service-courier/internal/services/courier"
	"service-courier/internal/services/delivery"
	"service-courier/pkg/config"
	"service-courier/pkg/logger"
	"service-courier/pkg/ratelimiter"
)

func NewRouter(log logger.Logger,
	courierService *courier.CourierService,
	deliveryService *delivery.DeliveryService,
	rateLimitCfg config.RateLimitConfig) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.Recoverer)
	r.Use(middlewares.Logger(log))
	r.Use(middlewares.Metrics)
	r.Use(middlewares.IPRateLimiter(
		ratelimiter.NewIPLimiter(rateLimitCfg.Rate, rateLimitCfg.BucketSize, rateLimitCfg.CleanupAge),
		log,
	))

	r.Get("/ping", handlers.HandlePing)
	r.Head("/healthcheck", handlers.HandleHealthcheck)
	r.Handle("/metrics", promhttp.Handler())

	if courierService != nil {
		courierHandler := courierhandlers.NewCourierHandler(courierService)
		r.Get("/courier/{id}", courierHandler.GetCourier)
		r.Get("/couriers", courierHandler.GetAllCouriers)
		r.Post("/courier", courierHandler.CreateCourier)
		r.Put("/courier", courierHandler.UpdateCourier)
	}

	if deliveryService != nil {
		deliveryHandler := deliveryhandlers.NewDeliveryHandler(deliveryService)
		r.Post("/delivery/assign", deliveryHandler.AssignCourier)
		r.Post("/delivery/unassign", deliveryHandler.UnassignCourier)
	}

	return r
}
