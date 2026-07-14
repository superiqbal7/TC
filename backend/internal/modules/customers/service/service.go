package service

import (
	"context"
	"errors"
	"fmt"

	"tradieconnect/backend/internal/common/sanitize"
	"tradieconnect/backend/internal/modules/customers/dto"
	"tradieconnect/backend/internal/modules/customers/model"
	"tradieconnect/backend/internal/modules/customers/repository"
)

const timestampLayout = "2006-01-02T15:04:05Z07:00"

// Repository defines persistence operations required by customer profile service.
type Repository interface {
	CreateProfile(ctx context.Context, userID int64, input dto.UpsertProfileRequest) (model.CustomerProfile, error)
	UpdateProfile(ctx context.Context, profileID string, userID int64, input dto.UpsertProfileRequest) (model.CustomerProfile, error)
	GetByUserID(ctx context.Context, userID int64) (model.CustomerProfile, error)
}

// Service contains customer profile business logic.
type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateProfile(ctx context.Context, userID int64, input dto.UpsertProfileRequest) (dto.CustomerProfileResponse, error) {
	normalized, err := normalizeAndValidate(input)
	if err != nil {
		return dto.CustomerProfileResponse{}, err
	}

	profile, err := s.repo.CreateProfile(ctx, userID, normalized)
	if err != nil {
		if errors.Is(err, repository.ErrCustomerProfileConflict) {
			return dto.CustomerProfileResponse{}, ErrCustomerProfileConflict
		}
		return dto.CustomerProfileResponse{}, fmt.Errorf("create customer profile: %w", err)
	}

	return toProfileResponse(profile), nil
}

func (s *Service) UpdateProfile(ctx context.Context, userID int64, input dto.UpsertProfileRequest) (dto.CustomerProfileResponse, error) {
	normalized, err := normalizeAndValidate(input)
	if err != nil {
		return dto.CustomerProfileResponse{}, err
	}

	existing, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrCustomerProfileNotFound) {
			return dto.CustomerProfileResponse{}, ErrCustomerProfileNotFound
		}
		return dto.CustomerProfileResponse{}, fmt.Errorf("get customer profile for update: %w", err)
	}

	profile, err := s.repo.UpdateProfile(ctx, existing.ID, userID, normalized)
	if err != nil {
		if errors.Is(err, repository.ErrCustomerProfileNotFound) {
			return dto.CustomerProfileResponse{}, ErrCustomerProfileNotFound
		}
		if errors.Is(err, repository.ErrCustomerProfileConflict) {
			return dto.CustomerProfileResponse{}, ErrCustomerProfileConflict
		}
		return dto.CustomerProfileResponse{}, fmt.Errorf("update customer profile: %w", err)
	}

	return toProfileResponse(profile), nil
}

func (s *Service) GetMyProfile(ctx context.Context, userID int64) (dto.CustomerProfileResponse, error) {
	profile, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrCustomerProfileNotFound) {
			return dto.CustomerProfileResponse{}, ErrCustomerProfileNotFound
		}
		return dto.CustomerProfileResponse{}, fmt.Errorf("get my customer profile: %w", err)
	}

	return toProfileResponse(profile), nil
}

func normalizeAndValidate(input dto.UpsertProfileRequest) (dto.UpsertProfileRequest, error) {
	normalized := dto.UpsertProfileRequest{
		FirstName: sanitize.PlainText(input.FirstName),
		LastName:  sanitize.PlainText(input.LastName),
		Phone:     sanitize.PlainText(input.Phone),
		Suburb:    sanitize.PlainText(input.Suburb),
		Postcode:  sanitize.PlainText(input.Postcode),
	}

	if err := validateUpsertRequest(normalized); err != nil {
		return dto.UpsertProfileRequest{}, err
	}

	return normalized, nil
}

func toProfileResponse(profile model.CustomerProfile) dto.CustomerProfileResponse {
	return dto.CustomerProfileResponse{
		ID:        profile.ID,
		UserID:    profile.UserID,
		FirstName: profile.FirstName,
		LastName:  profile.LastName,
		Phone:     profile.Phone,
		Suburb:    profile.Suburb,
		Postcode:  profile.Postcode,
		CreatedAt: profile.CreatedAt.UTC().Format(timestampLayout),
		UpdatedAt: profile.UpdatedAt.UTC().Format(timestampLayout),
	}
}
