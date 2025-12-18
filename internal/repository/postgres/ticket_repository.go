package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/mrafid01/backend-test-mkp/internal/domain"
	"gorm.io/gorm"
)

type TicketRepository interface {
	CreateTickets(ctx context.Context, txID, scheduleID uuid.UUID, seats []domain.Seat) error
}

type ticketRepository struct {
	db *gorm.DB
}

func NewTicketRepository(db *gorm.DB) TicketRepository {
	return &ticketRepository{
		db: db,
	}
}

func (r *ticketRepository) CreateTickets(ctx context.Context, txID, scheduleID uuid.UUID, seats []domain.Seat) error {
	var tickets []domain.Ticket

	for _, seat := range seats {
		tickets = append(tickets, domain.Ticket{
			ID:            uuid.New(),
			TransactionID: txID,
			ScheduleID:    scheduleID,
			SeatID:        seat.ID,
			CreatedAt:     time.Now(),
		})
	}

	return r.db.WithContext(ctx).Create(&tickets).Error
}
