package event

import (
	"time"

	"github.com/hl-ticketon/common/entities"
	"github.com/hl-ticketon/event-service/internal/domain/seat"
)

type Event struct {
	ID             entities.ID
	Name           string
	Description    string
	LocationID     entities.ID
	OrganizationID entities.ID
	ImageURLs      []string
	EventSessions  []EventSession
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}

type EventSession struct {
	ID         entities.ID
	StartTime  *time.Time
	EndTime    *time.Time
	SeatGroups []SeatGroup
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  *time.Time
}

type SeatGroup struct {
	Name        string
	PriceInTiyn int64
	Seats       []seat.Seat
}
