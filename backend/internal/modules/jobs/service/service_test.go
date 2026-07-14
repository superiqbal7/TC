package service_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"tradieconnect/backend/internal/modules/jobs/dto"
	"tradieconnect/backend/internal/modules/jobs/model"
	"tradieconnect/backend/internal/modules/jobs/repository"
	"tradieconnect/backend/internal/modules/jobs/service"
)

type mockRepo struct {
	getCustomerProfileIDByUserIDFn func(ctx context.Context, userID int64) (string, error)
	categoryExistsFn               func(ctx context.Context, categoryID int64) (bool, error)
	createFn                       func(ctx context.Context, customerID string, input dto.CreateJobRequest) (model.Job, error)
	listByCustomerIDFn             func(ctx context.Context, customerID string, page, pageSize int) ([]model.Job, int, error)
	getByIDAndCustomerIDFn         func(ctx context.Context, jobID, customerID string) (model.Job, error)
	updateByIDAndCustomerIDFn      func(ctx context.Context, jobID, customerID string, input dto.UpdateJobRequest) (model.Job, error)
}

type mockMatcher struct {
	generateForJobFn func(ctx context.Context, jobID string) error
}

func (m mockRepo) GetCustomerProfileIDByUserID(ctx context.Context, userID int64) (string, error) {
	return m.getCustomerProfileIDByUserIDFn(ctx, userID)
}

func (m mockRepo) CategoryExists(ctx context.Context, categoryID int64) (bool, error) {
	return m.categoryExistsFn(ctx, categoryID)
}

func (m mockRepo) Create(ctx context.Context, customerID string, input dto.CreateJobRequest) (model.Job, error) {
	return m.createFn(ctx, customerID, input)
}

func (m mockRepo) ListByCustomerID(ctx context.Context, customerID string, page, pageSize int) ([]model.Job, int, error) {
	return m.listByCustomerIDFn(ctx, customerID, page, pageSize)
}

func (m mockRepo) GetByIDAndCustomerID(ctx context.Context, jobID, customerID string) (model.Job, error) {
	return m.getByIDAndCustomerIDFn(ctx, jobID, customerID)
}

func (m mockRepo) UpdateByIDAndCustomerID(ctx context.Context, jobID, customerID string, input dto.UpdateJobRequest) (model.Job, error) {
	return m.updateByIDAndCustomerIDFn(ctx, jobID, customerID, input)
}

func (m mockMatcher) GenerateForJob(ctx context.Context, jobID string) error {
	if m.generateForJobFn == nil {
		return nil
	}

	return m.generateForJobFn(ctx, jobID)
}

func TestCreateJobSuccess(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	generateCalled := false
	svc := service.New(mockRepo{
		getCustomerProfileIDByUserIDFn: func(_ context.Context, userID int64) (string, error) {
			if userID != 22 {
				t.Fatalf("unexpected user id: %d", userID)
			}
			return "a4075ae4-5c12-4a67-9507-1f911d76cddf", nil
		},
		categoryExistsFn: func(_ context.Context, categoryID int64) (bool, error) {
			return categoryID == 1, nil
		},
		createFn: func(_ context.Context, customerID string, input dto.CreateJobRequest) (model.Job, error) {
			if customerID == "" {
				t.Fatal("expected customer id")
			}
			return model.Job{
				ID:            "d7103e8d-81da-4bcf-b19f-2eb0a3f0a616",
				CustomerID:    customerID,
				CategoryID:    input.CategoryID,
				Title:         input.Title,
				Description:   input.Description,
				Urgency:       input.Urgency,
				PreferredTime: input.PreferredTime,
				Suburb:        input.Suburb,
				Postcode:      input.Postcode,
				PropertyType:  input.PropertyType,
				Status:        "open",
				CreatedAt:     now,
				UpdatedAt:     now,
			}, nil
		},
		listByCustomerIDFn: func(_ context.Context, _ string, _, _ int) ([]model.Job, int, error) {
			return nil, 0, errors.New("unused")
		},
		getByIDAndCustomerIDFn: func(_ context.Context, _, _ string) (model.Job, error) {
			return model.Job{}, errors.New("unused")
		},
		updateByIDAndCustomerIDFn: func(_ context.Context, _, _ string, _ dto.UpdateJobRequest) (model.Job, error) {
			return model.Job{}, errors.New("unused")
		},
	}, mockMatcher{
		generateForJobFn: func(_ context.Context, jobID string) error {
			if jobID == "" {
				t.Fatal("expected job id for matching")
			}
			generateCalled = true
			return nil
		},
	})

	result, err := svc.CreateJob(context.Background(), 22, dto.CreateJobRequest{
		Title:        "  Leaking kitchen tap  ",
		Description:  "Need urgent repair",
		CategoryID:   1,
		Urgency:      "urgent",
		Suburb:       "Parramatta",
		Postcode:     "2150",
		PropertyType: "house",
	})
	if err != nil {
		t.Fatalf("create job returned error: %v", err)
	}

	if result.Title != "Leaking kitchen tap" {
		t.Fatalf("expected trimmed title, got: %s", result.Title)
	}
	if !generateCalled {
		t.Fatal("expected matcher to run after job creation")
	}
}

