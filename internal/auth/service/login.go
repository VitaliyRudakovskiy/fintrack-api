package service

import (
	"context"
	"errors"
	"fintrack-api/internal/auth"
	"fintrack-api/internal/profile"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func (s *AuthService) Login(ctx context.Context, login, password string) (auth.LoginResult, error) {
	if login == "" || password == "" {
		return auth.LoginResult{}, auth.ErrCredentialsRequired
	}

	user, err := s.profiles.GetByLogin(ctx, login)
	if errors.Is(err, profile.ErrNotFound) || errors.Is(err, profile.ErrInvalidLogin) {
		return auth.LoginResult{}, auth.ErrInvalidCredentials
	}
	if err != nil {
		return auth.LoginResult{}, fmt.Errorf("get by login: %w", err)
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return auth.LoginResult{}, auth.ErrInvalidCredentials
	}
	if err != nil {
		return auth.LoginResult{}, fmt.Errorf("compare password: %w", err)
	}

	token, err := generateToken()
	if err != nil {
		return auth.LoginResult{}, err
	}

	now := s.now()
	expAt := now.AddDate(1, 0, 0)
	_, err = s.repo.Create(ctx, user.ID, hashToken(token), expAt, now)
	if err != nil {
		return auth.LoginResult{}, fmt.Errorf("create token: %w", err)
	}

	return auth.LoginResult{
		Token:   token,
		Profile: user,
	}, nil
}
