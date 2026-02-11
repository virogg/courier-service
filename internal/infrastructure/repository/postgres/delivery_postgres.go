package postgres

import (
	"context"
	"errors"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	trmpgx "github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"service-courier/internal/domain/entities"
	domainerr "service-courier/internal/domain/errors"
	infraerr "service-courier/internal/infrastructure/errors"
)

type DeliveryPostgresRepository struct {
	db     *pgxpool.Pool
	getter *trmpgx.CtxGetter
}

func NewDeliveryPostgresRepository(db *pgxpool.Pool, c *trmpgx.CtxGetter) *DeliveryPostgresRepository {
	return &DeliveryPostgresRepository{
		db:     db,
		getter: c,
	}
}

func (r *DeliveryPostgresRepository) Create(ctx context.Context, delivery *entities.Delivery) error {
	queryBuilder := sq.StatementBuilder.PlaceholderFormat(sq.Dollar).
		Insert("delivery").
		Columns("courier_id", "order_id", "assigned_at", "deadline").
		Values(delivery.CourierID, delivery.OrderID, delivery.AssignedAt, delivery.Deadline).
		Suffix("RETURNING id, assigned_at")

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return fmt.Errorf("build insert delivery query: %w", err)
	}

	conn := r.getter.DefaultTrOrDB(ctx, r.db)
	if err := conn.QueryRow(ctx, query, args...).Scan(&delivery.ID, &delivery.AssignedAt); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return domainerr.ErrDeliveryAlreadyExists
		}
		return fmt.Errorf("%w: during `create delivery`: %w", infraerr.ErrDB, err)
	}

	return nil
}

func (r *DeliveryPostgresRepository) GetByOrderID(ctx context.Context, orderID string) (*entities.Delivery, error) {
	queryBuilder := sq.StatementBuilder.PlaceholderFormat(sq.Dollar).
		Select("id", "courier_id", "order_id", "assigned_at", "deadline").
		From("delivery").
		Where(sq.Eq{"order_id": orderID})

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("build get delivery query: %w", err)
	}

	var delivery entities.Delivery
	conn := r.getter.DefaultTrOrDB(ctx, r.db)
	err = conn.QueryRow(ctx, query, args...).Scan(
		&delivery.ID,
		&delivery.CourierID,
		&delivery.OrderID,
		&delivery.AssignedAt,
		&delivery.Deadline,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainerr.ErrDeliveryNotFound
		}
		return nil, fmt.Errorf("%w: during `get delivery by order id`: %w", infraerr.ErrDB, err)
	}

	return &delivery, nil
}

func (r *DeliveryPostgresRepository) DeleteByOrderID(ctx context.Context, orderID string) error {
	queryBuilder := sq.StatementBuilder.PlaceholderFormat(sq.Dollar).
		Delete("delivery").
		Where(sq.Eq{"order_id": orderID})

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return fmt.Errorf("build delete delivery query: %w", err)
	}

	conn := r.getter.DefaultTrOrDB(ctx, r.db)
	result, err := conn.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%w: during `delete delivery`: %w", infraerr.ErrDB, err)
	}

	if result.RowsAffected() == 0 {
		return domainerr.ErrDeliveryNotFound
	}

	return nil
}
