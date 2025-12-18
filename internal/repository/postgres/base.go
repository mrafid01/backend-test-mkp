package postgres

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mrafid01/backend-test-mkp/internal/repository/postgres/sqlc"
)

type Repository struct {
	DB      *pgxpool.Pool
	Queries *sqlc.Queries
}

func New(db *pgxpool.Pool) *Repository {
	return &Repository{
		DB:      db,
		Queries: sqlc.New(db),
	}
}
