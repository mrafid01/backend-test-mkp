package domain

import (
	"time"

	"github.com/google/uuid"
)

type Seat struct {
	ID        uuid.UUID
	StudioID  uuid.UUID
	SeatCode  string
	CreatedAt time.Time
}

