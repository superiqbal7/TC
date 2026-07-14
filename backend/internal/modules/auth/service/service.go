package service

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"tradieconnect/backend/internal/modules/auth/dto"
	"tradieconnect/backend/internal/modules/auth/model"
	"tradieconnect/backend/internal/modules/auth/repository"
)

const bcryptCost = 12

// Repository defines DB operations required by auth service workflows.
type Repository interface {
	CreateUserWithRole(ctx context.Context, email, passwordHash, role string) (model.UserWithRole, error)
	GetUserByEmail(ctx context.Context, email string) (model.UserWithRole, error)
	GetUserByID(ctx context.Context, userID int64) (model.UserWithRole, error)
}

// Service owns authentication business logic.
type Service struct {
	repo   Repository
	tokens *TokenManager
}

func New(repo Repository, tokens *TokenManager) *Service {
	return &Service{
		repo:   repo,
		tokens: tokens,
	}
}

func (s *Service) Register(ctx context.Context, input dto.RegisterRequest) (dto.AuthResponse, error) {
	if err := validateRegisterRequest(input); err != nil {
		return dto.AuthResponse{}, err
	}

	normalizedEmail := normalizeEmail(input.Email)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcryptCost)
	if err != nil {
		return dto.AuthResponse{}, fmt.Errorf("hash password: %w", err)
	}

	createdUser, err := s.repo.CreateUserWithRole(ctx, normalizedEmail, string(hashedPassword), input.Role)
	if err != nil {
		if errors.Is(err, repository.ErrEmailAlreadyUsed) {
			return dto.AuthResponse{}, ValidationError{Items: []FieldError{{
				Field:   "email",
				Message: "email is already registered",
			}}}
		}
		if errors.Is(err, repository.ErrRoleNotFound) {
			return dto.AuthResponse{}, ValidationError{Items: []FieldError{{
				Field:   "role",
				Message: "unsupported role",
			}}}
		}
		return dto.AuthResponse{}, fmt.Errorf("create user: %w", err)
	}

	return s.buildAuthResponse(createdUser)
}

func (s *Service) Login(ctx context.Context, input dto.LoginRequest) (dto.AuthResponse, error) {
	if err := validateLoginRequest(input); err != nil {
		return dto.AuthResponse{}, err
	}

	normalizedEmail := normalizeEmail(input.Email)
	user, err := s.repo.GetUserByEmail(ctx, normalizedEmail)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return dto.AuthResponse{}, ErrInvalidCredentials
		}
		return dto.AuthResponse{}, fmt.Errorf("get user by email: %w", err)
	}

	if compareErr := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); compareErr != nil {
		return dto.AuthResponse{}, ErrInvalidCredentials
	}

	return s.buildAuthResponse(user)
}

func (s *Service) Me(ctx context.Context, userID int64) (dto.MeResponse, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return dto.MeResponse{}, ErrUserNotFound
		}
		return dto.MeResponse{}, fmt.Errorf("get user by id: %w", err)
	}

	return dto.MeResponse{
		User: dto.UserResponse{
			ID:    user.ID,
			Email: user.Email,
			Role:  user.Role,
		},
	}, nil
}

func (s *Service) buildAuthResponse(user model.UserWithRole) (dto.AuthResponse, error) {
	token, expiresAt, err := s.tokens.GenerateToken(user.ID, user.Role)
	if err != nil {
		return dto.AuthResponse{}, fmt.Errorf("generate token: %w", err)
	}

	return dto.AuthResponse{
		Token:     token,
		ExpiresAt: expiresAt.UTC().Format(timeFormatRFC3339),
		User: dto.UserResponse{
			ID:    user.ID,
			Email: user.Email,
			Role:  user.Role,
		},
	}, nil
}

const timeFormatRFC3339 = "2006-01-02T15:04:05Z07:00"
