package domain

import (
	"time"

	"github.com/google/uuid"
)

type ScheduleSeat struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	ScheduleID uuid.UUID `gorm:"type:uuid;not null"`
	SeatID     uuid.UUID `gorm:"type:uuid;not null"`
	Status     string    `gorm:"type:seat_status;not null"`
	CreatedAt  time.Time
	UpdatedAt  time.Time

	Seat Seat `gorm:"foreignKey:SeatID"`
}
