package cancelled

import (
	"context"

	"service-courier/internal/domain/entities"
	"service-courier/internal/services/dto"
	"service-courier/pkg/logger"
)

type Usecase struct {
	deliveryUnassigner deliveryUnassigner
	log                logger.Logger
}

func New(deliveryUnassigner deliveryUnassigner, log logger.Logger) *Usecase {
	return &Usecase{
		deliveryUnassigner: deliveryUnassigner,
		log:                log,
	}
}

func (uc *Usecase) Process(ctx context.Context, order entities.Order) error {
	uc.log.Info("Handling order cancelled event", logger.NewField("order_id", order.OrderID))

	delivery, err := uc.deliveryUnassigner.UnassignCourier(ctx, dto.UnassignDeliveryInput{
		OrderID: order.OrderID,
	})
	if err != nil {
		uc.log.Error("Failed to unassign courier for cancelled order",
			logger.NewField("order_id", order.OrderID),
			logger.NewField("error", err),
		)
		return err
	}

	uc.log.Info("Courier unassigned successfully",
		logger.NewField("order_id", order.OrderID),
		logger.NewField("courier_id", delivery.CourierID),
	)

	return nil

}
