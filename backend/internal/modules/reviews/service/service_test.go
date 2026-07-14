package service_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"tradieconnect/backend/internal/modules/reviews/dto"
	"tradieconnect/backend/internal/modules/reviews/model"
	"tradieconnect/backend/internal/modules/reviews/repository"
	"tradieconnect/backend/internal/modules/reviews/service"
)

type mockRepo struct {
	getCustomerProfileIDByUserIDFn func(ctx context.Context, userID int64) (string, error)
	getReviewContextFn             func(ctx context.Context, jobID, customerID string) (model.ReviewContext, error)
	getByJobCustomerTradieIDFn     func(ctx context.Context, jobID, customerID, tradieID string) (model.Review, error)
	createFn                       func(ctx context.Context, customerID, tradieID string, input dto.CreateReviewRequest) (model.Review, error)
	tradieExistsFn                 func(ctx context.Context, tradieID string) (bool, error)
	listPublishedByTradieIDFn      func(ctx context.Context, tradieID string, page, pageSize int) ([]model.Review, int, error)
	getRatingSummaryByTradieIDFn   func(ctx context.Context, tradieID string) (model.RatingSummary, error)
	listForAdminFn                 func(ctx context.Context, status string, page, pageSize int) ([]model.Review, int, error)
	updateStatusFn                 func(ctx context.Context, reviewID, status string) (model.Review, error)
}

func (m mockRepo) GetCustomerProfileIDByUserID(ctx context.Context, userID int64) (string, error) {
	return m.getCustomerProfileIDByUserIDFn(ctx, userID)
}

func (m mockRepo) GetReviewContext(ctx context.Context, jobID, customerID string) (model.ReviewContext, error) {
	return m.getReviewContextFn(ctx, jobID, customerID)
}

func (m mockRepo) GetByJobCustomerTradieID(ctx context.Context, jobID, customerID, tradieID string) (model.Review, error) {
	return m.getByJobCustomerTradieIDFn(ctx, jobID, customerID, tradieID)
}

func (m mockRepo) Create(ctx context.Context, customerID, tradieID string, input dto.CreateReviewRequest) (model.Review, error) {
	return m.createFn(ctx, customerID, tradieID, input)
}

func (m mockRepo) TradieExists(ctx context.Context, tradieID string) (bool, error) {
	return m.tradieExistsFn(ctx, tradieID)
}

func (m mockRepo) ListPublishedByTradieID(ctx context.Context, tradieID string, page, pageSize int) ([]model.Review, int, error) {
	return m.listPublishedByTradieIDFn(ctx, tradieID, page, pageSize)
}

func (m mockRepo) GetRatingSummaryByTradieID(ctx context.Context, tradieID string) (model.RatingSummary, error) {
	return m.getRatingSummaryByTradieIDFn(ctx, tradieID)
}

func (m mockRepo) ListForAdmin(ctx context.Context, status string, page, pageSize int) ([]model.Review, int, error) {
	return m.listForAdminFn(ctx, status, page, pageSize)
}

func (m mockRepo) UpdateStatus(ctx context.Context, reviewID, status string) (model.Review, error) {
	return m.updateStatusFn(ctx, reviewID, status)
}

