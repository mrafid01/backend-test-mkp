package mapper

import (
	"github.com/google/uuid"
	"github.com/mrafid01/backend-test-mkp/internal/domain"
	"github.com/mrafid01/backend-test-mkp/internal/dto"
)

func CreateScheduleRequestToDomain(req dto.CreateScheduleRequest) domain.Schedule {
	return domain.Schedule{
		ID:        uuid.New(),
		MovieID:   uuid.MustParse(req.MovieID),
		StudioID:  uuid.MustParse(req.StudioID),
		StartTime: req.StartTime,
		Price:     req.Price,
	}
}

func ScheduleDomainToResponse(s domain.Schedule) dto.ScheduleResponse {
	return dto.ScheduleResponse{
		ID:        s.ID.String(),
		MovieID:   s.MovieID.String(),
		StudioID:  s.StudioID.String(),
		StartTime: s.StartTime,
		Price:     s.Price,
	}
}
