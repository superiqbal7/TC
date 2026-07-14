package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"

	admindto "tradieconnect/backend/internal/modules/admin/dto"
	"tradieconnect/backend/internal/modules/admin/model"
	adminrepo "tradieconnect/backend/internal/modules/admin/repository"
	categoriesdto "tradieconnect/backend/internal/modules/categories/dto"
	reviewsdto "tradieconnect/backend/internal/modules/reviews/dto"
)

const timestampLayout = "2006-01-02T15:04:05Z07:00"

// Repository defines persistence required for admin governance operations.
type Repository interface {
	GetDashboardSummary(ctx context.Context) (model.DashboardSummary, error)
	ListUsers(ctx context.Context, role string, page, pageSize int) ([]model.UserSummary, int, error)
	GetUserByID(ctx context.Context, userID int64) (model.UserSummary, error)
	ListTradies(ctx context.Context, page, pageSize int) ([]model.TradieSummary, int, error)
	SetTradieVerificationStatus(ctx context.Context, adminUserID int64, tradieID, status, details string) (model.TradieSummary, error)
	SetTradieFeatured(ctx context.Context, adminUserID int64, tradieID string, isFeatured bool, details string) (model.TradieSummary, error)
	ListJobs(ctx context.Context, page, pageSize int) ([]model.JobSummary, int, error)
	GetJobByID(ctx context.Context, jobID string) (model.JobSummary, error)
	InsertAdminAction(ctx context.Context, adminUserID int64, actionType, targetType, targetID, details string) error
}

// CategoriesManager provides category business logic owned by categories module.
type CategoriesManager interface {
	List(ctx context.Context, page, pageSize int) (categoriesdto.ListCategoriesResponse, error)
	Create(ctx context.Context, input categoriesdto.CreateCategoryRequest) (categoriesdto.CategoryResponse, error)
	Update(ctx context.Context, id int64, input categoriesdto.UpdateCategoryRequest) (categoriesdto.CategoryResponse, error)
	Delete(ctx context.Context, id int64) error
}

// ReviewsManager provides review moderation operations owned by reviews module.
type ReviewsManager interface {
	ListAdminReviews(ctx context.Context, status string, page, pageSize int) (reviewsdto.AdminListReviewsResponse, error)
	HideReview(ctx context.Context, reviewID string) (reviewsdto.ReviewResponse, error)
	PublishReview(ctx context.Context, reviewID string) (reviewsdto.ReviewResponse, error)
}

// Service orchestrates admin governance operations across modules.
type Service struct {
	repo       Repository
	categories CategoriesManager
	reviews    ReviewsManager
}

func New(repo Repository, categories CategoriesManager, reviews ReviewsManager) *Service {
	return &Service{
		repo:       repo,
		categories: categories,
		reviews:    reviews,
	}
}

func (s *Service) GetDashboardSummary(ctx context.Context) (admindto.DashboardSummaryResponse, error) {
	summary, err := s.repo.GetDashboardSummary(ctx)
	if err != nil {
		return admindto.DashboardSummaryResponse{}, fmt.Errorf("get dashboard summary: %w", err)
	}

	return admindto.DashboardSummaryResponse{
		TotalUsers:             summary.TotalUsers,
		TotalTradies:           summary.TotalTradies,
		TotalJobs:              summary.TotalJobs,
		TotalReviews:           summary.TotalReviews,
		PendingVerifications:   summary.PendingVerifications,
		FeaturedTradies:        summary.FeaturedTradies,
		PublishedReviews:       summary.PublishedReviews,
		HiddenOrFlaggedReviews: summary.HiddenOrFlaggedReviews,
	}, nil
}

func (s *Service) ListUsers(ctx context.Context, role string, page, pageSize int) (admindto.ListUsersResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	normalizedRole := strings.TrimSpace(strings.ToLower(role))
	if normalizedRole != "" && normalizedRole != "customer" && normalizedRole != "tradie" && normalizedRole != "admin" {
		return admindto.ListUsersResponse{}, ErrInvalidRole
	}

	items, total, err := s.repo.ListUsers(ctx, normalizedRole, page, pageSize)
	if err != nil {
		return admindto.ListUsersResponse{}, fmt.Errorf("list users: %w", err)
	}

	mapped := make([]admindto.AdminUserResponse, 0, len(items))
	for _, item := range items {
		mapped = append(mapped, toUserResponse(item))
	}

	return admindto.ListUsersResponse{
		Items:    mapped,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, nil
}

func (s *Service) GetUserByID(ctx context.Context, userID int64) (admindto.AdminUserResponse, error) {
	item, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, adminrepo.ErrUserNotFound) {
			return admindto.AdminUserResponse{}, ErrUserNotFound
		}
		return admindto.AdminUserResponse{}, fmt.Errorf("get user by id: %w", err)
	}

	return toUserResponse(item), nil
}

