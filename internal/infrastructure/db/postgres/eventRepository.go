package postgres

import (
	"context"

	"github.com/hl-ticketon/common/connections"
	"github.com/hl-ticketon/common/entities"
	"github.com/hl-ticketon/common/utils"
	"github.com/jackc/pgx/v5"

	eventSvc "github.com/hl-ticketon/event-service/internal/application/event"
	"github.com/hl-ticketon/event-service/internal/domain/event"
	"github.com/hl-ticketon/event-service/internal/domain/seat"
)

type SeatsRepository interface {
	GetSeatsByLocationID(ctx context.Context, tx pgx.Tx, locationID entities.ID) ([]seat.Seat, error)
}

type eventRepository struct {
	db        *connections.Postgres
	seatsRepo SeatsRepository
}

func NewEventRepository(db *connections.Postgres, seatsRepo SeatsRepository) *eventRepository {
	return &eventRepository{
		db:        db,
		seatsRepo: seatsRepo,
	}
}

func (r *eventRepository) CreateEvent(ctx context.Context, name string, description string, locationID entities.ID, organizationID entities.ID, eventSessions []eventSvc.CreateEventSessionReq) (*entities.ID, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := `INSERT INTO events (name, description, location_id, organization_id) VALUES ($1, $2, $3, $4) RETURNING id`
	var eventID entities.ID
	if err := tx.QueryRow(ctx, query, name, description, locationID, organizationID).Scan(&eventID); err != nil {
		return nil, err
	}

	for _, event := range eventSessions {
		sqrl := r.db.Builder.Insert("event_sessions").Columns("event_id", "start_time", "end_time", "start_selling_time", "end_selling_time").Values(eventID, event.StartTime, event.EndTime, event.StartSellingTime, event.EndSellingTime).Suffix("RETURNING id")
		query, args, err := sqrl.ToSql()
		if err != nil {
			return nil, err
		}
		var eventSessionID entities.ID
		if err := tx.QueryRow(ctx, query, args...).Scan(&eventSessionID); err != nil {
			return nil, err
		}
		for _, seatGroup := range event.SeatGroups {
			sqrl := r.db.Builder.Insert("seat_groups").Columns("event_session_id", "name", "price_in_tiyn").Values(eventSessionID, seatGroup.Name, seatGroup.PriceInTiyn).Suffix("RETURNING id")
			query, args, err := sqrl.ToSql()
			if err != nil {
				return nil, err
			}
			var seatGroupID entities.ID
			if err := tx.QueryRow(ctx, query, args...).Scan(&seatGroupID); err != nil {
				return nil, err
			}
			for _, seatID := range seatGroup.SeatIDs {
				sqrl := r.db.Builder.Insert("seat_group_seats").Columns("seat_group_id", "seat_id").Values(seatGroupID, seatID)
				query, args, err := sqrl.ToSql()
				if err != nil {
					return nil, err
				}
				if _, err := tx.Exec(ctx, query, args...); err != nil {
					return nil, err
				}
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return utils.Ptr(eventID), nil
}

func (r *eventRepository) ListEvents(ctx context.Context, pageSize int64, pageNumber int64) (*[]event.Event, *int64, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(ctx)

	query := `
	SELECT 
		id, name, description, location_id, organization_id, image_urls, created_at, updated_at
	FROM 
	 	events
	WHERE deleted_at IS NULL
	ORDER BY created_at DESC
	LIMIT $1 OFFSET $2`
	rows, err := tx.Query(ctx, query, pageSize, (pageNumber-1)*pageSize)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	events := make([]event.Event, 0)
	for rows.Next() {
		var evnt event.Event
		if err := rows.Scan(
			&evnt.ID,
			&evnt.Name,
			&evnt.Description,
			&evnt.LocationID,
			&evnt.OrganizationID,
			&evnt.ImageURLs,
			&evnt.CreatedAt,
			&evnt.UpdatedAt,
		); err != nil {
			return nil, nil, err
		}
		events = append(events, evnt)
	}

	var totalCount int64
	countQuery := `SELECT COUNT(*) FROM events WHERE deleted_at IS NULL`
	if err := tx.QueryRow(ctx, countQuery).Scan(&totalCount); err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}

	return &events, &totalCount, nil
}

func (r *eventRepository) GetEventByID(ctx context.Context, id entities.ID) (*event.Event, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := `
	SELECT 
		id, name, description, location_id, organization_id, image_urls, created_at, updated_at, deleted_at
	FROM events WHERE id = $1
	`

	var evnt event.Event
	if err := tx.QueryRow(ctx, query, id).Scan(
		&evnt.ID,
		&evnt.Name,
		&evnt.Description,
		&evnt.LocationID,
		&evnt.OrganizationID,
		&evnt.ImageURLs,
		&evnt.CreatedAt,
		&evnt.UpdatedAt,
		&evnt.DeletedAt,
	); err != nil {
		return nil, err
	}

	query = `
		SELECT
			id, event_id, start_time, end_time, created_at, updated_at, deleted_at
		FROM event_sessions where event_id = $1
	`
	rows, err := tx.Query(ctx, query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	eventSessions := make([]event.EventSession, 0)
	for rows.Next() {
		var eventSession event.EventSession
		if err := rows.Scan(
			&eventSession.ID,
			&eventSession.StartTime,
			&eventSession.EndTime,
			&eventSession.CreatedAt,
			&eventSession.UpdatedAt,
			&eventSession.DeletedAt,
		); err != nil {
			return nil, err
		}

		seatGroupsQuery := `
			SELECT
				id, name, price_in_tiyn
			FROM seat_groups WHERE event_session_id = $1
		`
		seatGroupsRows, err := tx.Query(ctx, seatGroupsQuery, eventSession.ID)
		if err != nil {
			return nil, err
		}
		defer seatGroupsRows.Close()

		seatGroups := make([]event.SeatGroup, 0)
		for seatGroupsRows.Next() {
			var seatGroupID entities.ID
			var seatGroup event.SeatGroup
			if err := seatGroupsRows.Scan(
				&seatGroupID,
				&seatGroup.Name,
				&seatGroup.PriceInTiyn,
			); err != nil {
				return nil, err
			}

			seatsQuery := `
			SELECT
				s.id, s.type, s.name, s.row, s.number, s.created_at, s.updated_at, s.deleted_at
			FROM seats s
			JOIN seat_group_seats sgs ON s.id = sgs.seat_id
			WHERE sgs.seat_group_id = $1
			`

			seatsRows, err := tx.Query(ctx, seatsQuery, seatGroupID)
			if err != nil {
				return nil, err
			}
			defer seatsRows.Close()

			seats := make([]seat.Seat, 0)
			for seatsRows.Next() {
				var s seat.Seat
				if err := seatsRows.Scan(
					&s.ID,
					&s.Type,
					&s.Name,
					&s.Row,
					&s.Number,
					&s.CreatedAt,
					&s.UpdatedAt,
					&s.DeletedAt,
				); err != nil {
					return nil, err
				}
				seats = append(seats, s)
			}
			seatGroup.Seats = seats

			seatGroups = append(seatGroups, seatGroup)
		}
		eventSession.SeatGroups = seatGroups
		eventSessions = append(eventSessions, eventSession)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &evnt, nil
}

func (r *eventRepository) DeleteEvent(ctx context.Context, id entities.ID) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `UPDATE events SET deleted_at = CURRENT_TIMESTAMP WHERE id = $1`
	if _, err := tx.Exec(ctx, query, id); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
