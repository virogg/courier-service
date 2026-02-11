package background

import (
	"context"
	"time"

	"service-courier/pkg/logger"
)

type CourierReleaseWorker struct {
	courierRepo courierReleaser
	interval    time.Duration
	log         logger.Logger
}

func NewCourierReleaseWorker(log logger.Logger, courierRepo courierReleaser, interval time.Duration) *CourierReleaseWorker {
	return &CourierReleaseWorker{
		courierRepo: courierRepo,
		interval:    interval,
		log:         log,
	}
}

func (w *CourierReleaseWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	w.log.Info("Courier release worker started", logger.NewField("interval", w.interval))

	for {
		select {
		case <-ctx.Done():
			w.log.Info("Courier release worker stopped")
			return
		case <-ticker.C:
			if err := w.releaseOverdueCouriers(ctx); err != nil {
				w.log.Error("Error releasing overdue couriers", logger.NewField("error", err))
			}
		}
	}
}

func (w *CourierReleaseWorker) releaseOverdueCouriers(ctx context.Context) error {
	released, err := w.courierRepo.ReleaseOverdueCouriers(ctx)
	if err != nil {
		return err
	}

	if released > 0 {
		w.log.Info("Released overdue couriers", logger.NewField("released", released))
	}

	return nil
}
