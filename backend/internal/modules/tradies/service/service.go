package service

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/google/uuid"

	"tradieconnect/backend/internal/common/sanitize"
	"tradieconnect/backend/internal/modules/tradies/dto"
	"tradieconnect/backend/internal/modules/tradies/model"
	"tradieconnect/backend/internal/modules/tradies/repository"
)

const timestampLayout = "2006-01-02T15:04:05Z07:00"

// Repository defines persistence operations required by tradie onboarding service.
type Repository interface {
	CountExistingCategories(ctx context.Context, categoryIDs []int64) (int, error)
	CreateProfile(ctx context.Context, userID int64, input dto.UpsertProfileRequest) (model.TradieProfile, error)
	UpdateProfile(ctx context.Context, profileID string, userID int64, input dto.UpsertProfileRequest) (model.TradieProfile, error)
	GetByUserID(ctx context.Context, userID int64) (model.TradieProfile, error)
	GetByID(ctx context.Context, profileID string) (model.TradieProfile, error)
	List(ctx context.Context, query dto.ListTradiesQuery) ([]model.TradieProfile, int, error)
}

// Service contains tradie onboarding business logic.
type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateProfile(ctx context.Context, userID int64, input dto.UpsertProfileRequest) (dto.TradieProfileResponse, error) {
	normalized, err := s.normalizeAndValidateInput(ctx, input)
	if err != nil {
		return dto.TradieProfileResponse{}, err
	}

	profile, err := s.repo.CreateProfile(ctx, userID, normalized)
	if err != nil {
		if errors.Is(err, repository.ErrTradieProfileConflict) {
			return dto.TradieProfileResponse{}, ErrTradieProfileConflict
		}
		return dto.TradieProfileResponse{}, fmt.Errorf("create tradie profile: %w", err)
	}

	return toProfileResponse(profile), nil
}

func (s *Service) UpdateProfile(ctx context.Context, userID int64, input dto.UpsertProfileRequest) (dto.TradieProfileResponse, error) {
	normalized, err := s.normalizeAndValidateInput(ctx, input)
	if err != nil {
		return dto.TradieProfileResponse{}, err
	}

	existing, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrTradieProfileNotFound) {
			return dto.TradieProfileResponse{}, ErrTradieProfileNotFound
		}
		return dto.TradieProfileResponse{}, fmt.Errorf("get tradie profile for update: %w", err)
	}

	profile, err := s.repo.UpdateProfile(ctx, existing.ID, userID, normalized)
	if err != nil {
		if errors.Is(err, repository.ErrTradieProfileNotFound) {
			return dto.TradieProfileResponse{}, ErrTradieProfileNotFound
		}
		if errors.Is(err, repository.ErrTradieProfileConflict) {
			return dto.TradieProfileResponse{}, ErrTradieProfileConflict
		}
		return dto.TradieProfileResponse{}, fmt.Errorf("update tradie profile: %w", err)
	}

	return toProfileResponse(profile), nil
}

func (s *Service) GetMyProfile(ctx context.Context, userID int64) (dto.TradieProfileResponse, error) {
	profile, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrTradieProfileNotFound) {
			return dto.TradieProfileResponse{}, ErrTradieProfileNotFound
		}
		return dto.TradieProfileResponse{}, fmt.Errorf("get my tradie profile: %w", err)
	}

	return toProfileResponse(profile), nil
}

func (s *Service) GetByID(ctx context.Context, profileID string) (dto.TradieProfileResponse, error) {
	if _, err := uuid.Parse(profileID); err != nil {
		return dto.TradieProfileResponse{}, ValidationError{Items: []FieldError{{
			Field:   "id",
			Message: "id must be a valid UUID",
		}}}
	}

	profile, err := s.repo.GetByID(ctx, profileID)
	if err != nil {
		if errors.Is(err, repository.ErrTradieProfileNotFound) {
			return dto.TradieProfileResponse{}, ErrTradieProfileNotFound
		}
		return dto.TradieProfileResponse{}, fmt.Errorf("get tradie profile by id: %w", err)
	}

	return toProfileResponse(profile), nil
}

