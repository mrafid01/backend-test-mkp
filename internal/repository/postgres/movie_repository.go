package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/mrafid01/backend-test-mkp/internal/domain"
	"gorm.io/gorm"
)

type MovieRepository interface {
	GetByCinemaID(ctx context.Context, cinemaID uuid.UUID) ([]domain.Movie, error)
}

type movieRepository struct {
	db *gorm.DB
}

func NewMovieRepository(db *gorm.DB) MovieRepository {
	return &movieRepository{db: db}
}

func (r *movieRepository) GetByCinemaID(ctx context.Context, cinemaID uuid.UUID) ([]domain.Movie, error) {
	var movies []domain.Movie

	err := r.db.WithContext(ctx).
		Table("movies").
		Select("DISTINCT ON (movies.id) movies.*").
		Joins("JOIN schedules ON schedules.movie_id = movies.id").
		Joins("JOIN studios ON studios.id = schedules.studio_id").
		Where("studios.cinema_id = ?", cinemaID).
		Order("movies.id, movies.title ASC").
		Find(&movies).
		Error

	return movies, err
}
