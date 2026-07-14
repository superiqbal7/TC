package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"tradieconnect/backend/internal/modules/featureflags/dto"
	"tradieconnect/backend/internal/modules/featureflags/model"
	"tradieconnect/backend/internal/modules/featureflags/repository"
)

const timestampLayout = "2006-01-02T15:04:05Z07:00"

// Repository defines persistence requirements for feature-flag workflows.
type Repository interface {
	List(ctx context.Context) ([]model.FeatureFlag, error)
	GetEnabledState(ctx context.Context, key string) (bool, error)
	UpdateByKey(ctx context.Context, adminUserID int64, key string, isEnabled bool, configJSON *string) (model.FeatureFlag, error)
}

// Service owns feature-flag business logic and policy checks.
type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context) (dto.ListFeatureFlagsResponse, error) {
	flags, err := s.repo.List(ctx)
	if err != nil {
		return dto.ListFeatureFlagsResponse{}, fmt.Errorf("list feature flags: %w", err)
	}

	items := make([]dto.FeatureFlagResponse, 0, len(flags))
	for _, flag := range flags {
		items = append(items, toResponse(flag))
	}

	return dto.ListFeatureFlagsResponse{Items: items}, nil
}

// IsEnabled is the centralized check used by other modules to gate optional capabilities.
func (s *Service) IsEnabled(ctx context.Context, key string) (bool, error) {
	normalized := strings.TrimSpace(key)
	if normalized == "" {
		return false, ValidationError{Items: []FieldError{{
			Field:   "key",
			Message: "key is required",
		}}}
	}

	isEnabled, err := s.repo.GetEnabledState(ctx, normalized)
	if err != nil {
		if errors.Is(err, repository.ErrFeatureFlagNotFound) {
			// Missing keys are treated as disabled to keep optional features fail-safe.
			return false, nil
		}
		return false, fmt.Errorf("check feature flag: %w", err)
	}

	return isEnabled, nil
}

func (s *Service) UpdateByKey(
	ctx context.Context,
	adminUserID int64,
	key string,
	input dto.UpdateFeatureFlagRequest,
) (dto.FeatureFlagResponse, error) {
	if adminUserID <= 0 {
		return dto.FeatureFlagResponse{}, ValidationError{Items: []FieldError{{
			Field:   "admin_user_id",
			Message: "admin user id must be a positive integer",
		}}}
	}

	normalizedKey := strings.TrimSpace(key)
	if normalizedKey == "" {
		return dto.FeatureFlagResponse{}, ValidationError{Items: []FieldError{{
			Field:   "key",
			Message: "key is required",
		}}}
	}

	configJSON, err := normalizeConfigJSON(input.ConfigJSON)
	if err != nil {
		return dto.FeatureFlagResponse{}, err
	}

	updated, err := s.repo.UpdateByKey(ctx, adminUserID, normalizedKey, input.IsEnabled, configJSON)
	if err != nil {
		if errors.Is(err, repository.ErrFeatureFlagNotFound) {
			return dto.FeatureFlagResponse{}, ErrFeatureFlagNotFound
		}
		return dto.FeatureFlagResponse{}, fmt.Errorf("update feature flag: %w", err)
	}

	return toResponse(updated), nil
}

func normalizeConfigJSON(value *json.RawMessage) (*string, error) {
	if value == nil {
		return nil, nil
	}

	trimmed := strings.TrimSpace(string(*value))
	if trimmed == "" {
		empty := "{}"
		return &empty, nil
	}

	var decoded interface{}
	if err := json.Unmarshal([]byte(trimmed), &decoded); err != nil {
		return nil, ValidationError{Items: []FieldError{{
			Field:   "config_json",
			Message: "config_json must be valid JSON",
		}}}
	}

	normalized, err := json.Marshal(decoded)
	if err != nil {
		return nil, ValidationError{Items: []FieldError{{
			Field:   "config_json",
			Message: "config_json could not be normalized",
		}}}
	}

	config := string(normalized)
	return &config, nil
}

func toResponse(flag model.FeatureFlag) dto.FeatureFlagResponse {
	config := json.RawMessage(flag.ConfigJSON)
	if len(config) == 0 {
		config = json.RawMessage("{}")
	}

	return dto.FeatureFlagResponse{
		Key:         flag.Key,
		Name:        flag.Name,
		Description: flag.Description,
		IsEnabled:   flag.IsEnabled,
		Scope:       flag.Scope,
		ConfigJSON:  config,
		CreatedAt:   flag.CreatedAt.UTC().Format(timestampLayout),
		UpdatedAt:   flag.UpdatedAt.UTC().Format(timestampLayout),
	}
}
