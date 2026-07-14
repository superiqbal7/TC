package service

import (
	"context"
	"errors"
	"testing"

	"tradieconnect/backend/internal/modules/availability/model"
	"tradieconnect/backend/internal/modules/availability/repository"
)

type fakeFeatureFlags struct {
	enabled bool
	err     error
}

func (f fakeFeatureFlags) IsEnabled(_ context.Context, _ string) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	return f.enabled, nil
}

type fakeRepository struct {
	categorySignals []model.CategorySignal
	suburbSignals   []model.SuburbSignal
	resolved        model.CategoryRef
	snapshot        model.SnapshotSignal
	err             error
}

func (f fakeRepository) ResolveCategory(_ context.Context, _ string) (model.CategoryRef, error) {
	if f.err != nil {
		return model.CategoryRef{}, f.err
	}
	return f.resolved, nil
}

func (f fakeRepository) ListCategorySignals(_ context.Context, _ model.Filter) ([]model.CategorySignal, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.categorySignals, nil
}

func (f fakeRepository) ListSuburbSignals(_ context.Context, _ model.Filter) ([]model.SuburbSignal, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.suburbSignals, nil
}

func (f fakeRepository) GetCategoryLocationSignal(_ context.Context, _ int64, _, _ string) (model.SnapshotSignal, error) {
	if f.err != nil {
		return model.SnapshotSignal{}, f.err
	}
	return f.snapshot, nil
}

func TestComputeMetrics_Levels(t *testing.T) {
	high := computeMetrics(18, 12, 9, 22, 14)
	if high.Level != "high" {
		t.Fatalf("expected high level, got %q", high.Level)
	}
	if high.Score <= 70 {
		t.Fatalf("expected high score > 70, got %d", high.Score)
	}

	medium := computeMetrics(5, 4, 2, 8, 4)
	if medium.Level != "medium" {
		t.Fatalf("expected medium level, got %q", medium.Level)
	}
	if medium.Score < 40 || medium.Score > 70 {
		t.Fatalf("expected medium score range 40-70, got %d", medium.Score)
	}

	low := computeMetrics(0, 0, 0, 0, 0)
	if low.Level != "low" {
		t.Fatalf("expected low level, got %q", low.Level)
	}
	if low.Score >= 40 {
		t.Fatalf("expected low score below 40, got %d", low.Score)
	}
}

func TestListCategories_DisabledByFeatureFlag(t *testing.T) {
	svc := New(
		fakeRepository{
			categorySignals: []model.CategorySignal{{
				CategoryID:    1,
				CategoryName:  "Plumbing",
				CategorySlug:  "plumbing",
				ActiveTradies: 4,
			}},
		},
		fakeFeatureFlags{enabled: false},
	)

	result, err := svc.ListCategories(context.Background(), model.Filter{
		Suburb:   "Wollongong",
		Postcode: "2500",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Enabled {
		t.Fatalf("expected disabled response")
	}
	if len(result.Items) != 0 {
		t.Fatalf("expected no items when disabled, got %d", len(result.Items))
	}
}

func TestGetSnapshot_Validation(t *testing.T) {
	svc := New(fakeRepository{}, fakeFeatureFlags{enabled: true})

	_, err := svc.GetSnapshot(context.Background(), "", "", "")
	if err == nil {
		t.Fatal("expected validation error")
	}

	var validationErr ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("expected validation error type, got %T", err)
	}
	if len(validationErr.Items) == 0 {
		t.Fatal("expected validation items")
	}
}

func TestGetSnapshot_CategoryNotFound(t *testing.T) {
	svc := New(
		fakeRepository{err: repository.ErrCategoryNotFound},
		fakeFeatureFlags{enabled: true},
	)

	_, err := svc.GetSnapshot(context.Background(), "unknown", "Wollongong", "2500")
	if !errors.Is(err, ErrCategoryNotFound) {
		t.Fatalf("expected ErrCategoryNotFound, got %v", err)
	}
}
