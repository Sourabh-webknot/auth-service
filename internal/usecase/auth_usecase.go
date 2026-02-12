package usecase

import (
	"auth-service/internal/domain"
	"auth-service/internal/repository"
	"auth-service/pkg/token"
	"context"
	"database/sql"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 12

type authUsecase struct {
	userRepository repository.UserRepository
	tokenProvider  *token.Provider
}

func NewAuthUsecase(userRepository repository.UserRepository, tokenProvider *token.Provider) AuthUsecase {
	return &authUsecase{userRepository: userRepository, tokenProvider: tokenProvider}
}

func (a *authUsecase) CreateUser(ctx context.Context, user domain.User) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcryptCost)
	if err != nil {
		return err
	}
	user.Password = string(hashed)
	err = a.userRepository.CreateUser(ctx, user)
	if errors.Is(err, repository.ErrDuplicateEmailOrUsername) {
		return ErrDuplicateEmailOrUsername
	}
	return err
}

func (a *authUsecase) Login(ctx context.Context, email, password string) (token.TokenPair, error) {
	user, err := a.userRepository.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return token.TokenPair{}, ErrInvalidCredentials
		}
		return token.TokenPair{}, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return token.TokenPair{}, ErrInvalidCredentials
	}
	return a.tokenProvider.GeneratePair(user.ID, user.Email)
}

func (a *authUsecase) Refresh(ctx context.Context, refreshToken string) (token.TokenPair, error) {
	userID, err := a.tokenProvider.ValidateRefreshToken(refreshToken)
	if err != nil {
		if errors.Is(err, token.ErrExpiredToken) {
			return token.TokenPair{}, ErrExpiredToken
		}
		return token.TokenPair{}, ErrInvalidToken
	}
	user, err := a.userRepository.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return token.TokenPair{}, ErrInvalidToken
		}
		return token.TokenPair{}, err
	}
	return a.tokenProvider.GeneratePair(user.ID, user.Email)
}
