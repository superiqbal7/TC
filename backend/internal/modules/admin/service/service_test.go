package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	admindto "tradieconnect/backend/internal/modules/admin/dto"
	"tradieconnect/backend/internal/modules/admin/model"
	"tradieconnect/backend/internal/modules/admin/service"
	categoriesdto "tradieconnect/backend/internal/modules/categories/dto"
	reviewsdto "tradieconnect/backend/internal/modules/reviews/dto"
)

type mockRepo struct {
	listUsersFn                   func(ctx context.Context, role string, page, pageSize int) ([]model.UserSummary, int, error)
	setTradieVerificationStatusFn func(ctx context.Context, adminUserID int64, tradieID, status, details string) (model.TradieSummary, error)
	insertAdminActionFn           func(ctx context.Context, adminUserID int64, actionType, targetType, targetID, details string) error
}

func (m mockRepo) GetDashboardSummary(ctx context.Context) (model.DashboardSummary, error) {
	return model.DashboardSummary{}, errors.New("not used")
}

func (m mockRepo) ListUsers(ctx context.Context, role string, page, pageSize int) ([]model.UserSummary, int, error) {
	return m.listUsersFn(ctx, role, page, pageSize)
}

func (m mockRepo) GetUserByID(ctx context.Context, userID int64) (model.UserSummary, error) {
	return model.UserSummary{}, errors.New("not used")
}

func (m mockRepo) ListTradies(ctx context.Context, page, pageSize int) ([]model.TradieSummary, int, error) {
	return nil, 0, errors.New("not used")
}

func (m mockRepo) SetTradieVerificationStatus(ctx context.Context, adminUserID int64, tradieID, status, details string) (model.TradieSummary, error) {
	return m.setTradieVerificationStatusFn(ctx, adminUserID, tradieID, status, details)
}

func (m mockRepo) SetTradieFeatured(ctx context.Context, adminUserID int64, tradieID string, isFeatured bool, details string) (model.TradieSummary, error) {
	return model.TradieSummary{}, errors.New("not used")
}

func (m mockRepo) ListJobs(ctx context.Context, page, pageSize int) ([]model.JobSummary, int, error) {
	return nil, 0, errors.New("not used")
}

func (m mockRepo) GetJobByID(ctx context.Context, jobID string) (model.JobSummary, error) {
	return model.JobSummary{}, errors.New("not used")
}

func (m mockRepo) InsertAdminAction(ctx context.Context, adminUserID int64, actionType, targetType, targetID, details string) error {
	return m.insertAdminActionFn(ctx, adminUserID, actionType, targetType, targetID, details)
}

type noopCategories struct{}

func (noopCategories) List(ctx context.Context, page, pageSize int) (categoriesdto.ListCategoriesResponse, error) {
	return categoriesdto.ListCategoriesResponse{}, errors.New("not used")
}

func (noopCategories) Create(ctx context.Context, input categoriesdto.CreateCategoryRequest) (categoriesdto.CategoryResponse, error) {
	return categoriesdto.CategoryResponse{}, errors.New("not used")
}

func (noopCategories) Update(ctx context.Context, id int64, input categoriesdto.UpdateCategoryRequest) (categoriesdto.CategoryResponse, error) {
	return categoriesdto.CategoryResponse{}, errors.New("not used")
}

func (noopCategories) Delete(ctx context.Context, id int64) error {
	return errors.New("not used")
}

type noopReviews struct{}

func (noopReviews) ListAdminReviews(ctx context.Context, status string, page, pageSize int) (reviewsdto.AdminListReviewsResponse, error) {
	return reviewsdto.AdminListReviewsResponse{}, errors.New("not used")
}

func (noopReviews) HideReview(ctx context.Context, reviewID string) (reviewsdto.ReviewResponse, error) {
	return reviewsdto.ReviewResponse{}, errors.New("not used")
}

func (noopReviews) PublishReview(ctx context.Context, reviewID string) (reviewsdto.ReviewResponse, error) {
	return reviewsdto.ReviewResponse{}, errors.New("not used")
}

