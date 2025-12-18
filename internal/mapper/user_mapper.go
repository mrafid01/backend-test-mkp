package mapper

import (
	"time"

	"github.com/google/uuid"
	"github.com/mrafid01/backend-test-mkp/internal/domain"
	"github.com/mrafid01/backend-test-mkp/internal/dto"
)

func RegisterRequestToDomain(req dto.RegisterRequest, hashedPassword string) domain.User {
	return domain.User{
		ID:           uuid.New(),
		Email:        req.Email,
		PasswordHash: hashedPassword,
		Role:         "USER",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
}
