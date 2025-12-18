package domain

import (
	"time"

	"github.com/google/uuid"
)

type Schedule struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	MovieID   uuid.UUID `gorm:"type:uuid;not null"`
	StudioID  uuid.UUID `gorm:"type:uuid;not null"`
	StartTime time.Time `gorm:"not null"`
	Price     float64   `gorm:"type:numeric(12,2);not null"`
	Status    string    `gorm:"type:schedule_status"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
