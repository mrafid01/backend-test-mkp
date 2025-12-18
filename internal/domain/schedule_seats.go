package domain

import (
	"time"

	"github.com/google/uuid"
)

type ScheduleSeat struct {
	ID         uuid.UUID
	ScheduleID uuid.UUID
	SeatID     uuid.UUID
	Status     string
	CreatedAt  time.Time
	UpdatedAt  time.Time

	Seat Seat `gorm:"foreignKey:SeatID"`
}
