package redisrepo

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type CacheRepository interface {
	LockSeat(ctx context.Context, scheduleID, seatID string) error
	UnlockSeat(ctx context.Context, scheduleID, seatID string) error
	IsLocked(ctx context.Context, scheduleID, seatID string) (bool, error)
}

type SeatLockRepository struct {
	client *redis.Client
	ttl    time.Duration
}

func NewSeatLockRepository(client *redis.Client) *SeatLockRepository {
	return &SeatLockRepository{
		client: client,
		ttl:    5 * time.Minute,
	}
}

func (r *SeatLockRepository) LockSeat(ctx context.Context, scheduleID, seatID string) error {
	key := fmt.Sprintf("seat_lock:%s:%s", scheduleID, seatID)
	return r.client.SetNX(ctx, key, "locked", r.ttl).Err()
}

func (r *SeatLockRepository) UnlockSeat(ctx context.Context, scheduleID, seatID string) error {
	key := fmt.Sprintf("seat_lock:%s:%s", scheduleID, seatID)
	return r.client.Del(ctx, key).Err()
}

func (r *SeatLockRepository) IsLocked(ctx context.Context, scheduleID, seatID string) (bool, error) {
	key := fmt.Sprintf("seat_lock:%s:%s", scheduleID, seatID)
	exists, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("error checking key: %s", err)
	}
	return exists > 0, nil
}
