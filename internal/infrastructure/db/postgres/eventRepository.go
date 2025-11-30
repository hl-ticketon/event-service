package postgres

import (
	"context"
	"database/sql"
	"time"

	"github.com/hl-ticketon/common/connections"
	"github.com/hl-ticketon/common/entities"
	"github.com/hl-ticketon/common/utils"
	"github.com/jackc/pgx/v5"

	eventSvc "github.com/hl-ticketon/event-service/internal/application/event"
	"github.com/hl-ticketon/event-service/internal/domain/event"
)

type SeatsRepository interface {
	GetSeatsByLocationID(ctx context.Context, tx pgx.Tx, locationID entities.ID) ([]entities.Seat, error)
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

	query := `INSERT INTO events (name, description, location_id, organization_id) 
          VALUES ($1, $2, $3, $4) RETURNING id`
	var eventID entities.ID
	if err := tx.QueryRow(ctx, query, name, description, locationID, organizationID).Scan(&eventID); err != nil {
		return nil, err
	}

	if len(eventSessions) == 0 {
		if err := tx.Commit(ctx); err != nil {
			return nil, err
		}
		return utils.Ptr(eventID), nil
	}

	// Insert event sessions
	sessionBatch := &pgx.Batch{}
	for _, session := range eventSessions {
		query := `INSERT INTO event_sessions (event_id, start_time, end_time) VALUES ($1, $2, $3) RETURNING id`
		sessionBatch.Queue(query, eventID, session.StartTime, session.EndTime)
	}

	br := tx.SendBatch(ctx, sessionBatch)
	sessionIDs := make([]entities.ID, 0, len(eventSessions))
	for i := 0; i < len(eventSessions); i++ {
		var sessionID entities.ID
		if err := br.QueryRow().Scan(&sessionID); err != nil {
			br.Close()
			return nil, err
		}
		sessionIDs = append(sessionIDs, sessionID)
	}
	br.Close()

	// Insert seat groups
	seatGroupBatch := &pgx.Batch{}
	type seatGroupInfo struct {
		sessionIdx int
		groupIdx   int
	}
	seatGroupMapping := make([]seatGroupInfo, 0)

	for sessionIdx, session := range eventSessions {
		for groupIdx, seatGroup := range session.SeatGroups {
			sqrl := r.db.Builder.Insert("seat_groups").
				Columns("event_session_id", "name", "price_in_tiyn").
				Values(sessionIDs[sessionIdx], seatGroup.Name, seatGroup.PriceInTiyn).
				Suffix("RETURNING id")

			query, args, err := sqrl.ToSql()
			if err != nil {
				return nil, err
			}

			seatGroupBatch.Queue(query, args...)
			seatGroupMapping = append(seatGroupMapping, seatGroupInfo{
				sessionIdx: sessionIdx,
				groupIdx:   groupIdx,
			})
		}
	}

	var seatGroupIDs []entities.ID
	if len(seatGroupMapping) > 0 {
		sgBr := tx.SendBatch(ctx, seatGroupBatch)
		seatGroupIDs = make([]entities.ID, 0, len(seatGroupMapping))

		for i := 0; i < len(seatGroupMapping); i++ {
			var sgID entities.ID
			if err := sgBr.QueryRow().Scan(&sgID); err != nil {
				sgBr.Close()
				return nil, err
			}
			seatGroupIDs = append(seatGroupIDs, sgID)
		}
		sgBr.Close()
	}

	// Insert seat group seats
	if len(seatGroupIDs) > 0 {
		sgsBatch := &pgx.Batch{}

		for i, mapping := range seatGroupMapping {
			session := eventSessions[mapping.sessionIdx]
			seatGroup := session.SeatGroups[mapping.groupIdx]

			for _, seatID := range seatGroup.SeatIDs {
				// FIX: Added VALUES clause
				query := `INSERT INTO seat_group_seats(seat_group_id, seat_id) VALUES ($1, $2)`
				sgsBatch.Queue(query, seatGroupIDs[i], seatID)
			}
		}

		if sgsBatch.Len() > 0 {
			sgsBr := tx.SendBatch(ctx, sgsBatch)

			for i := 0; i < sgsBatch.Len(); i++ {
				if _, err := sgsBr.Exec(); err != nil {
					sgsBr.Close()
					return nil, err
				}
			}
			sgsBr.Close()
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
	query := `
    SELECT 
        e.id, e.name, e.description, e.location_id, e.organization_id, 
        e.image_urls, e.created_at, e.updated_at, e.deleted_at,
        es.id, es.start_time, es.end_time, es.created_at, es.updated_at, es.deleted_at,
        sg.id, sg.name, sg.price_in_tiyn,
        s.id, s.type, s.name, s.row, s.number, s.created_at, s.updated_at, s.deleted_at
    FROM events e
    LEFT JOIN event_sessions es ON es.event_id = e.id
    LEFT JOIN seat_groups sg ON sg.event_session_id = es.id
    LEFT JOIN seat_group_seats sgs ON sgs.seat_group_id = sg.id
    LEFT JOIN seats s ON s.id = sgs.seat_id
    WHERE e.id = $1
    ORDER BY es.id, sg.id, s.id
    `

	rows, err := r.db.Pool.Query(ctx, query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var evnt *event.Event
	sessionsMap := make(map[entities.ID]*event.EventSession)
	seatGroupsMap := make(map[entities.ID]*event.SeatGroup)

	for rows.Next() {
		var (
			eventID, locID, orgID          entities.ID
			eventName, eventDesc           string
			imageURLs                      []string
			eventCreatedAt, eventUpdatedAt time.Time
			eventDeletedAt                 *time.Time

			sessionID                          *entities.ID
			sessionStart, sessionEnd           *time.Time
			sessionCreatedAt, sessionUpdatedAt *time.Time
			sessionDeletedAt                   *time.Time

			seatGroupID    *entities.ID
			seatGroupName  *string
			seatGroupPrice *int64

			seatID                       *entities.ID
			seatType                     *entities.SeatType
			seatName                     *string
			seatRow, seatNumber          *int32
			seatCreatedAt, seatUpdatedAt *time.Time
			seatDeletedAt                *time.Time
		)

		if err := rows.Scan(
			&eventID, &eventName, &eventDesc, &locID, &orgID,
			&imageURLs, &eventCreatedAt, &eventUpdatedAt, &eventDeletedAt,
			&sessionID, &sessionStart, &sessionEnd, &sessionCreatedAt, &sessionUpdatedAt, &sessionDeletedAt,
			&seatGroupID, &seatGroupName, &seatGroupPrice,
			&seatID, &seatType, &seatName, &seatRow, &seatNumber, &seatCreatedAt, &seatUpdatedAt, &seatDeletedAt,
		); err != nil {
			return nil, err
		}

		// Initialize event once
		if evnt == nil {
			evnt = &event.Event{
				ID:             eventID,
				Name:           eventName,
				Description:    eventDesc,
				LocationID:     locID,
				OrganizationID: orgID,
				ImageURLs:      imageURLs,
				CreatedAt:      eventCreatedAt,
				UpdatedAt:      eventUpdatedAt,
				DeletedAt:      eventDeletedAt,
			}
		}

		// Build sessions
		if sessionID != nil {
			if _, exists := sessionsMap[*sessionID]; !exists {
				sessionsMap[*sessionID] = &event.EventSession{
					ID:         *sessionID,
					StartTime:  *sessionStart,
					EndTime:    *sessionEnd,
					CreatedAt:  *sessionCreatedAt,
					UpdatedAt:  *sessionUpdatedAt,
					DeletedAt:  sessionDeletedAt,
					SeatGroups: []event.SeatGroup{},
				}
			}

			// Build seat groups
			if seatGroupID != nil {
				if _, exists := seatGroupsMap[*seatGroupID]; !exists {
					seatGroupsMap[*seatGroupID] = &event.SeatGroup{
						Name:        *seatGroupName,
						PriceInTiyn: *seatGroupPrice,
						Seats:       []entities.Seat{},
					}
				}

				// Add seat to group
				if seatID != nil {
					seatGroupsMap[*seatGroupID].Seats = append(
						seatGroupsMap[*seatGroupID].Seats,
						entities.Seat{
							ID:        *seatID,
							Type:      *seatType,
							Name:      *seatName,
							Row:       seatRow,
							Number:    seatNumber,
							CreatedAt: *seatCreatedAt,
							UpdatedAt: *seatUpdatedAt,
							DeletedAt: seatDeletedAt,
						},
					)
				}
			}
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if evnt == nil {
		return nil, sql.ErrNoRows
	}

	// Assemble the structure
	for _, session := range sessionsMap {
		for _, seatGroup := range seatGroupsMap {
			session.SeatGroups = append(session.SeatGroups, *seatGroup)
		}
		evnt.EventSessions = append(evnt.EventSessions, *session)
	}

	return evnt, nil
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
