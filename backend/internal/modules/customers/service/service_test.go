package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"tradieconnect/backend/internal/modules/customers/dto"
	"tradieconnect/backend/internal/modules/customers/model"
	"tradieconnect/backend/internal/modules/customers/repository"
	"tradieconnect/backend/internal/modules/customers/service"
)

type mockRepo struct {
	createProfileFn func(ctx context.Context, userID int64, input dto.UpsertProfileRequest) (model.CustomerProfile, error)
	updateProfileFn func(ctx context.Context, profileID string, userID int64, input dto.UpsertProfileRequest) (model.CustomerProfile, error)
	getByUserIDFn   func(ctx context.Context, userID int64) (model.CustomerProfile, error)
}

func (m mockRepo) CreateProfile(ctx context.Context, userID int64, input dto.UpsertProfileRequest) (model.CustomerProfile, error) {
	return m.createProfileFn(ctx, userID, input)
}

func (m mockRepo) UpdateProfile(ctx context.Context, profileID string, userID int64, input dto.UpsertProfileRequest) (model.CustomerProfile, error) {
	return m.updateProfileFn(ctx, profileID, userID, input)
}

func (m mockRepo) GetByUserID(ctx context.Context, userID int64) (model.CustomerProfile, error) {
	return m.getByUserIDFn(ctx, userID)
}

func TestCreateProfileSuccess(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	svc := service.New(mockRepo{
		createProfileFn: func(_ context.Context, userID int64, input dto.UpsertProfileRequest) (model.CustomerProfile, error) {
			if userID != 101 {
				t.Fatalf("unexpected user id: %d", userID)
			}
			if input.FirstName != "Ava" {
				t.Fatalf("unexpected first name: %s", input.FirstName)
			}

			return model.CustomerProfile{
				ID:        "22f1d8f0-4ff0-48b5-988d-83cc6e695931",
				UserID:    userID,
				FirstName: input.FirstName,
				LastName:  input.LastName,
				Phone:     input.Phone,
				Suburb:    input.Suburb,
				Postcode:  input.Postcode,
				CreatedAt: now,
				UpdatedAt: now,
			}, nil
		},
		updateProfileFn: func(_ context.Context, _ string, _ int64, _ dto.UpsertProfileRequest) (model.CustomerProfile, error) {
			return model.CustomerProfile{}, errors.New("unused")
		},
		getByUserIDFn: func(_ context.Context, _ int64) (model.CustomerProfile, error) {
			return model.CustomerProfile{}, errors.New("unused")
		},
	})

	result, err := svc.CreateProfile(context.Background(), 101, dto.UpsertProfileRequest{
		FirstName: "  Ava  ",
		LastName:  "  Taylor  ",
		Phone:     "0400000111",
		Suburb:    "Parramatta",
		Postcode:  "2150",
	})
	if err != nil {
		t.Fatalf("create profile returned error: %v", err)
	}

	if result.FirstName != "Ava" {
		t.Fatalf("expected trimmed first name Ava, got %s", result.FirstName)
	}
}

func TestCreateProfileValidation(t *testing.T) {
	t.Parallel()

	svc := service.New(mockRepo{
		createProfileFn: func(_ context.Context, _ int64, _ dto.UpsertProfileRequest) (model.CustomerProfile, error) {
			return model.CustomerProfile{}, nil
		},
		updateProfileFn: func(_ context.Context, _ string, _ int64, _ dto.UpsertProfileRequest) (model.CustomerProfile, error) {
			return model.CustomerProfile{}, nil
		},
		getByUserIDFn: func(_ context.Context, _ int64) (model.CustomerProfile, error) {
			return model.CustomerProfile{}, nil
		},
	})

	_, err := svc.CreateProfile(context.Background(), 1, dto.UpsertProfileRequest{FirstName: "", LastName: ""})
	var validationErr service.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestUpdateProfileNotFound(t *testing.T) {
	t.Parallel()

	svc := service.New(mockRepo{
		createProfileFn: func(_ context.Context, _ int64, _ dto.UpsertProfileRequest) (model.CustomerProfile, error) {
			return model.CustomerProfile{}, errors.New("unused")
		},
		updateProfileFn: func(_ context.Context, _ string, _ int64, _ dto.UpsertProfileRequest) (model.CustomerProfile, error) {
			return model.CustomerProfile{}, errors.New("unused")
		},
		getByUserIDFn: func(_ context.Context, _ int64) (model.CustomerProfile, error) {
			return model.CustomerProfile{}, repository.ErrCustomerProfileNotFound
		},
	})

	_, err := svc.UpdateProfile(context.Background(), 44, dto.UpsertProfileRequest{
		FirstName: "Ava",
		LastName:  "Taylor",
	})
	if !errors.Is(err, service.ErrCustomerProfileNotFound) {
		t.Fatalf("expected ErrCustomerProfileNotFound, got %v", err)
	}
}
