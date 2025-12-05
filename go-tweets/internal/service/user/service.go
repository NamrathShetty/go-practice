package user

import (
	"context"
	"go-tweets/internal/config"
	"go-tweets/internal/repository/user"
	"go-tweets/internal/dto"
)

type UserService interface {
	Register(ctx context.Context, req *dto.RegisterRequest) (int64, int, error)	
	Login(ctx context.Context, req *dto.LoginRequest) (string, string, int, error)
	RefreshToken(ctx context.Context, req *dto.RefreshTokenRequest, userID int64) (string, string, int, error) 
}

type userService struct {
	cfg *config.Config
	userRepo user.UserRepository
}

func NewService(cfg *config.Config, userRepo user.UserRepository) *userService {
	return &userService {
		cfg: cfg,
		userRepo: userRepo,
	}
}
