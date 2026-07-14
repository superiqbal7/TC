package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"tradieconnect/backend/internal/modules/maintenance/dto"
	"tradieconnect/backend/internal/modules/maintenance/model"
)

type fakeFeatureChecker struct {
	enabled bool
	err     error
}

func (f fakeFeatureChecker) IsEnabled(_ context.Context, _ string) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	return f.enabled, nil
}

type fakeRepository struct {
}

func (fakeRepository) CreateProperty(context.Context, int64, dto.CreatePropertyRequest) (model.PropertyProfile, error) {
	return model.PropertyProfile{}, nil
}
func (fakeRepository) ListPropertiesByUser(context.Context, int64) ([]model.PropertyProfile, error) {
	return []model.PropertyProfile{}, nil
}
func (fakeRepository) GetPropertyByIDForUser(context.Context, string, int64) (model.PropertyProfile, error) {
	return model.PropertyProfile{}, nil
}
func (fakeRepository) ListTasksByProperty(context.Context, string) ([]model.MaintenanceTask, error) {
	return []model.MaintenanceTask{}, nil
}
func (fakeRepository) UpsertTask(context.Context, model.UpsertMaintenanceTask) (model.MaintenanceTask, error) {
	return model.MaintenanceTask{}, nil
}
func (fakeRepository) GetTaskByIDForUser(context.Context, string, int64) (model.MaintenanceTask, error) {
	return model.MaintenanceTask{}, nil
}
func (fakeRepository) CompleteTask(context.Context, string, time.Time, time.Time) (model.MaintenanceTask, error) {
	return model.MaintenanceTask{}, nil
}

func TestFeatureDisabledBlocksEndpoints(t *testing.T) {
	svc := New(fakeRepository{}, fakeFeatureChecker{enabled: false})
	_, err := svc.ListProperties(context.Background(), 1)
	if !errors.Is(err, ErrPlannerDisabled) {
		t.Fatalf("expected ErrPlannerDisabled, got %v", err)
	}
}

func TestBuildMaintenanceRules_AgeAndCoastalEnhancements(t *testing.T) {
	yearBuilt := time.Now().UTC().Year() - 30
	property := model.PropertyProfile{
		PropertyType: "house",
		YearBuilt:    &yearBuilt,
		Location:     "Wollongong NSW 2500",
	}

	rules := buildMaintenanceRules(property, time.Now().UTC())
	hasPlumbing := false
	hasCorrosion := false
	for _, rule := range rules {
		if rule.TaskType == "plumbing_inspection" {
			hasPlumbing = true
		}
		if rule.TaskType == "corrosion_inspection" {
			hasCorrosion = true
		}
	}

	if !hasPlumbing {
		t.Fatal("expected plumbing_inspection enhancement for older property")
	}
	if !hasCorrosion {
		t.Fatal("expected corrosion_inspection enhancement for coastal location")
	}
}

func TestTaskStatus(t *testing.T) {
	now := time.Now().UTC()
	overdue := taskStatus(model.MaintenanceTask{NextDueAt: now.Add(-time.Hour)}, now)
	if overdue != "overdue" {
		t.Fatalf("expected overdue, got %q", overdue)
	}

	completedAt := now.Add(-24 * time.Hour)
	completed := taskStatus(model.MaintenanceTask{
		LastCompletedAt: &completedAt,
		NextDueAt:       now.Add(24 * time.Hour),
	}, now)
	if completed != "completed" {
		t.Fatalf("expected completed, got %q", completed)
	}

	upcoming := taskStatus(model.MaintenanceTask{NextDueAt: now.Add(24 * time.Hour)}, now)
	if upcoming != "upcoming" {
		t.Fatalf("expected upcoming, got %q", upcoming)
	}
}
