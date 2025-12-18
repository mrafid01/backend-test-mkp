package db

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/mrafid01/backend-test-mkp/internal/config"
	"github.com/redis/go-redis/v9"
)

func NewRedis(cfg *config.Config) *redis.Client {
	redisClient := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Fatalf("Redis gagal connect: %v", err)
	}

	log.Println("Redis berhasil connect")
	return redisClient
}
