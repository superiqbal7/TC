package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"tradieconnect/backend/internal/modules/featureflags/dto"
	"tradieconnect/backend/internal/modules/featureflags/model"
	"tradieconnect/backend/internal/modules/featureflags/repository"
)

type stubRepository struct {
	listResult      []model.FeatureFlag
	listErr         error
	stateByKey      map[string]bool
	stateErrByKey   map[string]error
	updatedByKey    map[string]model.FeatureFlag
	updatedErrByKey map[string]error
}

func (s *stubRepository) List(context.Context) ([]model.FeatureFlag, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}
	return s.listResult, nil
}

func (s *stubRepository) GetEnabledState(_ context.Context, key string) (bool, error) {
	if err := s.stateErrByKey[key]; err != nil {
		return false, err
	}
	value, ok := s.stateByKey[key]
	if !ok {
		return false, repository.ErrFeatureFlagNotFound
	}
	return value, nil
}

func (s *stubRepository) UpdateByKey(_ context.Context, _ int64, key string, _ bool, _ *string) (model.FeatureFlag, error) {
	if err := s.updatedErrByKey[key]; err != nil {
		return model.FeatureFlag{}, err
	}
	value, ok := s.updatedByKey[key]
	if !ok {
		return model.FeatureFlag{}, repository.ErrFeatureFlagNotFound
	}
	return value, nil
}

func TestIsEnabled(t *testing.T) {
	t.Parallel()

	repo := &stubRepository{stateByKey: map[string]bool{"ai_job_planner": true}}
	svc := New(repo)

	enabled, err := svc.IsEnabled(context.Background(), "ai_job_planner")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !enabled {
		t.Fatal("expected flag to be enabled")
	}
}

func TestIsEnabledNotFoundDefaultsToDisabled(t *testing.T) {
	t.Parallel()

	repo := &stubRepository{stateByKey: map[string]bool{}}
	svc := New(repo)

	enabled, err := svc.IsEnabled(context.Background(), "missing_flag")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if enabled {
		t.Fatal("expected missing flag to default disabled")
	}
}

func TestUpdateByKeyInvalidConfig(t *testing.T) {
	t.Parallel()

	repo := &stubRepository{}
	svc := New(repo)

	invalid := json.RawMessage("{invalid")
	_, err := svc.UpdateByKey(context.Background(), 1, "ai_job_planner", dto.UpdateFeatureFlagRequest{
		IsEnabled:  true,
		ConfigJSON: &invalid,
	})
	if err == nil {
		t.Fatal("expected validation error")
	}

	var validationErr ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("expected ValidationError, got %T", err)
	}
}

func TestListMapsResponses(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	repo := &stubRepository{
		listResult: []model.FeatureFlag{{
			Key:         "demo_dashboards",
			Name:        "Demo Dashboards",
			Description: "Read-only previews",
			IsEnabled:   true,
			Scope:       "global",
			ConfigJSON:  []byte(`{"mode":"full"}`),
			CreatedAt:   now,
			UpdatedAt:   now,
		}},
	}
	svc := New(repo)

	result, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(result.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(result.Items))
	}
	if result.Items[0].Key != "demo_dashboards" {
		t.Fatalf("unexpected key: %s", result.Items[0].Key)
	}
}
