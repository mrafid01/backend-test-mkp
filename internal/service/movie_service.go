package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/mrafid01/backend-test-mkp/internal/domain"
	"github.com/mrafid01/backend-test-mkp/internal/repository/postgres"
)

type MovieService interface {
	GetByCinema(ctx context.Context, cinemaID uuid.UUID) ([]domain.Movie, error)
}

type movieService struct {
	repo postgres.MovieRepository
}

func NewMovieService(repo postgres.MovieRepository) MovieService {
	return &movieService{repo: repo}
}

func (s *movieService) GetByCinema(ctx context.Context, cinemaID uuid.UUID) ([]domain.Movie, error) {
	return s.repo.GetByCinemaID(ctx, cinemaID)
}
