package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/mrafid01/backend-test-mkp/internal/domain"
	"gorm.io/gorm"
)

type UserRepository interface {
	CreateUser(ctx context.Context, u domain.User) error
	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) CreateUser(
	ctx context.Context,
	u domain.User,
) error {

	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}

	if u.Role == "" {
		u.Role = "USER"
	}

	return r.db.WithContext(ctx).Create(&u).Error
}

func (r *userRepository) GetUserByEmail(
	ctx context.Context,
	email string,
) (domain.User, error) {

	var user domain.User

	err := r.db.WithContext(ctx).
		Where("email = ?", email).
		First(&user).
		Error

	return user, err
}
