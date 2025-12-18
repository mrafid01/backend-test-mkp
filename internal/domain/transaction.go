package domain

import (
	"time"

	"github.com/google/uuid"
)

type Transaction struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID     uuid.UUID `gorm:"type:uuid;not null"`
	ScheduleID uuid.UUID `gorm:"type:uuid;not null"`
	Status     string    `gorm:"type:transaction_status;not null"`
	TotalPrice float64   `gorm:"type:numeric(12,2);not null"`
	CreatedAt  time.Time
}
