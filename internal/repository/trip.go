package repository

import (
	"context"
	"errors"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	tripDomain "github.com/cench-dev/avito-labs/internal/domain/trip"
	"github.com/cench-dev/avito-labs/internal/model"
	"github.com/cench-dev/avito-labs/internal/txmanager"
)

type TripRepository struct {
	pool         *pgxpool.Pool
	queryTimeout time.Duration
}

func NewTripRepository(pool *pgxpool.Pool, queryTimeout time.Duration) *TripRepository {
	return &TripRepository{
		pool:         pool,
		queryTimeout: queryTimeout,
	}
}

func (r *TripRepository) CreateTrip(ctx context.Context, params model.Trip) error {
	ctx, cancel := context.WithTimeout(ctx, r.queryTimeout)
	defer cancel()
	builder := squirrel.Insert("trips")
	builder = builder.Columns(
		"id",
		"user_id",
		"driver_id",
		"start_latitude",
		"start_longitude",
		"end_latitude",
		"end_longitude",
		"price",
		"status",
		"started_at",
	)
	idParsed, err := uuid.Parse(params.ID)
	if err != nil {
		return err
	}

	userIDParsed, err := uuid.Parse(params.UserID)
	if err != nil {
		return err
	}

	driverIDParsed, err := uuid.Parse(params.DriverID)
	if err != nil {
		return err
	}

	id := pgtype.UUID{Bytes: idParsed, Valid: true}
	userID := pgtype.UUID{Bytes: userIDParsed, Valid: true}
	driverID := pgtype.UUID{Bytes: driverIDParsed, Valid: true}
	builder = builder.Values(
		id,
		userID,
		driverID,
		params.StartLatitude,
		params.StartLongitude,
		params.EndLatitude,
		params.EndLongitude,
		params.Price,
		params.Status,
		params.StartedAt,
	)
	builder = builder.PlaceholderFormat(squirrel.Dollar)
	query, args, err := builder.ToSql()
	if err != nil {
		return err
	}

	executor := txmanager.ExecutorFromContext(ctx, r.pool)
	_, err = executor.Exec(ctx, query, args...)
	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) &&
		pgErr.Code == "23505" &&
		pgErr.ConstraintName == "trips_limitation_for_driver_idx" {
		return tripDomain.ErrDriverBusy
	}

	return err
}

func (r *TripRepository) GetTrip(ctx context.Context, id string) (model.Trip, error) {
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return model.Trip{}, err
	}
	dbID := pgtype.UUID{Bytes: parsedID, Valid: true}
	ctx, cancel := context.WithTimeout(ctx, r.queryTimeout)
	defer cancel()
	builder := squirrel.Select(
		"id",
		"user_id",
		"driver_id",
		"start_latitude",
		"start_longitude",
		"end_latitude",
		"end_longitude",
		"price",
		"status",
		"started_at",
		"finished_at",
	).From("trips")

	builder = builder.Where(squirrel.Eq{"id": dbID})
	builder = builder.PlaceholderFormat(squirrel.Dollar)
	query, args, err := builder.ToSql()
	if err != nil {
		return model.Trip{}, err
	}

	executor := txmanager.ExecutorFromContext(ctx, r.pool)
	row := executor.QueryRow(ctx, query, args...)

	var (
		tripID         pgtype.UUID
		userID         pgtype.UUID
		driverID       pgtype.UUID
		startLatitude  float64
		startLongitude float64
		endLatitude    float64
		endLongitude   float64
		price          int64
		status         string
		startedAt      time.Time
		finishedAt     *time.Time
	)

	err = row.Scan(
		&tripID,
		&userID,
		&driverID,
		&startLatitude,
		&startLongitude,
		&endLatitude,
		&endLongitude,
		&price,
		&status,
		&startedAt,
		&finishedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Trip{}, tripDomain.ErrNotFound
		}
		return model.Trip{}, err
	}

	return model.Trip{
		ID:             tripID.String(),
		UserID:         userID.String(),
		DriverID:       driverID.String(),
		StartLatitude:  startLatitude,
		StartLongitude: startLongitude,
		EndLatitude:    endLatitude,
		EndLongitude:   endLongitude,
		Price:          price,
		Status:         status,
		StartedAt:      startedAt,
		FinishedAt:     finishedAt,
	}, nil
}

