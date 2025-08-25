package service

import (
	"context"

	"github.com/reynaldipane/loan-app/internal/common"
	"github.com/reynaldipane/loan-app/internal/model"
	"github.com/reynaldipane/loan-app/internal/repository"
)

type UserService struct {
	userRepository repository.UserRepository
}

func NewUserService(userRepository repository.UserRepository) *UserService {
	return &UserService{
		userRepository: userRepository,
	}
}

type CreateUserRequest struct {
	Name  string
	Email string
}

func (s *UserService) CreateUser(ctx context.Context, req *CreateUserRequest) (*model.User, *common.AppError) {
	user := &model.User{
		Name:  req.Name,
		Email: req.Email,
	}

	err := s.userRepository.Create(ctx, user)
	if err != nil {
		return nil, common.NewError(common.ErrInternalServerError, err)
	}

	return user, nil
}
