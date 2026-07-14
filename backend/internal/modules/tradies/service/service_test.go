package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"tradieconnect/backend/internal/modules/tradies/dto"
	"tradieconnect/backend/internal/modules/tradies/model"
	"tradieconnect/backend/internal/modules/tradies/repository"
	"tradieconnect/backend/internal/modules/tradies/service"
)

type mockRepo struct {
	countExistingCategoriesFn func(ctx context.Context, categoryIDs []int64) (int, error)
	createProfileFn           func(ctx context.Context, userID int64, input dto.UpsertProfileRequest) (model.TradieProfile, error)
	updateProfileFn           func(ctx context.Context, profileID string, userID int64, input dto.UpsertProfileRequest) (model.TradieProfile, error)
	getByUserIDFn             func(ctx context.Context, userID int64) (model.TradieProfile, error)
	getByIDFn                 func(ctx context.Context, profileID string) (model.TradieProfile, error)
	listFn                    func(ctx context.Context, query dto.ListTradiesQuery) ([]model.TradieProfile, int, error)
}

func (m mockRepo) CountExistingCategories(ctx context.Context, categoryIDs []int64) (int, error) {
	return m.countExistingCategoriesFn(ctx, categoryIDs)
}

func (m mockRepo) CreateProfile(ctx context.Context, userID int64, input dto.UpsertProfileRequest) (model.TradieProfile, error) {
	return m.createProfileFn(ctx, userID, input)
}

func (m mockRepo) UpdateProfile(ctx context.Context, profileID string, userID int64, input dto.UpsertProfileRequest) (model.TradieProfile, error) {
	return m.updateProfileFn(ctx, profileID, userID, input)
}

func (m mockRepo) GetByUserID(ctx context.Context, userID int64) (model.TradieProfile, error) {
	return m.getByUserIDFn(ctx, userID)
}

func (m mockRepo) GetByID(ctx context.Context, profileID string) (model.TradieProfile, error) {
	return m.getByIDFn(ctx, profileID)
}

func (m mockRepo) List(ctx context.Context, query dto.ListTradiesQuery) ([]model.TradieProfile, int, error) {
	return m.listFn(ctx, query)
}

func TestCreateProfileSuccess(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	svc := service.New(mockRepo{
		countExistingCategoriesFn: func(_ context.Context, categoryIDs []int64) (int, error) {
			if len(categoryIDs) != 2 {
				t.Fatalf("expected 2 category ids, got %d", len(categoryIDs))
			}
			return 2, nil
		},
		createProfileFn: func(_ context.Context, userID int64, input dto.UpsertProfileRequest) (model.TradieProfile, error) {
			if userID != 10 {
				t.Fatalf("unexpected user id %d", userID)
			}
			if input.BusinessName != "Northside Plumbing" {
				t.Fatalf("unexpected business name %s", input.BusinessName)
			}
			return model.TradieProfile{
				ID:           "9f0f7608-c013-45fa-b31c-4de95a2d9f7a",
				UserID:       userID,
				BusinessName: input.BusinessName,
				Description:  input.Description,
				Phone:        input.Phone,
				Website:      input.Website,
				Rating:       0,
				CreatedAt:    now,
				UpdatedAt:    now,
				Categories:   []model.Category{{ID: 1, Name: "Plumbing", Slug: "plumbing"}},
				ServiceAreas: []model.ServiceArea{{ID: 1, City: "Sydney", Postcode: "2000"}},
			}, nil
		},
		updateProfileFn: func(_ context.Context, _ string, _ int64, _ dto.UpsertProfileRequest) (model.TradieProfile, error) {
			return model.TradieProfile{}, errors.New("unused")
		},
		getByUserIDFn: func(_ context.Context, _ int64) (model.TradieProfile, error) {
			return model.TradieProfile{}, errors.New("unused")
		},
		getByIDFn: func(_ context.Context, _ string) (model.TradieProfile, error) {
			return model.TradieProfile{}, errors.New("unused")
		},
		listFn: func(_ context.Context, _ dto.ListTradiesQuery) ([]model.TradieProfile, int, error) {
			return nil, 0, errors.New("unused")
		},
	})

	result, err := svc.CreateProfile(context.Background(), 10, dto.UpsertProfileRequest{
		BusinessName: " Northside Plumbing ",
		Description:  "Emergency plumbing services",
		Phone:        "0400 000 111",
		Website:      "https://example.com",
		CategoryIDs:  []int64{1, 2},
		ServiceAreas: []dto.ServiceAreaInput{{City: "Sydney", Postcode: "2000"}},
	})
	if err != nil {
		t.Fatalf("create profile returned error: %v", err)
	}

	if result.BusinessName != "Northside Plumbing" {
		t.Fatalf("unexpected business name: %s", result.BusinessName)
	}
}

