package postgres

import (
	"context"

	"github.com/hl-ticketon/common/connections"
	"github.com/hl-ticketon/common/entities"
	"github.com/hl-ticketon/common/utils"
	"github.com/jackc/pgx/v5"

	locationSvc "github.com/hl-ticketon/event-service/internal/application/location"
	"github.com/hl-ticketon/event-service/internal/domain/location"
)

type locationRepository struct {
	db *connections.Postgres
}

func NewLocationRepository(db *connections.Postgres) *locationRepository {
	return &locationRepository{
		db: db,
	}
}

func (r *locationRepository) CreateLocation(ctx context.Context, name string, address string, latitude *float64, longitude *float64, ownerOrganizationId *entities.ID, seats []locationSvc.CreateLocationReqSeat) (*entities.ID, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := `INSERT INTO locations (name, address, latitude, longitude, owner_organization_id) VALUES ($1, $2, $3, $4, $5) RETURNING id`
	var locationID entities.ID
	if err := tx.QueryRow(ctx, query, name, address, latitude, longitude, ownerOrganizationId).Scan(&locationID); err != nil {
		return nil, err
	}

	sqrl := r.db.Builder.Insert("seats").Columns("location_id", "type", "name", "row", "number")

	for _, seat := range seats {
		sqrl = sqrl.Values(locationID, seat.Type, seat.Name, seat.Row, seat.Number)
	}

	query, args, err := sqrl.ToSql()
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, query, args...); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return utils.Ptr(locationID), nil
}

func (r *locationRepository) ListLocations(ctx context.Context, pageSize int64, pageNumber int64) (locations *[]location.Location, totalCount *int64, err error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(ctx)

	query := `
	SELECT 
		id, name, address, latitude, longitude, owner_organization_id, (SELECT COUNT(*) FROM seats WHERE location_id = id), image_urls, created_at, updated_at
	FROM 
	 	locations
	WHERE deleted_at IS NULL
	ORDER BY created_at DESC
	LIMIT $1 OFFSET $2`
	rows, err := tx.Query(ctx, query, pageSize, (pageNumber-1)*pageSize)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	locs := make([]location.Location, 0)
	for rows.Next() {
		var loc location.Location
		if err := rows.Scan(
			&loc.ID,
			&loc.Name,
			&loc.Address,
			&loc.Latitude,
			&loc.Longitude,
			&loc.OwnerOrganizationID,
			&loc.Capacity,
			&loc.ImageURLs,
			&loc.CreatedAt,
			&loc.UpdatedAt,
		); err != nil {
			return nil, nil, err
		}
		locs = append(locs, loc)
	}

	query = `SELECT COUNT(*) FROM locations WHERE deleted_at IS NULL`
	var count int64
	if err := tx.QueryRow(ctx, query).Scan(&count); err != nil {
		return nil, nil, err
	}
	totalCount = &count

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}

	return &locs, totalCount, nil
}

func (r *locationRepository) GetLocationByID(ctx context.Context, id entities.ID) (*location.Location, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := `SELECT id, name, address, latitude, longitude, owner_organization_id, image_urls, created_at, updated_at, deleted_at FROM locations WHERE id = $1`
	var loc location.Location
	if err := tx.QueryRow(ctx, query, id).Scan(
		&loc.ID,
		&loc.Name,
		&loc.Address,
		&loc.Latitude,
		&loc.Longitude,
		&loc.OwnerOrganizationID,
		&loc.ImageURLs,
		&loc.CreatedAt,
		&loc.UpdatedAt,
		&loc.DeletedAt,
	); err != nil {
		return nil, err
	}
	query = `SELECT COUNT(*) FROM seats WHERE location_id = $1`
	if err := tx.QueryRow(ctx, query, id).Scan(&loc.Capacity); err != nil {
		return nil, err
	}

	seats, err := r.GetSeatsByLocationID(ctx, tx, id)
	if err != nil {
		return nil, err
	}

	loc.Seats = &seats
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &loc, nil
}

func (r *locationRepository) DeleteLocation(ctx context.Context, id entities.ID) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `UPDATE locations SET deleted_at = CURRENT_TIMESTAMP WHERE id = $1`
	if _, err := tx.Exec(ctx, query, id); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *locationRepository) GetSeatsByLocationID(ctx context.Context, tx pgx.Tx, locationID entities.ID) ([]entities.Seat, error) {
	query := `
		SELECT id, type, name, row, number, created_at, updated_at, deleted_at FROM seats where location_id = $1
	`

	rows, err := tx.Query(ctx, query, locationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var seats []entities.Seat
	for rows.Next() {
		var seat entities.Seat
		if err := rows.Scan(
			&seat.ID,
			&seat.Type,
			&seat.Name,
			&seat.Row,
			&seat.Number,
			&seat.CreatedAt,
			&seat.UpdatedAt,
			&seat.DeletedAt,
		); err != nil {
			return nil, err
		}
		seats = append(seats, seat)
	}

	return seats, nil
}
