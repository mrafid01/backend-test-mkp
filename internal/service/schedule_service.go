package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/mrafid01/backend-test-mkp/internal/domain"
	"github.com/mrafid01/backend-test-mkp/internal/dto"
	"github.com/mrafid01/backend-test-mkp/internal/repository/postgres"
	"gorm.io/gorm"
)

type ScheduleService interface {
	Create(ctx context.Context, movieID, studioID uuid.UUID, start time.Time, price float64) error
	List(ctx context.Context, cinemaID string) ([]domain.Schedule, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Schedule, error)
	Update(ctx context.Context, id uuid.UUID, req dto.UpdateScheduleRequest) error
	Delete(ctx context.Context, id uuid.UUID) error
	Cancel(ctx context.Context, id uuid.UUID) error
}

type scheduleService struct {
	db           *gorm.DB
	scheduleRepo postgres.ScheduleRepository
	seatRepo     postgres.SeatRepository
}

func NewScheduleService(db *gorm.DB, scheduleRepo postgres.ScheduleRepository, seatRepo postgres.SeatRepository) ScheduleService {
	return &scheduleService{
		db:           db,
		scheduleRepo: scheduleRepo,
		seatRepo:     seatRepo,
	}
}

func (s *scheduleService) Create(ctx context.Context, movieID, studioID uuid.UUID, start time.Time, price float64) error {
	if movieID == uuid.Nil || studioID == uuid.Nil {
		return errors.New("invalid movie or studio id")
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Create schedule
		schedule := domain.Schedule{
			ID:        uuid.New(),
			MovieID:   movieID,
			StudioID:  studioID,
			StartTime: start,
			Price:     price,
			Status:    "ACTIVE",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		if err := tx.Create(&schedule).Error; err != nil {
			return err
		}

		// Ambil semua seat studio
		var seats []domain.Seat
		if err := tx.
			Where("studio_id = ?", studioID).
			Find(&seats).
			Error; err != nil {
			return err
		}

		if len(seats) == 0 {
			return errors.New("studio has no seats")
		}

		// Generate schedule_seats
		now := time.Now()
		scheduleSeats := make([]domain.ScheduleSeat, 0, len(seats))

		for _, seat := range seats {
			scheduleSeats = append(scheduleSeats, domain.ScheduleSeat{
				ID:         uuid.New(),
				ScheduleID: schedule.ID,
				SeatID:     seat.ID,
				Status:     "AVAILABLE",
				CreatedAt:  now,
				UpdatedAt:  now,
			})
		}

		// Bulk insert schedule_seats
		if err := tx.Create(&scheduleSeats).Error; err != nil {
			return err
		}

		return nil
	})
}

func (s *scheduleService) List(ctx context.Context, cinemaID string) ([]domain.Schedule, error) {
	return s.scheduleRepo.ListSchedules(ctx, cinemaID)
}

func (s *scheduleService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Schedule, error) {
	if id == uuid.Nil {
		return nil, errors.New("invalid schedule id")
	}

	result, err := s.scheduleRepo.GetScheduleByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (s *scheduleService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateScheduleRequest) error {
	if id == uuid.Nil {
		return errors.New("invalid schedule id")
	}

	_, err := s.scheduleRepo.GetScheduleByID(ctx, id)
	if err != nil {
		return err
	}

	return s.scheduleRepo.UpdateSchedule(ctx, id, req)
}

func (s *scheduleService) Delete(ctx context.Context, id uuid.UUID) error {
	if id == uuid.Nil {
		return errors.New("invalid schedule id")
	}

	return s.scheduleRepo.DeleteSchedule(ctx, id)
}

func (s *scheduleService) Cancel(ctx context.Context, id uuid.UUID) error {
	if id == uuid.Nil {
		return errors.New("invalid schedule id")
	}

	// 1. Cancel schedule (status -> CANCELLED)
	if err := s.scheduleRepo.DeleteSchedule(ctx, id); err != nil {
		return err
	}

	// 2. Trigger refund (jika memungkinkan)
	// Bisa pake Rabbitmq untuk di publish dan dikerjakan oleh aplikasi services lainnya (asynchronus)

	return nil
}
