package location

import (
	"time"

	"github.com/hl-ticketon/common/entities"
)

type Location struct {
	ID                  entities.ID
	Name                string
	Address             string
	Latitude            *float64
	Longitude           *float64
	OwnerOrganizationID *entities.ID
	Seats               *[]entities.Seat
	Capacity            *int32
	ImageURLs           []string
	CreatedAt           time.Time
	UpdatedAt           time.Time
	DeletedAt           *time.Time
}

func (e *Location) IsValid() bool {
	return true
}
