package domain

import (
	"time"

	"github.com/google/uuid"
)

type Movie struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey"`
	Title           string
	DurationMinutes int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