func TestCreateReviewSuccess(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	svc := service.New(mockRepo{
		getCustomerProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "2f4f2f9f-43d4-4e21-bf2c-b8a767f1ec11", nil
		},
		getReviewContextFn: func(_ context.Context, _, _ string) (model.ReviewContext, error) {
			return model.ReviewContext{
				JobID:     "a8f3cc27-a92b-47f1-b2b9-f7fb2944924c",
				JobStatus: "completed",
				AcceptedTradieID: sql.NullString{
					String: "0f68a84e-e676-48b3-ac2e-363f6db8edf6",
					Valid:  true,
				},
			}, nil
		},
		getByJobCustomerTradieIDFn: func(_ context.Context, _, _, _ string) (model.Review, error) {
			return model.Review{}, repository.ErrReviewNotFound
		},
		createFn: func(_ context.Context, _, _ string, _ dto.CreateReviewRequest) (model.Review, error) {
			return model.Review{
				ID:             "be5c364e-6c85-43de-8485-c4ca95408f59",
				JobID:          "a8f3cc27-a92b-47f1-b2b9-f7fb2944924c",
				CustomerID:     "2f4f2f9f-43d4-4e21-bf2c-b8a767f1ec11",
				TradieID:       "0f68a84e-e676-48b3-ac2e-363f6db8edf6",
				Rating:         5,
				Title:          "Excellent service",
				Comment:        "Arrived on time and fixed everything quickly.",
				Status:         "published",
				ReviewerName:   "Ava Taylor",
				TradieBusiness: "Fast Fix Plumbing",
				CreatedAt:      now,
				UpdatedAt:      now,
			}, nil
		},
		tradieExistsFn: func(_ context.Context, _ string) (bool, error) { return true, nil },
		listPublishedByTradieIDFn: func(_ context.Context, _ string, _, _ int) ([]model.Review, int, error) {
			return nil, 0, errors.New("unused")
		},
		getRatingSummaryByTradieIDFn: func(_ context.Context, _ string) (model.RatingSummary, error) {
			return model.RatingSummary{}, errors.New("unused")
		},
		listForAdminFn: func(_ context.Context, _ string, _, _ int) ([]model.Review, int, error) {
			return nil, 0, errors.New("unused")
		},
		updateStatusFn: func(_ context.Context, _, _ string) (model.Review, error) {
			return model.Review{}, errors.New("unused")
		},
	})

	result, err := svc.CreateReview(context.Background(), 10, dto.CreateReviewRequest{
		JobID:   "a8f3cc27-a92b-47f1-b2b9-f7fb2944924c",
		Rating:  5,
		Title:   "Excellent service",
		Comment: "Arrived on time and fixed everything quickly.",
	})
	if err != nil {
		t.Fatalf("create review returned error: %v", err)
	}
	if result.Status != dto.ReviewStatusPublished {
		t.Fatalf("expected published status, got %s", result.Status)
	}
}

func TestCreateReviewJobNotCompleted(t *testing.T) {
	t.Parallel()

	svc := service.New(mockRepo{
		getCustomerProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "2f4f2f9f-43d4-4e21-bf2c-b8a767f1ec11", nil
		},
		getReviewContextFn: func(_ context.Context, _, _ string) (model.ReviewContext, error) {
			return model.ReviewContext{
				JobID:     "a8f3cc27-a92b-47f1-b2b9-f7fb2944924c",
				JobStatus: "open",
				AcceptedTradieID: sql.NullString{
					String: "0f68a84e-e676-48b3-ac2e-363f6db8edf6",
					Valid:  true,
				},
			}, nil
		},
		getByJobCustomerTradieIDFn: func(_ context.Context, _, _, _ string) (model.Review, error) {
			return model.Review{}, errors.New("unused")
		},
		createFn: func(_ context.Context, _, _ string, _ dto.CreateReviewRequest) (model.Review, error) {
			return model.Review{}, errors.New("unused")
		},
		tradieExistsFn: func(_ context.Context, _ string) (bool, error) { return true, nil },
		listPublishedByTradieIDFn: func(_ context.Context, _ string, _, _ int) ([]model.Review, int, error) {
			return nil, 0, errors.New("unused")
		},
		getRatingSummaryByTradieIDFn: func(_ context.Context, _ string) (model.RatingSummary, error) {
			return model.RatingSummary{}, errors.New("unused")
		},
		listForAdminFn: func(_ context.Context, _ string, _, _ int) ([]model.Review, int, error) {
			return nil, 0, errors.New("unused")
		},
		updateStatusFn: func(_ context.Context, _, _ string) (model.Review, error) {
			return model.Review{}, errors.New("unused")
		},
	})

	_, err := svc.CreateReview(context.Background(), 10, dto.CreateReviewRequest{
		JobID:   "a8f3cc27-a92b-47f1-b2b9-f7fb2944924c",
		Rating:  4,
		Comment: "This comment has enough length.",
	})
	if !errors.Is(err, service.ErrJobNotCompleted) {
		t.Fatalf("expected ErrJobNotCompleted, got %v", err)
	}
}

