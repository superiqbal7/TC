package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"tradieconnect/backend/internal/modules/categories/dto"
	"tradieconnect/backend/internal/modules/categories/model"
	"tradieconnect/backend/internal/modules/categories/repository"
	"tradieconnect/backend/internal/modules/categories/service"
)

type mockRepo struct {
	createFn    func(ctx context.Context, name, slug, description string) (model.Category, error)
	updateFn    func(ctx context.Context, id int64, name, slug, description string) (model.Category, error)
	deleteFn    func(ctx context.Context, id int64) error
	getByIDFn   func(ctx context.Context, id int64) (model.Category, error)
	getBySlugFn func(ctx context.Context, slug string) (model.Category, error)
	listFn      func(ctx context.Context, page, pageSize int) ([]model.Category, int, error)
}

func (m mockRepo) Create(ctx context.Context, name, slug, description string) (model.Category, error) {
	return m.createFn(ctx, name, slug, description)
}

func (m mockRepo) Update(ctx context.Context, id int64, name, slug, description string) (model.Category, error) {
	return m.updateFn(ctx, id, name, slug, description)
}

func (m mockRepo) Delete(ctx context.Context, id int64) error {
	return m.deleteFn(ctx, id)
}

func (m mockRepo) GetByID(ctx context.Context, id int64) (model.Category, error) {
	return m.getByIDFn(ctx, id)
}

func (m mockRepo) GetBySlug(ctx context.Context, slug string) (model.Category, error) {
	return m.getBySlugFn(ctx, slug)
}

func (m mockRepo) List(ctx context.Context, page, pageSize int) ([]model.Category, int, error) {
	return m.listFn(ctx, page, pageSize)
}

func TestCreateGeneratesSlug(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	svc := service.New(mockRepo{
		createFn: func(_ context.Context, name, slug, description string) (model.Category, error) {
			if name != "Roof Repair" {
				t.Fatalf("unexpected name: %s", name)
			}
			if slug != "roof-repair" {
				t.Fatalf("expected slug roof-repair, got %s", slug)
			}
			if description != "Fix roof leaks" {
				t.Fatalf("unexpected description: %s", description)
			}
			return model.Category{ID: 10, Name: name, Slug: slug, Description: description, CreatedAt: now, UpdatedAt: now}, nil
		},
		updateFn: func(_ context.Context, _ int64, _, _, _ string) (model.Category, error) {
			return model.Category{}, errors.New("unused")
		},
		deleteFn: func(_ context.Context, _ int64) error { return errors.New("unused") },
		getByIDFn: func(_ context.Context, _ int64) (model.Category, error) {
			return model.Category{}, errors.New("unused")
		},
		getBySlugFn: func(_ context.Context, _ string) (model.Category, error) {
			return model.Category{}, errors.New("unused")
		},
		listFn: func(_ context.Context, _, _ int) ([]model.Category, int, error) {
			return nil, 0, errors.New("unused")
		},
	})

	result, err := svc.Create(context.Background(), dto.CreateCategoryRequest{
		Name:        "Roof Repair",
		Description: "Fix roof leaks",
	})
	if err != nil {
		t.Fatalf("create returned error: %v", err)
	}

	if result.Slug != "roof-repair" {
		t.Fatalf("expected slug roof-repair, got %s", result.Slug)
	}
}

func TestCreateValidation(t *testing.T) {
	t.Parallel()

	svc := service.New(mockRepo{
		createFn: func(_ context.Context, _, _, _ string) (model.Category, error) {
			return model.Category{}, nil
		},
		updateFn: func(_ context.Context, _ int64, _, _, _ string) (model.Category, error) {
			return model.Category{}, nil
		},
		deleteFn: func(_ context.Context, _ int64) error { return nil },
		getByIDFn: func(_ context.Context, _ int64) (model.Category, error) {
			return model.Category{}, nil
		},
		getBySlugFn: func(_ context.Context, _ string) (model.Category, error) {
			return model.Category{}, nil
		},
		listFn: func(_ context.Context, _, _ int) ([]model.Category, int, error) {
			return nil, 0, nil
		},
	})

	_, err := svc.Create(context.Background(), dto.CreateCategoryRequest{Name: "   "})
	var validationErr service.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestUpdateNotFound(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	svc := service.New(mockRepo{
		createFn: func(_ context.Context, _, _, _ string) (model.Category, error) {
			return model.Category{}, nil
		},
		updateFn: func(_ context.Context, _ int64, _, _, _ string) (model.Category, error) {
			return model.Category{}, repository.ErrCategoryNotFound
		},
		deleteFn: func(_ context.Context, _ int64) error { return nil },
		getByIDFn: func(_ context.Context, _ int64) (model.Category, error) {
			return model.Category{ID: 1, Name: "A", Slug: "a", CreatedAt: now, UpdatedAt: now}, nil
		},
		getBySlugFn: func(_ context.Context, _ string) (model.Category, error) {
			return model.Category{}, nil
		},
		listFn: func(_ context.Context, _, _ int) ([]model.Category, int, error) {
			return nil, 0, nil
		},
	})

	_, err := svc.Update(context.Background(), 22, dto.UpdateCategoryRequest{Name: "Electrical"})
	if !errors.Is(err, service.ErrCategoryNotFound) {
		t.Fatalf("expected ErrCategoryNotFound, got %v", err)
	}
}
