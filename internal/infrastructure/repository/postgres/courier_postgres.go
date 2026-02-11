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
	vo "service-courier/internal/domain/valueobjects"
	infraerr "service-courier/internal/infrastructure/errors"
)

type CourierPostgresRepository struct {
	db     *pgxpool.Pool
	getter *trmpgx.CtxGetter
}

func NewCourierPostgresRepository(db *pgxpool.Pool, c *trmpgx.CtxGetter) *CourierPostgresRepository {
	return &CourierPostgresRepository{
		db:     db,
		getter: c,
	}
}

func (r *CourierPostgresRepository) Create(ctx context.Context, courier *entities.Courier) error {
	queryBuilder := sq.StatementBuilder.PlaceholderFormat(sq.Dollar).
		Insert("couriers").
		Columns("name", "phone", "status", "created_at", "updated_at", "transport_type", "assignments_count").
		Values(courier.Name, courier.Phone, courier.Status.String(), sq.Expr("now()"), sq.Expr("now()"), courier.TransportType, 0).
		Suffix("RETURNING id, created_at, updated_at")

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return fmt.Errorf("build insert couriers query: %w", err)
	}

	conn := r.getter.DefaultTrOrDB(ctx, r.db)
	if err := conn.QueryRow(ctx, query, args...).Scan(&courier.ID, &courier.CreatedAt, &courier.UpdatedAt); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return domainerr.ErrCourierAlreadyExists
		}
		return fmt.Errorf("%w: during `create courier`: %w", infraerr.ErrDB, err)
	}

	return nil
}

func (r *CourierPostgresRepository) GetByID(ctx context.Context, id int64) (*entities.Courier, error) {
	queryBuilder := sq.StatementBuilder.PlaceholderFormat(sq.Dollar).
		Select("id", "name", "phone", "status", "created_at", "updated_at", "transport_type", "assignments_count").
		From("couriers").
		Where(sq.Eq{"id": id})

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("build get courier query: %w", err)
	}

	var courier entities.Courier
	var status string

	conn := r.getter.DefaultTrOrDB(ctx, r.db)
	err = conn.QueryRow(ctx, query, args...).Scan(
		&courier.ID,
		&courier.Name,
		&courier.Phone,
		&status,
		&courier.CreatedAt,
		&courier.UpdatedAt,
		&courier.TransportType,
		&courier.AssignmentsCount,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainerr.ErrCourierNotFound
		}
		return nil, fmt.Errorf("%w: during `get courier by id`: %w", infraerr.ErrDB, err)
	}

	courier.Status = vo.CourierStatus(status)
	return &courier, nil
}

func (r *CourierPostgresRepository) GetAll(ctx context.Context) ([]*entities.Courier, error) {
	queryBuilder := sq.StatementBuilder.PlaceholderFormat(sq.Dollar).
		Select("id", "name", "phone", "status", "created_at", "updated_at", "transport_type", "assignments_count").
		From("couriers").
		OrderBy("id")

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("build get all couriers query: %w", err)
	}

	conn := r.getter.DefaultTrOrDB(ctx, r.db)
	rows, err := conn.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: during `get all couriers`: %w", infraerr.ErrDB, err)
	}
	defer rows.Close()

	var couriers []*entities.Courier
	for rows.Next() {
		var courier entities.Courier
		var status string
		if err := rows.Scan(
			&courier.ID,
			&courier.Name,
			&courier.Phone,
			&status,
			&courier.CreatedAt,
			&courier.UpdatedAt,
			&courier.TransportType,
			&courier.AssignmentsCount,
		); err != nil {
			return nil, fmt.Errorf("%w: during `scan courier`: %w", infraerr.ErrDB, err)
		}
		courier.Status = vo.CourierStatus(status)
		couriers = append(couriers, &courier)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: during `get all couriers`: %w", infraerr.ErrDB, err)
	}

	return couriers, nil
}

func (r *CourierPostgresRepository) Update(ctx context.Context, courier *entities.Courier) error {
	queryBuilder := sq.StatementBuilder.PlaceholderFormat(sq.Dollar).
		Update("couriers").
		Set("name", courier.Name).
		Set("phone", courier.Phone).
		Set("status", courier.Status).
		Set("updated_at", sq.Expr("now()")).
		Set("transport_type", courier.TransportType).
		Where(sq.Eq{"id": courier.ID}).
		Suffix("RETURNING updated_at")

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return fmt.Errorf("build update courier query: %w", err)
	}

	conn := r.getter.DefaultTrOrDB(ctx, r.db)
	err = conn.QueryRow(ctx, query, args...).Scan(&courier.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return infraerr.ErrNotFound
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return domainerr.ErrCourierAlreadyExists
		}

		return fmt.Errorf("%w: during `update courier`: %w", infraerr.ErrDB, err)
	}

	return nil
}