func (s *Service) ListTradies(ctx context.Context, page, pageSize int) (admindto.ListTradiesResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	items, total, err := s.repo.ListTradies(ctx, page, pageSize)
	if err != nil {
		return admindto.ListTradiesResponse{}, fmt.Errorf("list tradies: %w", err)
	}

	mapped := make([]admindto.AdminTradieResponse, 0, len(items))
	for _, item := range items {
		mapped = append(mapped, toTradieResponse(item))
	}

	return admindto.ListTradiesResponse{
		Items:    mapped,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, nil
}

func (s *Service) VerifyTradie(ctx context.Context, adminUserID int64, tradieID string) (admindto.AdminTradieResponse, error) {
	return s.setTradieVerification(ctx, adminUserID, tradieID, "verified")
}

func (s *Service) RejectTradie(ctx context.Context, adminUserID int64, tradieID string) (admindto.AdminTradieResponse, error) {
	return s.setTradieVerification(ctx, adminUserID, tradieID, "rejected")
}

func (s *Service) FeatureTradie(ctx context.Context, adminUserID int64, tradieID string) (admindto.AdminTradieResponse, error) {
	normalizedTradieID := strings.TrimSpace(tradieID)
	if _, err := uuid.Parse(normalizedTradieID); err != nil {
		return admindto.AdminTradieResponse{}, ErrInvalidTradieID
	}

	item, err := s.repo.SetTradieFeatured(ctx, adminUserID, normalizedTradieID, true, "featured listing enabled")
	if err != nil {
		if errors.Is(err, adminrepo.ErrTradieNotFound) {
			return admindto.AdminTradieResponse{}, ErrTradieNotFound
		}
		return admindto.AdminTradieResponse{}, fmt.Errorf("feature tradie: %w", err)
	}

	return toTradieResponse(item), nil
}

func (s *Service) UnfeatureTradie(ctx context.Context, adminUserID int64, tradieID string) (admindto.AdminTradieResponse, error) {
	normalizedTradieID := strings.TrimSpace(tradieID)
	if _, err := uuid.Parse(normalizedTradieID); err != nil {
		return admindto.AdminTradieResponse{}, ErrInvalidTradieID
	}

	item, err := s.repo.SetTradieFeatured(ctx, adminUserID, normalizedTradieID, false, "featured listing disabled")
	if err != nil {
		if errors.Is(err, adminrepo.ErrTradieNotFound) {
			return admindto.AdminTradieResponse{}, ErrTradieNotFound
		}
		return admindto.AdminTradieResponse{}, fmt.Errorf("unfeature tradie: %w", err)
	}

	return toTradieResponse(item), nil
}

func (s *Service) ListJobs(ctx context.Context, page, pageSize int) (admindto.ListJobsResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	items, total, err := s.repo.ListJobs(ctx, page, pageSize)
	if err != nil {
		return admindto.ListJobsResponse{}, fmt.Errorf("list jobs: %w", err)
	}

	mapped := make([]admindto.AdminJobResponse, 0, len(items))
	for _, item := range items {
		mapped = append(mapped, toJobResponse(item))
	}

	return admindto.ListJobsResponse{
		Items:    mapped,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, nil
}

func (s *Service) GetJobByID(ctx context.Context, jobID string) (admindto.AdminJobResponse, error) {
	normalizedJobID := strings.TrimSpace(jobID)
	if _, err := uuid.Parse(normalizedJobID); err != nil {
		return admindto.AdminJobResponse{}, ErrInvalidJobID
	}

	item, err := s.repo.GetJobByID(ctx, normalizedJobID)
	if err != nil {
		if errors.Is(err, adminrepo.ErrJobNotFound) {
			return admindto.AdminJobResponse{}, ErrJobNotFound
		}
		return admindto.AdminJobResponse{}, fmt.Errorf("get job by id: %w", err)
	}

	return toJobResponse(item), nil
}

func (s *Service) ListReviews(ctx context.Context, status string, page, pageSize int) (reviewsdto.AdminListReviewsResponse, error) {
	result, err := s.reviews.ListAdminReviews(ctx, status, page, pageSize)
	if err != nil {
		return reviewsdto.AdminListReviewsResponse{}, fmt.Errorf("list admin reviews: %w", err)
	}
	return result, nil
}

func (s *Service) HideReview(ctx context.Context, adminUserID int64, reviewID string) (reviewsdto.ReviewResponse, error) {
	updated, err := s.reviews.HideReview(ctx, reviewID)
	if err != nil {
		return reviewsdto.ReviewResponse{}, fmt.Errorf("hide review: %w", err)
	}
	if logErr := s.repo.InsertAdminAction(ctx, adminUserID, "review.hide", "review", reviewID, "review hidden by admin"); logErr != nil {
		return reviewsdto.ReviewResponse{}, fmt.Errorf("audit hide review: %w", logErr)
	}
	return updated, nil
}

func (s *Service) PublishReview(ctx context.Context, adminUserID int64, reviewID string) (reviewsdto.ReviewResponse, error) {
	updated, err := s.reviews.PublishReview(ctx, reviewID)
	if err != nil {
		return reviewsdto.ReviewResponse{}, fmt.Errorf("publish review: %w", err)
	}
	if logErr := s.repo.InsertAdminAction(ctx, adminUserID, "review.publish", "review", reviewID, "review published by admin"); logErr != nil {
		return reviewsdto.ReviewResponse{}, fmt.Errorf("audit publish review: %w", logErr)
	}
	return updated, nil
}

func (s *Service) ListCategories(ctx context.Context, page, pageSize int) (admindto.CategoryListResponse, error) {
	result, err := s.categories.List(ctx, page, pageSize)
	if err != nil {
		return admindto.CategoryListResponse{}, fmt.Errorf("list categories: %w", err)
	}

	return admindto.CategoryListResponse{
		Items:    result.Items,
		Page:     result.Page,
		PageSize: result.PageSize,
		Total:    result.Total,
	}, nil
}

func (s *Service) CreateCategory(ctx context.Context, adminUserID int64, input categoriesdto.CreateCategoryRequest) (categoriesdto.CategoryResponse, error) {
	created, err := s.categories.Create(ctx, input)
	if err != nil {
		return categoriesdto.CategoryResponse{}, fmt.Errorf("create category: %w", err)
	}
	if logErr := s.repo.InsertAdminAction(ctx, adminUserID, "category.create", "category", strconv.FormatInt(created.ID, 10), "category created: "+created.Name); logErr != nil {
		return categoriesdto.CategoryResponse{}, fmt.Errorf("audit category create: %w", logErr)
	}
	return created, nil
}

func (s *Service) UpdateCategory(ctx context.Context, adminUserID int64, categoryID int64, input categoriesdto.UpdateCategoryRequest) (categoriesdto.CategoryResponse, error) {
	updated, err := s.categories.Update(ctx, categoryID, input)
	if err != nil {
		return categoriesdto.CategoryResponse{}, fmt.Errorf("update category: %w", err)
	}
	if logErr := s.repo.InsertAdminAction(ctx, adminUserID, "category.update", "category", strconv.FormatInt(updated.ID, 10), "category updated: "+updated.Name); logErr != nil {
		return categoriesdto.CategoryResponse{}, fmt.Errorf("audit category update: %w", logErr)
	}
	return updated, nil
}

func (s *Service) DeleteCategory(ctx context.Context, adminUserID int64, categoryID int64) error {
	if categoryID <= 0 {
		return ErrInvalidCategoryID
	}

	if err := s.categories.Delete(ctx, categoryID); err != nil {
		return fmt.Errorf("delete category: %w", err)
	}
	if err := s.repo.InsertAdminAction(ctx, adminUserID, "category.delete", "category", strconv.FormatInt(categoryID, 10), "category deleted by admin"); err != nil {
		return fmt.Errorf("audit category delete: %w", err)
	}

	return nil
}

func (s *Service) setTradieVerification(ctx context.Context, adminUserID int64, tradieID, status string) (admindto.AdminTradieResponse, error) {
	normalizedTradieID := strings.TrimSpace(tradieID)
	if _, err := uuid.Parse(normalizedTradieID); err != nil {
		return admindto.AdminTradieResponse{}, ErrInvalidTradieID
	}

	item, err := s.repo.SetTradieVerificationStatus(ctx, adminUserID, normalizedTradieID, status, "verification set to "+status)
	if err != nil {
		if errors.Is(err, adminrepo.ErrTradieNotFound) {
			return admindto.AdminTradieResponse{}, ErrTradieNotFound
		}
		return admindto.AdminTradieResponse{}, fmt.Errorf("set tradie verification: %w", err)
	}

	return toTradieResponse(item), nil
}

func toUserResponse(item model.UserSummary) admindto.AdminUserResponse {
	return admindto.AdminUserResponse{
		ID:        item.ID,
		Email:     item.Email,
		Role:      item.Role,
		CreatedAt: item.CreatedAt.UTC().Format(timestampLayout),
		UpdatedAt: item.UpdatedAt.UTC().Format(timestampLayout),
	}
}

func toTradieResponse(item model.TradieSummary) admindto.AdminTradieResponse {
	return admindto.AdminTradieResponse{
		ID:                 item.ID,
		UserID:             item.UserID,
		UserEmail:          item.UserEmail,
		BusinessName:       item.BusinessName,
		VerificationStatus: item.VerificationStatus,
		IsFeatured:         item.IsFeatured,
		Rating:             item.Rating,
		ReviewCount:        item.ReviewCount,
		CreatedAt:          item.CreatedAt.UTC().Format(timestampLayout),
		UpdatedAt:          item.UpdatedAt.UTC().Format(timestampLayout),
	}
}

func toJobResponse(item model.JobSummary) admindto.AdminJobResponse {
	return admindto.AdminJobResponse{
		ID:            item.ID,
		Title:         item.Title,
		CategoryID:    item.CategoryID,
		CategoryName:  item.CategoryName,
		CustomerID:    item.CustomerID,
		CustomerName:  item.CustomerName,
		CustomerEmail: item.CustomerEmail,
		Status:        item.Status,
		Suburb:        item.Suburb,
		Postcode:      item.Postcode,
		CreatedAt:     item.CreatedAt.UTC().Format(timestampLayout),
		UpdatedAt:     item.UpdatedAt.UTC().Format(timestampLayout),
	}
}
