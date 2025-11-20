package seat

import (
	"time"

	"github.com/hl-ticketon/common/entities"
)

type SeatType string

const (
	SeatTypeROW    SeatType = "ROW"
	SeatTypeSECTOR SeatType = "SECTOR"
	SeatTypeFREE   SeatType = "FREE"
)

func SeatTypeFromString(s string) SeatType {
	switch s {
	case "ROW":
		return SeatTypeROW
	case "SECTOR":
		return SeatTypeSECTOR
	case "FREE":
		return SeatTypeFREE
	default:
		return ""
	}
}

type Seat struct {
	ID        entities.ID
	Type      SeatType
	Name      string
	Row       *int32
	Number    *int32
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

func (s *Seat) IsValid() bool {
	return true
}
