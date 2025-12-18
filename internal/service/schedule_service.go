package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/mrafid01/backend-test-mkp/internal/domain"
	"github.com/mrafid01/backend-test-mkp/internal/dto"
	"github.com/mrafid01/backend-test-mkp/internal/repository/postgres"
)

type ScheduleService interface {
	Create(ctx context.Context, movieID, studioID uuid.UUID, start time.Time, price float64) error
	List(ctx context.Context) ([]domain.Schedule, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Schedule, error)
	Update(ctx context.Context, id uuid.UUID, req dto.UpdateScheduleRequest) error
	Delete(ctx context.Context, id uuid.UUID) error
	Cancel(ctx context.Context, id uuid.UUID) error
}

type scheduleService struct {
	repo postgres.ScheduleRepository
}

func NewScheduleService(repo postgres.ScheduleRepository) ScheduleService {
	return &scheduleService{
		repo: repo,
	}
}

func (s *scheduleService) Create(ctx context.Context, movieID, studioID uuid.UUID, start time.Time, price float64) error {
	if movieID == uuid.Nil || studioID == uuid.Nil {
		return errors.New("invalid movie or studio id")
	}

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

	return s.repo.CreateSchedule(ctx, schedule)
}

func (s *scheduleService) List(ctx context.Context) ([]domain.Schedule, error) {
	return s.repo.ListSchedules(ctx)
}

func (s *scheduleService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Schedule, error) {
	if id == uuid.Nil {
		return nil, errors.New("invalid schedule id")
	}

	result, err := s.repo.GetScheduleByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (s *scheduleService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateScheduleRequest) error {
	if id == uuid.Nil {
		return errors.New("invalid schedule id")
	}

	_, err := s.repo.GetScheduleByID(ctx, id)
	if err != nil {
		return err
	}

	return s.repo.UpdateSchedule(ctx, id, req)
}

func (s *scheduleService) Delete(ctx context.Context, id uuid.UUID) error {
	if id == uuid.Nil {
		return errors.New("invalid schedule id")
	}

	return s.repo.DeleteSchedule(ctx, id)
}

func (s *scheduleService) Cancel(
	ctx context.Context,
	id uuid.UUID,
) error {

	if id == uuid.Nil {
		return errors.New("invalid schedule id")
	}

	// 1. Cancel schedule (status -> CANCELLED)
	if err := s.repo.DeleteSchedule(ctx, id); err != nil {
		return err
	}

	// 2. Trigger refund (jika memungkinkan)
	// Bisa pake Rabbitmq untuk di publish dan dikerjakan oleh aplikasi services lainnya (asynchronus)

	return nil
}