func TestListUsersRejectsInvalidRoleFilter(t *testing.T) {
	t.Parallel()

	svc := service.New(
		mockRepo{
			listUsersFn: func(ctx context.Context, role string, page, pageSize int) ([]model.UserSummary, int, error) {
				return nil, 0, errors.New("not used")
			},
			setTradieVerificationStatusFn: func(ctx context.Context, adminUserID int64, tradieID, status, details string) (model.TradieSummary, error) {
				return model.TradieSummary{}, errors.New("not used")
			},
			insertAdminActionFn: func(ctx context.Context, adminUserID int64, actionType, targetType, targetID, details string) error {
				return errors.New("not used")
			},
		},
		noopCategories{},
		noopReviews{},
	)

	_, err := svc.ListUsers(context.Background(), "manager", 1, 20)
	if !errors.Is(err, service.ErrInvalidRole) {
		t.Fatalf("expected ErrInvalidRole, got %v", err)
	}
}

func TestListUsersSuccess(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	svc := service.New(
		mockRepo{
			listUsersFn: func(ctx context.Context, role string, page, pageSize int) ([]model.UserSummary, int, error) {
				return []model.UserSummary{{
					ID:        10,
					Email:     "admin@example.com",
					Role:      "admin",
					CreatedAt: now,
					UpdatedAt: now,
				}}, 1, nil
			},
			setTradieVerificationStatusFn: func(ctx context.Context, adminUserID int64, tradieID, status, details string) (model.TradieSummary, error) {
				return model.TradieSummary{}, errors.New("not used")
			},
			insertAdminActionFn: func(ctx context.Context, adminUserID int64, actionType, targetType, targetID, details string) error {
				return nil
			},
		},
		noopCategories{},
		noopReviews{},
	)

	result, err := svc.ListUsers(context.Background(), "admin", 1, 20)
	if err != nil {
		t.Fatalf("list users returned error: %v", err)
	}
	if result.Total != 1 || len(result.Items) != 1 {
		t.Fatalf("unexpected list result: %+v", result)
	}
}

func TestVerifyTradieSuccess(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	svc := service.New(
		mockRepo{
			listUsersFn: func(ctx context.Context, role string, page, pageSize int) ([]model.UserSummary, int, error) {
				return nil, 0, errors.New("not used")
			},
			setTradieVerificationStatusFn: func(ctx context.Context, adminUserID int64, tradieID, status, details string) (model.TradieSummary, error) {
				return model.TradieSummary{
					ID:                 tradieID,
					UserID:             5,
					UserEmail:          "tradie@example.com",
					BusinessName:       "QuickFix",
					VerificationStatus: status,
					IsFeatured:         false,
					Rating:             4.5,
					ReviewCount:        3,
					CreatedAt:          now,
					UpdatedAt:          now,
				}, nil
			},
			insertAdminActionFn: func(ctx context.Context, adminUserID int64, actionType, targetType, targetID, details string) error {
				return nil
			},
		},
		noopCategories{},
		noopReviews{},
	)

	result, err := svc.VerifyTradie(context.Background(), 1, "ccfce1f9-f895-4d1d-a502-e50f9f9fd911")
	if err != nil {
		t.Fatalf("verify tradie returned error: %v", err)
	}
	if result.VerificationStatus != "verified" {
		t.Fatalf("expected verified status, got %+v", result)
	}
}

func TestVerifyTradieRejectsInvalidUUID(t *testing.T) {
	t.Parallel()

	svc := service.New(
		mockRepo{
			listUsersFn: func(ctx context.Context, role string, page, pageSize int) ([]model.UserSummary, int, error) {
				return nil, 0, errors.New("not used")
			},
			setTradieVerificationStatusFn: func(ctx context.Context, adminUserID int64, tradieID, status, details string) (model.TradieSummary, error) {
				return model.TradieSummary{}, errors.New("not used")
			},
			insertAdminActionFn: func(ctx context.Context, adminUserID int64, actionType, targetType, targetID, details string) error {
				return nil
			},
		},
		noopCategories{},
		noopReviews{},
	)

	_, err := svc.VerifyTradie(context.Background(), 1, "invalid")
	if !errors.Is(err, service.ErrInvalidTradieID) {
		t.Fatalf("expected ErrInvalidTradieID, got %v", err)
	}
}

func TestFeatureTradieResponseShape(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	// Ensure DTO remains stable for frontend contract expectations.
	_ = admindto.AdminTradieResponse{
		ID:                 "ccfce1f9-f895-4d1d-a502-e50f9f9fd911",
		UserID:             5,
		UserEmail:          "tradie@example.com",
		BusinessName:       "QuickFix",
		VerificationStatus: "verified",
		IsFeatured:         true,
		Rating:             4.8,
		ReviewCount:        11,
		CreatedAt:          now.Format(time.RFC3339),
		UpdatedAt:          now.Format(time.RFC3339),
	}
}
