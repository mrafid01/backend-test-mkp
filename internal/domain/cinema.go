package domain

import (
	"time"

	"github.com/google/uuid"
)

type Cinema struct {
	ID        uuid.UUID
	Name      string
	City      string
	CreatedAt time.Time
}
