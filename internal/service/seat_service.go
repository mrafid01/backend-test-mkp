package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/mrafid01/backend-test-mkp/internal/domain"
	"github.com/mrafid01/backend-test-mkp/internal/repository/postgres"
	redisrepo "github.com/mrafid01/backend-test-mkp/internal/repository/redis"
)

var ErrSeatAlreadyLocked = errors.New("seat already locked")

// SOMETHING WRONG
type SeatRepository interface {
	GetSeatsByStudio(ctx context.Context, studioID uuid.UUID) ([]domain.Seat, error)
	GetBookedSeats(ctx context.Context, scheduleID uuid.UUID) ([]uuid.UUID, error)
}

type SeatService interface {
	GetAvailableSeats(ctx context.Context, scheduleID uuid.UUID) ([]domain.ScheduleSeat, error)
	LockSeat(ctx context.Context, scheduleID, seatID uuid.UUID) error
	ReleaseSeat(ctx context.Context, scheduleID, seatID uuid.UUID) error
	IsSeatLocked(ctx context.Context, scheduleID, seatID uuid.UUID) (bool, error)
}

type seatService struct {
	cache redisrepo.CacheRepository
	repo  postgres.SeatRepository
}

func NewSeatService(cache redisrepo.CacheRepository, repo postgres.SeatRepository) SeatService {
	return &seatService{
		cache: cache,
		repo:  repo,
	}
}

func (s *seatService) GetAvailableSeats(ctx context.Context, scheduleID uuid.UUID) ([]domain.ScheduleSeat, error) {
	return s.repo.GetAvailableByScheduleID(ctx, scheduleID)
}

func (u *seatService) LockSeat(ctx context.Context, scheduleID, seatID uuid.UUID) error {
	// Mungkin bisa tambah validasi untuk check apakah scheduleID dan seatID memang ada dan masih AVAILABLE
	isLocked, err := u.cache.IsLocked(ctx, scheduleID.String(), seatID.String())
	if err != nil {
		return err
	}
	if isLocked {
		return ErrEmailAlreadyUsed
	}
	err = u.cache.LockSeat(ctx, scheduleID.String(), seatID.String())
	return err
}

func (u *seatService) ReleaseSeat(ctx context.Context, scheduleID, seatID uuid.UUID) error {
	return u.cache.UnlockSeat(ctx, scheduleID.String(), seatID.String())
}

func (u *seatService) IsSeatLocked(ctx context.Context, scheduleID, seatID uuid.UUID) (bool, error) {
	return u.cache.IsLocked(ctx, scheduleID.String(), seatID.String())
}
