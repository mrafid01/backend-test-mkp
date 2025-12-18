package db

import (
	"fmt"
	"log"

	"github.com/mrafid01/backend-test-mkp/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewDBPostgres(cfg *config.Config) *gorm.DB {
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database")
	}
	fmt.Println("DB Berhasil Konek")

	return db
}