func TestCreateJobValidationBudgetRange(t *testing.T) {
	t.Parallel()

	svc := service.New(mockRepo{
		getCustomerProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "", errors.New("unused")
		},
		categoryExistsFn: func(_ context.Context, _ int64) (bool, error) {
			return false, errors.New("unused")
		},
		createFn: func(_ context.Context, _ string, _ dto.CreateJobRequest) (model.Job, error) {
			return model.Job{}, errors.New("unused")
		},
		listByCustomerIDFn: func(_ context.Context, _ string, _, _ int) ([]model.Job, int, error) {
			return nil, 0, errors.New("unused")
		},
		getByIDAndCustomerIDFn: func(_ context.Context, _, _ string) (model.Job, error) {
			return model.Job{}, errors.New("unused")
		},
		updateByIDAndCustomerIDFn: func(_ context.Context, _, _ string, _ dto.UpdateJobRequest) (model.Job, error) {
			return model.Job{}, errors.New("unused")
		},
	}, nil)

	min := 600.0
	max := 200.0
	_, err := svc.CreateJob(context.Background(), 22, dto.CreateJobRequest{
		Title:        "Tap repair",
		Description:  "Need urgent repair",
		CategoryID:   1,
		Urgency:      "urgent",
		Suburb:       "Parramatta",
		Postcode:     "2150",
		BudgetMin:    &min,
		BudgetMax:    &max,
		PropertyType: "house",
	})

	var validationErr service.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestUpdateJobNonOpenBlocked(t *testing.T) {
	t.Parallel()

	svc := service.New(mockRepo{
		getCustomerProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "a4075ae4-5c12-4a67-9507-1f911d76cddf", nil
		},
		categoryExistsFn: func(_ context.Context, _ int64) (bool, error) {
			return true, nil
		},
		createFn: func(_ context.Context, _ string, _ dto.CreateJobRequest) (model.Job, error) {
			return model.Job{}, errors.New("unused")
		},
		listByCustomerIDFn: func(_ context.Context, _ string, _, _ int) ([]model.Job, int, error) {
			return nil, 0, errors.New("unused")
		},
		getByIDAndCustomerIDFn: func(_ context.Context, _, customerID string) (model.Job, error) {
			return model.Job{
				ID:         "f6540b38-e4c3-40cd-b4d4-965a4ba11f4d",
				CustomerID: customerID,
				CategoryID: 1,
				Title:      "Tap repair",
				Status:     "completed",
			}, nil
		},
		updateByIDAndCustomerIDFn: func(_ context.Context, _, _ string, _ dto.UpdateJobRequest) (model.Job, error) {
			return model.Job{}, errors.New("unused")
		},
	}, nil)

	_, err := svc.UpdateJob(context.Background(), 22, "f6540b38-e4c3-40cd-b4d4-965a4ba11f4d", dto.UpdateJobRequest{
		Title:        "Tap repair",
		Description:  "Need urgent repair",
		CategoryID:   1,
		Urgency:      "urgent",
		Suburb:       "Parramatta",
		Postcode:     "2150",
		PropertyType: "house",
	})
	if !errors.Is(err, service.ErrJobNotEditable) {
		t.Fatalf("expected ErrJobNotEditable, got %v", err)
	}
}

func TestGetJobByIDInvalidUUID(t *testing.T) {
	t.Parallel()

	svc := service.New(mockRepo{
		getCustomerProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "", errors.New("unused")
		},
		categoryExistsFn: func(_ context.Context, _ int64) (bool, error) {
			return false, errors.New("unused")
		},
		createFn: func(_ context.Context, _ string, _ dto.CreateJobRequest) (model.Job, error) {
			return model.Job{}, errors.New("unused")
		},
		listByCustomerIDFn: func(_ context.Context, _ string, _, _ int) ([]model.Job, int, error) {
			return nil, 0, errors.New("unused")
		},
		getByIDAndCustomerIDFn: func(_ context.Context, _, _ string) (model.Job, error) {
			return model.Job{}, sql.ErrNoRows
		},
		updateByIDAndCustomerIDFn: func(_ context.Context, _, _ string, _ dto.UpdateJobRequest) (model.Job, error) {
			return model.Job{}, errors.New("unused")
		},
	}, nil)

	_, err := svc.GetJobByID(context.Background(), 22, "not-a-uuid")
	var validationErr service.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestGetJobByIDNotFound(t *testing.T) {
	t.Parallel()

	svc := service.New(mockRepo{
		getCustomerProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "a4075ae4-5c12-4a67-9507-1f911d76cddf", nil
		},
		categoryExistsFn: func(_ context.Context, _ int64) (bool, error) {
			return true, nil
		},
		createFn: func(_ context.Context, _ string, _ dto.CreateJobRequest) (model.Job, error) {
			return model.Job{}, errors.New("unused")
		},
		listByCustomerIDFn: func(_ context.Context, _ string, _, _ int) ([]model.Job, int, error) {
			return nil, 0, errors.New("unused")
		},
		getByIDAndCustomerIDFn: func(_ context.Context, _, _ string) (model.Job, error) {
			return model.Job{}, repository.ErrJobNotFound
		},
		updateByIDAndCustomerIDFn: func(_ context.Context, _, _ string, _ dto.UpdateJobRequest) (model.Job, error) {
			return model.Job{}, errors.New("unused")
		},
	}, nil)

	_, err := svc.GetJobByID(context.Background(), 22, "f6540b38-e4c3-40cd-b4d4-965a4ba11f4d")
	if !errors.Is(err, service.ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound, got %v", err)
	}
}
