package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/mrafid01/backend-test-mkp/db"
	"github.com/mrafid01/backend-test-mkp/internal/config"
	"github.com/mrafid01/backend-test-mkp/internal/router"
)

func main() {
	cfg := config.Load()
	dbPostgres := db.NewDBPostgres(cfg)
	redisClient := db.NewRedis(cfg)

	if cfg.AppEnv == "development" {
		db.RunMigration(cfg)
		db.RunSeeder(dbPostgres)
	} else if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := router.Setup(dbPostgres, redisClient, cfg)

	log.Fatal(r.Run(":" + cfg.AppPort))
}
