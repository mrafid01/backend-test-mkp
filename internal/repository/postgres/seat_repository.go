package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/mrafid01/backend-test-mkp/internal/domain"
	"gorm.io/gorm"
)

type SeatRepository interface {
	GetAvailableByScheduleID(ctx context.Context, scheduleID uuid.UUID) ([]domain.ScheduleSeat, error)
	GetByStudioID(ctx context.Context, studioID uuid.UUID) ([]domain.Seat, error)
	BulkCreateScheduleSeat(ctx context.Context, seats []domain.ScheduleSeat) error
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
		Model(&domain.ScheduleSeat{}).
		Joins("JOIN seats ON seats.id = schedule_seats.seat_id").
		Where(
			"schedule_seats.schedule_id = ? AND schedule_seats.status = ?",
			scheduleID,
			"AVAILABLE",
		).
		Order("seats.seat_code ASC").
		Preload("Seat").
		Find(&seats).
		Error

	return seats, err
}

func (r *seatRepository) GetByStudioID(ctx context.Context, studioID uuid.UUID) ([]domain.Seat, error) {
	var seats []domain.Seat
	err := r.db.WithContext(ctx).
		Where("studio_id = ?", studioID).
		Find(&seats).
		Error
	return seats, err
}

func (r *seatRepository) BulkCreateScheduleSeat(ctx context.Context, seats []domain.ScheduleSeat) error {
	return r.db.WithContext(ctx).Create(&seats).Error
}