func (s *Service) List(ctx context.Context, query dto.ListTradiesQuery) (dto.ListTradiesResponse, error) {
	normalized, err := normalizeListQuery(query)
	if err != nil {
		return dto.ListTradiesResponse{}, err
	}

	items, total, err := s.repo.List(ctx, normalized)
	if err != nil {
		return dto.ListTradiesResponse{}, fmt.Errorf("list tradie profiles: %w", err)
	}

	mapped := make([]dto.TradieProfileResponse, 0, len(items))
	for _, item := range items {
		mapped = append(mapped, toProfileResponse(item))
	}

	return dto.ListTradiesResponse{
		Items:    mapped,
		Page:     normalized.Page,
		PageSize: normalized.PageSize,
		Total:    total,
	}, nil
}

func (s *Service) normalizeAndValidateInput(ctx context.Context, input dto.UpsertProfileRequest) (dto.UpsertProfileRequest, error) {
	normalized := dto.UpsertProfileRequest{
		BusinessName: sanitize.PlainText(input.BusinessName),
		Description:  sanitize.PlainText(input.Description),
		Phone:        sanitize.PlainText(input.Phone),
		Website:      sanitize.PlainText(input.Website),
		CategoryIDs:  dedupeCategoryIDs(input.CategoryIDs),
		ServiceAreas: normalizeServiceAreas(input.ServiceAreas),
	}

	if err := validateUpsertRequest(normalized); err != nil {
		return dto.UpsertProfileRequest{}, err
	}

	categoryCount, err := s.repo.CountExistingCategories(ctx, normalized.CategoryIDs)
	if err != nil {
		return dto.UpsertProfileRequest{}, fmt.Errorf("validate categories: %w", err)
	}
	if categoryCount != len(normalized.CategoryIDs) {
		return dto.UpsertProfileRequest{}, ValidationError{Items: []FieldError{{
			Field:   "category_ids",
			Message: "one or more category ids are invalid",
		}}}
	}

	return normalized, nil
}

func dedupeCategoryIDs(ids []int64) []int64 {
	if len(ids) == 0 {
		return ids
	}

	cloned := append([]int64(nil), ids...)
	sort.Slice(cloned, func(i, j int) bool { return cloned[i] < cloned[j] })

	result := make([]int64, 0, len(cloned))
	var last int64
	for i, id := range cloned {
		if i == 0 || id != last {
			result = append(result, id)
			last = id
		}
	}

	return result
}

func normalizeServiceAreas(areas []dto.ServiceAreaInput) []dto.ServiceAreaInput {
	result := make([]dto.ServiceAreaInput, 0, len(areas))
	for _, area := range areas {
		result = append(result, dto.ServiceAreaInput{
			City:     sanitize.PlainText(area.City),
			Postcode: sanitize.PlainText(area.Postcode),
		})
	}

	return result
}

func toProfileResponse(profile model.TradieProfile) dto.TradieProfileResponse {
	categories := make([]dto.CategoryResponse, 0, len(profile.Categories))
	for _, category := range profile.Categories {
		categories = append(categories, dto.CategoryResponse{
			ID:   category.ID,
			Name: category.Name,
			Slug: category.Slug,
		})
	}

	serviceAreas := make([]dto.ServiceAreaResponse, 0, len(profile.ServiceAreas))
	for _, area := range profile.ServiceAreas {
		serviceAreas = append(serviceAreas, dto.ServiceAreaResponse{
			ID:       area.ID,
			City:     area.City,
			Postcode: area.Postcode,
		})
	}

	return dto.TradieProfileResponse{
		ID:                 profile.ID,
		UserID:             profile.UserID,
		BusinessName:       profile.BusinessName,
		Description:        profile.Description,
		Phone:              profile.Phone,
		Website:            profile.Website,
		VerificationStatus: profile.VerificationStatus,
		IsFeatured:         profile.IsFeatured,
		Rating:             profile.Rating,
		ReviewCount:        profile.ReviewCount,
		Categories:         categories,
		ServiceAreas:       serviceAreas,
		CreatedAt:          profile.CreatedAt.UTC().Format(timestampLayout),
		UpdatedAt:          profile.UpdatedAt.UTC().Format(timestampLayout),
	}
}
