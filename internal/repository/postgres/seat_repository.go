package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/mrafid01/backend-test-mkp/internal/domain"
	"gorm.io/gorm"
)

type SeatRepository interface {
	GetAvailableByScheduleID(ctx context.Context, scheduleID uuid.UUID) ([]domain.ScheduleSeat, error)
}

type seatRepository struct {
	db *gorm.DB
}

func NewSeatRepository(db *gorm.DB) SeatRepository {
	return &seatRepository{
		db: db,
	}
}

func (r *seatRepository) GetAvailableByScheduleID(ctx context.Context, scheduleID uuid.UUID) ([]domain.ScheduleSeat, error) {
	var seats []domain.ScheduleSeat

	err := r.db.WithContext(ctx).
		Preload("Seat").
		Where("schedule_id = ? AND status = ?", scheduleID, "AVAILABLE").
		Order("seat.seat_code ASC").
		Find(&seats).
		Error

	return seats, err
}

func (r *Repository) ListSeatsByStudio(ctx context.Context, studioID uuid.UUID) ([]domain.Seat, error) {
	rows, err := r.Queries.ListSeatsByStudio(ctx, studioID)
	if err != nil {
		return nil, err
	}

	var result []domain.Seat
	for _, s := range rows {
		result = append(result, domain.Seat{
			ID:       s.ID,
			StudioID: s.StudioID,
			SeatCode: s.SeatCode,
		})
	}
	return result, nil
}
