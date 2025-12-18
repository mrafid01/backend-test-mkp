package domain

import (
	"time"

	"github.com/google/uuid"
)

type Ticket struct {
	ID            uuid.UUID
	TransactionID uuid.UUID
	SeatID        uuid.UUID
	ScheduleID    uuid.UUID
	CreatedAt     time.Time
}
