package domain

import (
	"time"

	"github.com/google/uuid"
)

type Studio struct {
	ID        uuid.UUID
	CinemaID  uuid.UUID
	Name      string
	CreatedAt time.Time
}
