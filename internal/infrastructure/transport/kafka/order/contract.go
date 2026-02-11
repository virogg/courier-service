package order

import (
	"context"

	"service-courier/internal/domain/entities"
)

type usecase interface {
	Process(ctx context.Context, event entities.Order) error
}
