package db

import (
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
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
		log.Fatal("DB gagal connect")
	}
	log.Println("DB berhasil connect")

	return db
}

func RunMigration(cfg *config.Config) {
	// wd, err := os.Getwd()
	// if err != nil {
	// 	log.Fatalf("failed get working dir: %v", err)
	// }

	// migrationPath := fmt.Sprintf("file://%s/db/migration", wd)
	// log.Println(migrationPath)

	databaseURL := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)
	m, err := migrate.New(
		"file://db/migration",
		// migrationPath,
		databaseURL,
	)
	if err != nil {
		log.Fatalf("migration init failed: %v", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("migration up failed: %v", err)
	}

	log.Println("database migration completed")
}
