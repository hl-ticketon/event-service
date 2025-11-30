```
// func (r *eventRepository) CreateEvent(ctx context.Context, name string, description string, locationID entities.ID, organizationID entities.ID, eventSessions []eventSvc.CreateEventSessionReq) (*entities.ID, error) {
// 	tx, err := r.db.Pool.Begin(ctx)
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer tx.Rollback(ctx)

// 	query := `INSERT INTO events (name, description, location_id, organization_id) VALUES ($1, $2, $3, $4) RETURNING id`
// 	var eventID entities.ID
// 	if err := tx.QueryRow(ctx, query, name, description, locationID, organizationID).Scan(&eventID); err != nil {
// 		return nil, err
// 	}

// 	for _, event := range eventSessions {
// 		sqrl := r.db.Builder.Insert("event_sessions").Columns("event_id", "start_time", "end_time").Values(eventID, event.StartTime, event.EndTime).Suffix("RETURNING id")
// 		query, args, err := sqrl.ToSql()
// 		if err != nil {
// 			return nil, err
// 		}
// 		var eventSessionID entities.ID
// 		if err := tx.QueryRow(ctx, query, args...).Scan(&eventSessionID); err != nil {
// 			return nil, err
// 		}
// 		for _, seatGroup := range event.SeatGroups {
// 			sqrl := r.db.Builder.Insert("seat_groups").Columns("event_session_id", "name", "price_in_tiyn").Values(eventSessionID, seatGroup.Name, seatGroup.PriceInTiyn).Suffix("RETURNING id")
// 			query, args, err := sqrl.ToSql()
// 			if err != nil {
// 				return nil, err
// 			}
// 			var seatGroupID entities.ID
// 			if err := tx.QueryRow(ctx, query, args...).Scan(&seatGroupID); err != nil {
// 				return nil, err
// 			}
// 			for _, seatID := range seatGroup.SeatIDs {
// 				sqrl := r.db.Builder.Insert("seat_group_seats").Columns("seat_group_id", "seat_id").Values(seatGroupID, seatID)
// 				query, args, err := sqrl.ToSql()
// 				if err != nil {
// 					return nil, err
// 				}
// 				if _, err := tx.Exec(ctx, query, args...); err != nil {
// 					return nil, err
// 				}
// 			}
// 		}
// 	}

// 	if err := tx.Commit(ctx); err != nil {
// 		return nil, err
// 	}

// 	return utils.Ptr(eventID), nil
// }
```
