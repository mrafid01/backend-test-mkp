package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/mrafid01/backend-test-mkp/internal/domain"
	"github.com/mrafid01/backend-test-mkp/internal/dto"
	"gorm.io/gorm"
)

type ScheduleRepository interface {
	CreateSchedule(ctx context.Context, s domain.Schedule) error
	GetScheduleByID(ctx context.Context, id uuid.UUID) (domain.Schedule, error)
	ListSchedules(ctx context.Context, cinemaID string) ([]domain.Schedule, error)
	UpdateSchedule(ctx context.Context, id uuid.UUID, req dto.UpdateScheduleRequest) error
	DeleteSchedule(ctx context.Context, id uuid.UUID) error
}

type scheduleRepository struct {
	db *gorm.DB
}

func NewScheduleRepository(db *gorm.DB) ScheduleRepository {
	return &scheduleRepository{
		db: db,
	}
}

func (r *scheduleRepository) CreateSchedule(ctx context.Context, s domain.Schedule) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}

	if s.Status == "" {
		s.Status = "ACTIVE"
	}

	return r.db.WithContext(ctx).Create(&s).Error
}

func (r *scheduleRepository) GetScheduleByID(ctx context.Context, id uuid.UUID) (domain.Schedule, error) {
	var schedule domain.Schedule

	err := r.db.WithContext(ctx).
		First(&schedule, "id = ?", id).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Schedule{}, err
	}

	return schedule, err
}

func (r *scheduleRepository) ListSchedules(ctx context.Context, cinemaID string) ([]domain.Schedule, error) {
	var schedules []domain.Schedule

	db := r.db.WithContext(ctx).
		Model(&domain.Schedule{}).
		Where(
			"schedules.start_time >= ? AND schedules.status = ?",
			time.Now(),
			"ACTIVE",
		)

	// Optional
	if cinemaID != "" {
		cinemaUUID, err := uuid.Parse(cinemaID)
		if err != nil {
			return nil, err
		}

		db = db.
			Joins("JOIN studios ON studios.id = schedules.studio_id").
			Where("studios.cinema_id = ?", cinemaUUID)
	}

	err := db.
		Order("schedules.start_time ASC").
		Find(&schedules).
		Error

	return schedules, err
}

func (r *scheduleRepository) UpdateSchedule(ctx context.Context, id uuid.UUID, req dto.UpdateScheduleRequest) error {
	updates := map[string]any{}

	if req.MovieID != nil {
		updates["movie_id"] = *req.MovieID
	}
	if req.StudioID != nil {
		updates["studio_id"] = *req.StudioID
	}
	if req.StartTime != nil {
		updates["start_time"] = *req.StartTime
	}
	if req.Price != nil {
		updates["price"] = *req.Price
	}

	if len(updates) == 0 {
		return nil
	}

	updates["updated_at"] = time.Now()

	result := r.db.WithContext(ctx).
		Model(&domain.Schedule{}).
		Where("id = ? AND status = ?", id, "ACTIVE").
		Updates(updates)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("schedule not found or already cancelled")
	}

	return nil
}

func (r *scheduleRepository) DeleteSchedule(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&domain.Schedule{}).
			Where("id = ? AND status = ?", id, "ACTIVE").
			Updates(map[string]any{
				"status":     "CANCELLED",
				"updated_at": time.Now(),
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errors.New("schedule not found or already cancelled")
		}

		// Asumsi jika tiket semuanya berhasil di refund
		if err := tx.Model(&domain.Ticket{}).
			Where("schedule_id = ?", id).
			Update("status", "REFUNDED").
			Error; err != nil {
			return err
		}

		return nil
	})
}
