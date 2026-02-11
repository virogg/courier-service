package created

import (
	"context"

	"service-courier/internal/domain/entities"
	"service-courier/internal/services/dto"
	"service-courier/pkg/logger"
)

type Usecase struct {
	deliveryAssigner deliveryAssigner
	log              logger.Logger
}

func New(deliveryAssigner deliveryAssigner, log logger.Logger) *Usecase {
	return &Usecase{
		deliveryAssigner: deliveryAssigner,
		log:              log,
	}
}

func (uc *Usecase) Process(ctx context.Context, order entities.Order) error {
	uc.log.Info("Handling order created order",
		logger.NewField("order_id", order.OrderID),
	)

	courier, delivery, err := uc.deliveryAssigner.AssignCourier(ctx, dto.AssignDeliveryInput{
		OrderID: order.OrderID,
	})
	if err != nil {
		uc.log.Error("Failed to assign courier for created order",
			logger.NewField("order_id", order.OrderID),
			logger.NewField("error", err),
		)
		return err
	}

	uc.log.Info("Courier assigned successfully",
		logger.NewField("order_id", order.OrderID),
		logger.NewField("courier_id", courier.ID),
		logger.NewField("deadline", delivery.Deadline),
	)

	return nil
}
