package usecase

import (
	"auth-service/internal/domain"
	"auth-service/pkg/token"
	"context"
	"errors"
)

var (
	ErrInvalidCredentials       = errors.New("invalid email or password")
	ErrExpiredToken             = errors.New("refresh token expired")
	ErrInvalidToken             = errors.New("invalid refresh token")
	ErrDuplicateEmailOrUsername = errors.New("email or username already exists")
)

type AuthUsecase interface {
	CreateUser(ctx context.Context, user domain.User) error
	Login(ctx context.Context, email, password string) (token.TokenPair, error)
	Refresh(ctx context.Context, refreshToken string) (token.TokenPair, error)
}