func (r *TripRepository) FinishTrip(ctx context.Context, id string, finishedAt time.Time) error {
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return err
	}
	dbID := pgtype.UUID{Bytes: parsedID, Valid: true}
	ctx, cancel := context.WithTimeout(ctx, r.queryTimeout)
	defer cancel()
	builder := squirrel.Update("trips")
	builder = builder.Set("status", string(tripDomain.StatusCompleted))
	builder = builder.Set("finished_at", finishedAt)
	builder = builder.Where(squirrel.Eq{
		"id":     dbID,
		"status": string(tripDomain.StatusActive),
	})
	builder = builder.PlaceholderFormat(squirrel.Dollar)
	query, args, err := builder.ToSql()
	if err != nil {
		return err
	}

	executor := txmanager.ExecutorFromContext(ctx, r.pool)
	result, err := executor.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	rowsAffected := result.RowsAffected()

	if rowsAffected == 0 {
		var status string

		err := executor.QueryRow(
			ctx,
			"SELECT status FROM trips WHERE id = $1",
			dbID,
		).Scan(&status)

		if errors.Is(err, pgx.ErrNoRows) {
			return tripDomain.ErrNotFound
		}

		if err != nil {
			return err
		}

		if status == string(tripDomain.StatusCompleted) {
			return tripDomain.ErrAlreadyCompleted
		}

		return tripDomain.ErrNotFound
	}

	return nil
}

func (r *TripRepository) CreateTripStatusHistory(ctx context.Context, params model.TripStatusHistory) error {
	parsedID, err := uuid.Parse(params.TripID)
	if err != nil {
		return err
	}

	tripID := pgtype.UUID{Bytes: parsedID, Valid: true}
	ctx, cancel := context.WithTimeout(ctx, r.queryTimeout)
	defer cancel()
	builder := squirrel.Insert("trip_status_history")
	builder = builder.Columns(
		"trip_id",
		"from_status",
		"to_status",
		"reason",
	)
	builder = builder.Values(
		tripID,
		params.FromStatus,
		params.ToStatus,
		params.Reason,
	)
	builder = builder.PlaceholderFormat(squirrel.Dollar)

	query, args, err := builder.ToSql()
	if err != nil {
		return err
	}

	executor := txmanager.ExecutorFromContext(ctx, r.pool)
	_, err = executor.Exec(ctx, query, args...)
	return err
}

func (r *TripRepository) LockActiveTrip(ctx context.Context, id string) error {
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return err
	}

	dbID := pgtype.UUID{Bytes: parsedID, Valid: true}

	ctx, cancel := context.WithTimeout(ctx, r.queryTimeout)
	defer cancel()

	executor := txmanager.ExecutorFromContext(ctx, r.pool)

	var status string
	err = executor.QueryRow(ctx, `
		SELECT status
		FROM trips
		WHERE id = $1
		FOR UPDATE
	`, dbID).Scan(&status)

	if errors.Is(err, pgx.ErrNoRows) {
		return tripDomain.ErrNotFound
	}
	if err != nil {
		return err
	}

	if status == string(tripDomain.StatusCompleted) {
		return tripDomain.ErrAlreadyCompleted
	}

	return nil
}

func (r *TripRepository) UpdateLastPositionAt(
	ctx context.Context,
	tripID string,
	recordedAt time.Time,
) error {
	parsedID, err := uuid.Parse(tripID)
	if err != nil {
		return err
	}

	dbID := pgtype.UUID{Bytes: parsedID, Valid: true}

	ctx, cancel := context.WithTimeout(ctx, r.queryTimeout)
	defer cancel()

	executor := txmanager.ExecutorFromContext(ctx, r.pool)

	_, err = executor.Exec(ctx, `
		UPDATE trips
		SET last_position_at = GREATEST(
			COALESCE(last_position_at, $2),
			$2
		)
		WHERE id = $1
	`, dbID, recordedAt)

	return err
}

func (r *TripRepository) MarkCommandProcessed(
	ctx context.Context,
	commandID string,
	tripID string,
) (bool, error) {
	parsedCommandID, err := uuid.Parse(commandID)
	if err != nil {
		return false, err
	}

	parsedTripID, err := uuid.Parse(tripID)
	if err != nil {
		return false, err
	}

	ctx, cancel := context.WithTimeout(ctx, r.queryTimeout)
	defer cancel()

	executor := txmanager.ExecutorFromContext(ctx, r.pool)

	tag, err := executor.Exec(ctx, `
        INSERT INTO processed_commands (command_id, trip_id)
        VALUES ($1, $2)
        ON CONFLICT (command_id) DO NOTHING
    `,
		pgtype.UUID{Bytes: parsedCommandID, Valid: true},
		pgtype.UUID{Bytes: parsedTripID, Valid: true},
	)
	if err != nil {
		return false, err
	}

	return tag.RowsAffected() == 1, nil
}
