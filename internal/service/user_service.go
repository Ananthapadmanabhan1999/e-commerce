package service

import (
	"context"

	"e-commerce/internal/model"
	"e-commerce/internal/repository"
)

type UserService interface {
	List(ctx context.Context) ([]model.User, error)
}

type userService struct {
	users repository.UserRepository
}

func NewUserService(users repository.UserRepository) UserService {
	return &userService{users: users}
}

func (s *userService) List(ctx context.Context) ([]model.User, error) {
	return s.users.List(ctx)
}
