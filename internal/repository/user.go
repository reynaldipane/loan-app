package repository

import (
	"context"

	"github.com/reynaldipane/loan-app/internal/model"

	"gorm.io/gorm"
)

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	GetByID(ctx context.Context, userID string) (*model.User, error)
}

type DBUserRepository struct {
	dbConnector *gorm.DB
}

func NewUserRepository(dbConnector *gorm.DB) UserRepository {
	return &DBUserRepository{
		dbConnector: dbConnector,
	}
}

func (u *DBUserRepository) Create(ctx context.Context, user *model.User) error {
	return u.dbConnector.Create(user).Error
}

func (u *DBUserRepository) GetByID(ctx context.Context, userID string) (*model.User, error) {
	var user *model.User
	if err := u.dbConnector.Where("user_id = ?", userID).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}

	return user, nil
}