func (r *CourierPostgresRepository) Delete(ctx context.Context, id int64) error {
	queryBuilder := sq.StatementBuilder.PlaceholderFormat(sq.Dollar).
		Delete("couriers").
		Where(sq.Eq{"id": id})

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return fmt.Errorf("build delete courier query: %w", err)
	}

	conn := r.getter.DefaultTrOrDB(ctx, r.db)
	result, err := conn.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%w: during `delete courier`: %w", infraerr.ErrDB, err)
	}

	if result.RowsAffected() == 0 {
		return domainerr.ErrCourierNotFound
	}

	return nil
}

func (r *CourierPostgresRepository) FindAvailableCourier(ctx context.Context) (*entities.Courier, error) {
	queryBuilder := sq.StatementBuilder.PlaceholderFormat(sq.Dollar).
		Select("id", "name", "phone", "status", "transport_type", "created_at", "updated_at", "assignments_count").
		From("couriers").
		Where(sq.Eq{"status": vo.CourierStatusAvailable.String()}).
		OrderBy("assignments_count ASC", "id ASC").
		Limit(1)

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("build find available courier query: %w", err)
	}

	var courier entities.Courier
	var status string
	var transportType string

	conn := r.getter.DefaultTrOrDB(ctx, r.db)
	err = conn.QueryRow(ctx, query, args...).Scan(
		&courier.ID,
		&courier.Name,
		&courier.Phone,
		&status,
		&transportType,
		&courier.CreatedAt,
		&courier.UpdatedAt,
		&courier.AssignmentsCount,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainerr.ErrNoAvailableCouriers
		}
		return nil, fmt.Errorf("%w: during `find available courier`: %w", infraerr.ErrDB, err)
	}

	courier.Status = vo.CourierStatus(status)
	courier.TransportType = vo.TransportType(transportType)
	return &courier, nil
}

func (r *CourierPostgresRepository) UpdateStatus(ctx context.Context, courierID int64, status vo.CourierStatus) error {
	queryBuilder := sq.StatementBuilder.PlaceholderFormat(sq.Dollar).
		Update("couriers").
		Set("status", status.String()).
		Set("updated_at", sq.Expr("now()")).
		Where(sq.Eq{"id": courierID})

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return fmt.Errorf("build update courier status query: %w", err)
	}

	conn := r.getter.DefaultTrOrDB(ctx, r.db)
	result, err := conn.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%w: during `update courier status`: %w", infraerr.ErrDB, err)
	}

	if result.RowsAffected() == 0 {
		return domainerr.ErrCourierNotFound
	}

	return nil
}

func (r *CourierPostgresRepository) IncrementAssignmentsCount(ctx context.Context, courierID int64) error {
	queryBuilder := sq.StatementBuilder.PlaceholderFormat(sq.Dollar).
		Update("couriers").
		Set("assignments_count", sq.Expr("assignments_count + 1")).
		Set("updated_at", sq.Expr("now()")).
		Where(sq.Eq{"id": courierID})

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return fmt.Errorf("build increment assignments count query: %w", err)
	}

	conn := r.getter.DefaultTrOrDB(ctx, r.db)
	result, err := conn.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%w: during `increment assignments count`: %w", infraerr.ErrDB, err)
	}

	if result.RowsAffected() == 0 {
		return domainerr.ErrCourierNotFound
	}

	return nil
}

func (r *CourierPostgresRepository) ReleaseOverdueCouriers(ctx context.Context) (int64, error) {
	queryBuilder := sq.StatementBuilder.PlaceholderFormat(sq.Dollar).
		Update("couriers").
		Set("status", vo.CourierStatusAvailable.String()).
		Set("updated_at", sq.Expr("now()")).
		Where(`
			id IN (
				SELECT DISTINCT d.courier_id
				FROM delivery d
				WHERE d.deadline < now()
			)
		`).
		Where(sq.Eq{"status": vo.CourierStatusBusy.String()}).
		PlaceholderFormat(sq.Dollar)

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return 0, fmt.Errorf("build release overdue couriers query: %w", err)
	}

	conn := r.getter.DefaultTrOrDB(ctx, r.db)
	result, err := conn.Exec(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("%w: during `release overdue couriers`: %w", infraerr.ErrDB, err)
	}

	return result.RowsAffected(), nil
}