func TestCreateReviewDuplicate(t *testing.T) {
	t.Parallel()

	svc := service.New(mockRepo{
		getCustomerProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "2f4f2f9f-43d4-4e21-bf2c-b8a767f1ec11", nil
		},
		getReviewContextFn: func(_ context.Context, _, _ string) (model.ReviewContext, error) {
			return model.ReviewContext{
				JobID:     "a8f3cc27-a92b-47f1-b2b9-f7fb2944924c",
				JobStatus: "completed",
				AcceptedTradieID: sql.NullString{
					String: "0f68a84e-e676-48b3-ac2e-363f6db8edf6",
					Valid:  true,
				},
			}, nil
		},
		getByJobCustomerTradieIDFn: func(_ context.Context, _, _, _ string) (model.Review, error) {
			return model.Review{ID: "existing"}, nil
		},
		createFn: func(_ context.Context, _, _ string, _ dto.CreateReviewRequest) (model.Review, error) {
			return model.Review{}, errors.New("unused")
		},
		tradieExistsFn: func(_ context.Context, _ string) (bool, error) { return true, nil },
		listPublishedByTradieIDFn: func(_ context.Context, _ string, _, _ int) ([]model.Review, int, error) {
			return nil, 0, errors.New("unused")
		},
		getRatingSummaryByTradieIDFn: func(_ context.Context, _ string) (model.RatingSummary, error) {
			return model.RatingSummary{}, errors.New("unused")
		},
		listForAdminFn: func(_ context.Context, _ string, _, _ int) ([]model.Review, int, error) {
			return nil, 0, errors.New("unused")
		},
		updateStatusFn: func(_ context.Context, _, _ string) (model.Review, error) {
			return model.Review{}, errors.New("unused")
		},
	})

	_, err := svc.CreateReview(context.Background(), 10, dto.CreateReviewRequest{
		JobID:   "a8f3cc27-a92b-47f1-b2b9-f7fb2944924c",
		Rating:  4,
		Comment: "This comment has enough length.",
	})
	if !errors.Is(err, service.ErrReviewAlreadyExists) {
		t.Fatalf("expected ErrReviewAlreadyExists, got %v", err)
	}
}

func TestListTradieReviewsTradieNotFound(t *testing.T) {
	t.Parallel()

	svc := service.New(mockRepo{
		getCustomerProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "", errors.New("unused")
		},
		getReviewContextFn: func(_ context.Context, _, _ string) (model.ReviewContext, error) {
			return model.ReviewContext{}, errors.New("unused")
		},
		getByJobCustomerTradieIDFn: func(_ context.Context, _, _, _ string) (model.Review, error) {
			return model.Review{}, errors.New("unused")
		},
		createFn: func(_ context.Context, _, _ string, _ dto.CreateReviewRequest) (model.Review, error) {
			return model.Review{}, errors.New("unused")
		},
		tradieExistsFn: func(_ context.Context, _ string) (bool, error) {
			return false, nil
		},
		listPublishedByTradieIDFn: func(_ context.Context, _ string, _, _ int) ([]model.Review, int, error) {
			return nil, 0, errors.New("unused")
		},
		getRatingSummaryByTradieIDFn: func(_ context.Context, _ string) (model.RatingSummary, error) {
			return model.RatingSummary{}, errors.New("unused")
		},
		listForAdminFn: func(_ context.Context, _ string, _, _ int) ([]model.Review, int, error) {
			return nil, 0, errors.New("unused")
		},
		updateStatusFn: func(_ context.Context, _, _ string) (model.Review, error) {
			return model.Review{}, errors.New("unused")
		},
	})

	_, err := svc.ListTradieReviews(context.Background(), "0f68a84e-e676-48b3-ac2e-363f6db8edf6", 1, 20)
	if !errors.Is(err, service.ErrTradieNotFound) {
		t.Fatalf("expected ErrTradieNotFound, got %v", err)
	}
}
