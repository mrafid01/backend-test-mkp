package mapper

import (
	"github.com/google/uuid"
	"github.com/mrafid01/backend-test-mkp/internal/domain"
	"github.com/mrafid01/backend-test-mkp/internal/dto"
)

func MovieDomainToResponse(m domain.Movie) dto.MovieResponse {
	return dto.MovieResponse{
		ID:              m.ID.String(),
		Title:           m.Title,
		DurationMinutes: m.DurationMinutes,
	}
}

func CreateMovieRequestToDomain(req dto.CreateMovieRequest) domain.Movie {
	return domain.Movie{
		ID:              uuid.New(),
		Title:           req.Title,
		DurationMinutes: req.DurationMinutes,
	}
}