func TestCreateProfileInvalidCategoryIDs(t *testing.T) {
	t.Parallel()

	svc := service.New(mockRepo{
		countExistingCategoriesFn: func(_ context.Context, _ []int64) (int, error) {
			return 1, nil
		},
		createProfileFn: func(_ context.Context, _ int64, _ dto.UpsertProfileRequest) (model.TradieProfile, error) {
			return model.TradieProfile{}, errors.New("unused")
		},
		updateProfileFn: func(_ context.Context, _ string, _ int64, _ dto.UpsertProfileRequest) (model.TradieProfile, error) {
			return model.TradieProfile{}, errors.New("unused")
		},
		getByUserIDFn: func(_ context.Context, _ int64) (model.TradieProfile, error) {
			return model.TradieProfile{}, errors.New("unused")
		},
		getByIDFn: func(_ context.Context, _ string) (model.TradieProfile, error) {
			return model.TradieProfile{}, errors.New("unused")
		},
		listFn: func(_ context.Context, _ dto.ListTradiesQuery) ([]model.TradieProfile, int, error) {
			return nil, 0, errors.New("unused")
		},
	})

	_, err := svc.CreateProfile(context.Background(), 10, dto.UpsertProfileRequest{
		BusinessName: "Northside Plumbing",
		Description:  "Emergency plumbing services",
		CategoryIDs:  []int64{1, 2},
		ServiceAreas: []dto.ServiceAreaInput{{City: "Sydney", Postcode: "2000"}},
	})

	var validationErr service.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestGetByIDInvalidUUID(t *testing.T) {
	t.Parallel()

	svc := service.New(mockRepo{
		countExistingCategoriesFn: func(_ context.Context, _ []int64) (int, error) {
			return 0, errors.New("unused")
		},
		createProfileFn: func(_ context.Context, _ int64, _ dto.UpsertProfileRequest) (model.TradieProfile, error) {
			return model.TradieProfile{}, errors.New("unused")
		},
		updateProfileFn: func(_ context.Context, _ string, _ int64, _ dto.UpsertProfileRequest) (model.TradieProfile, error) {
			return model.TradieProfile{}, errors.New("unused")
		},
		getByUserIDFn: func(_ context.Context, _ int64) (model.TradieProfile, error) {
			return model.TradieProfile{}, errors.New("unused")
		},
		getByIDFn: func(_ context.Context, _ string) (model.TradieProfile, error) {
			return model.TradieProfile{}, errors.New("unused")
		},
		listFn: func(_ context.Context, _ dto.ListTradiesQuery) ([]model.TradieProfile, int, error) {
			return nil, 0, errors.New("unused")
		},
	})

	_, err := svc.GetByID(context.Background(), "not-a-uuid")
	var validationErr service.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestUpdateProfileNotFound(t *testing.T) {
	t.Parallel()

	svc := service.New(mockRepo{
		countExistingCategoriesFn: func(_ context.Context, categoryIDs []int64) (int, error) {
			return len(categoryIDs), nil
		},
		createProfileFn: func(_ context.Context, _ int64, _ dto.UpsertProfileRequest) (model.TradieProfile, error) {
			return model.TradieProfile{}, errors.New("unused")
		},
		updateProfileFn: func(_ context.Context, _ string, _ int64, _ dto.UpsertProfileRequest) (model.TradieProfile, error) {
			return model.TradieProfile{}, errors.New("unused")
		},
		getByUserIDFn: func(_ context.Context, _ int64) (model.TradieProfile, error) {
			return model.TradieProfile{}, repository.ErrTradieProfileNotFound
		},
		getByIDFn: func(_ context.Context, _ string) (model.TradieProfile, error) {
			return model.TradieProfile{}, errors.New("unused")
		},
		listFn: func(_ context.Context, _ dto.ListTradiesQuery) ([]model.TradieProfile, int, error) {
			return nil, 0, errors.New("unused")
		},
	})

	_, err := svc.UpdateProfile(context.Background(), 20, dto.UpsertProfileRequest{
		BusinessName: "Northside Plumbing",
		CategoryIDs:  []int64{1},
		ServiceAreas: []dto.ServiceAreaInput{{City: "Sydney", Postcode: "2000"}},
	})
	if !errors.Is(err, service.ErrTradieProfileNotFound) {
		t.Fatalf("expected ErrTradieProfileNotFound, got %v", err)
	}
}

func TestListTradiesQueryValidation(t *testing.T) {
	t.Parallel()

	svc := service.New(mockRepo{
		countExistingCategoriesFn: func(_ context.Context, _ []int64) (int, error) {
			return 0, errors.New("unused")
		},
		createProfileFn: func(_ context.Context, _ int64, _ dto.UpsertProfileRequest) (model.TradieProfile, error) {
			return model.TradieProfile{}, errors.New("unused")
		},
		updateProfileFn: func(_ context.Context, _ string, _ int64, _ dto.UpsertProfileRequest) (model.TradieProfile, error) {
			return model.TradieProfile{}, errors.New("unused")
		},
		getByUserIDFn: func(_ context.Context, _ int64) (model.TradieProfile, error) {
			return model.TradieProfile{}, errors.New("unused")
		},
		getByIDFn: func(_ context.Context, _ string) (model.TradieProfile, error) {
			return model.TradieProfile{}, errors.New("unused")
		},
		listFn: func(_ context.Context, _ dto.ListTradiesQuery) ([]model.TradieProfile, int, error) {
			return nil, 0, errors.New("unused")
		},
	})

	minRating := 6.0
	_, err := svc.List(context.Background(), dto.ListTradiesQuery{
		Sort:      "unknown",
		MinRating: &minRating,
	})

	var validationErr service.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("expected validation error, got %v", err)
	}
}
