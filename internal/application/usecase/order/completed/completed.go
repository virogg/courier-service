package completed

import (
	"context"

	"service-courier/internal/domain/entities"
	"service-courier/pkg/logger"
)

type Usecase struct {
	deliveryCompleter deliveryCompleter
	log               logger.Logger
}

func New(deliveryCompleter deliveryCompleter, log logger.Logger) *Usecase {
	return &Usecase{
		deliveryCompleter: deliveryCompleter,
		log:               log,
	}
}

func (uc *Usecase) Process(ctx context.Context, order entities.Order) error {
	uc.log.Info("Handling order completed order", logger.NewField("order_id", order.OrderID))

	delivery, err := uc.deliveryCompleter.CompleteCourier(ctx, order.OrderID)
	if err != nil {
		uc.log.Error("Failed to complete delivery",
			logger.NewField("order_id", order.OrderID),
			logger.NewField("error", err),
		)
		return err
	}

	uc.log.Info("Courier released successfully (delivery record kept)",
		logger.NewField("order_id", order.OrderID),
		logger.NewField("courier_id", delivery.CourierID),
	)

	return nil
}
