package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"tradieconnect/backend/internal/modules/reviews/dto"
	"tradieconnect/backend/internal/modules/reviews/model"
	"tradieconnect/backend/internal/modules/reviews/repository"
)

const timestampLayout = "2006-01-02T15:04:05Z07:00"

// Repository defines persistence operations required by review service.
type Repository interface {
	GetCustomerProfileIDByUserID(ctx context.Context, userID int64) (string, error)
	GetReviewContext(ctx context.Context, jobID, customerID string) (model.ReviewContext, error)
	GetByJobCustomerTradieID(ctx context.Context, jobID, customerID, tradieID string) (model.Review, error)
	Create(ctx context.Context, customerID, tradieID string, input dto.CreateReviewRequest) (model.Review, error)
	TradieExists(ctx context.Context, tradieID string) (bool, error)
	ListPublishedByTradieID(ctx context.Context, tradieID string, page, pageSize int) ([]model.Review, int, error)
	GetRatingSummaryByTradieID(ctx context.Context, tradieID string) (model.RatingSummary, error)
	ListForAdmin(ctx context.Context, status string, page, pageSize int) ([]model.Review, int, error)
	UpdateStatus(ctx context.Context, reviewID, status string) (model.Review, error)
}

// Service contains review creation, moderation, and rating summary rules.
type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateReview(ctx context.Context, userID int64, input dto.CreateReviewRequest) (dto.ReviewResponse, error) {
	normalized := normalizeCreateInput(input)
	if err := validateCreateRequest(normalized); err != nil {
		return dto.ReviewResponse{}, err
	}

	if _, err := uuid.Parse(normalized.JobID); err != nil {
		return dto.ReviewResponse{}, ValidationError{Items: []FieldError{{
			Field:   "job_id",
			Message: "job id must be a valid UUID",
		}}}
	}

	customerID, err := s.repo.GetCustomerProfileIDByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrCustomerProfileNotFound) {
			return dto.ReviewResponse{}, ErrCustomerProfileNotFound
		}
		return dto.ReviewResponse{}, fmt.Errorf("resolve customer profile: %w", err)
	}

	ctxReview, err := s.repo.GetReviewContext(ctx, normalized.JobID, customerID)
	if err != nil {
		if errors.Is(err, repository.ErrJobNotFound) {
			return dto.ReviewResponse{}, ErrJobNotFound
		}
		return dto.ReviewResponse{}, fmt.Errorf("load review context: %w", err)
	}

	if ctxReview.JobStatus != "completed" {
		return dto.ReviewResponse{}, ErrJobNotCompleted
	}
	if !ctxReview.AcceptedTradieID.Valid || ctxReview.AcceptedTradieID.String == "" {
		return dto.ReviewResponse{}, ErrReviewNotEligible
	}

	tradieID := ctxReview.AcceptedTradieID.String
	_, err = s.repo.GetByJobCustomerTradieID(ctx, normalized.JobID, customerID, tradieID)
	if err == nil {
		return dto.ReviewResponse{}, ErrReviewAlreadyExists
	}
	if !errors.Is(err, repository.ErrReviewNotFound) {
		return dto.ReviewResponse{}, fmt.Errorf("check existing review: %w", err)
	}

	created, err := s.repo.Create(ctx, customerID, tradieID, normalized)
	if err != nil {
		if errors.Is(err, repository.ErrReviewConflict) {
			return dto.ReviewResponse{}, ErrReviewAlreadyExists
		}
		return dto.ReviewResponse{}, fmt.Errorf("create review: %w", err)
	}

	return toReviewResponse(created), nil
}

func (s *Service) GetMyReviewForJob(ctx context.Context, userID int64, jobID string) (dto.ReviewResponse, error) {
	if _, err := uuid.Parse(jobID); err != nil {
		return dto.ReviewResponse{}, ValidationError{Items: []FieldError{{
			Field:   "job_id",
			Message: "job id must be a valid UUID",
		}}}
	}

	customerID, err := s.repo.GetCustomerProfileIDByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrCustomerProfileNotFound) {
			return dto.ReviewResponse{}, ErrCustomerProfileNotFound
		}
		return dto.ReviewResponse{}, fmt.Errorf("resolve customer profile: %w", err)
	}

	ctxReview, err := s.repo.GetReviewContext(ctx, jobID, customerID)
	if err != nil {
		if errors.Is(err, repository.ErrJobNotFound) {
			return dto.ReviewResponse{}, ErrJobNotFound
		}
		return dto.ReviewResponse{}, fmt.Errorf("load review context: %w", err)
	}
	if !ctxReview.AcceptedTradieID.Valid || ctxReview.AcceptedTradieID.String == "" {
		return dto.ReviewResponse{}, ErrReviewNotEligible
	}

	review, err := s.repo.GetByJobCustomerTradieID(ctx, jobID, customerID, ctxReview.AcceptedTradieID.String)
	if err != nil {
		if errors.Is(err, repository.ErrReviewNotFound) {
			return dto.ReviewResponse{}, ErrReviewNotFound
		}
		return dto.ReviewResponse{}, fmt.Errorf("get my review for job: %w", err)
	}

	return toReviewResponse(review), nil
}

func (s *Service) ListTradieReviews(ctx context.Context, tradieID string, page, pageSize int) (dto.TradieReviewsResponse, error) {
	if _, err := uuid.Parse(tradieID); err != nil {
		return dto.TradieReviewsResponse{}, ValidationError{Items: []FieldError{{
			Field:   "tradie_id",
			Message: "tradie id must be a valid UUID",
		}}}
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	exists, err := s.repo.TradieExists(ctx, tradieID)
	if err != nil {
		return dto.TradieReviewsResponse{}, fmt.Errorf("check tradie exists: %w", err)
	}
	if !exists {
		return dto.TradieReviewsResponse{}, ErrTradieNotFound
	}

	items, total, err := s.repo.ListPublishedByTradieID(ctx, tradieID, page, pageSize)
	if err != nil {
		return dto.TradieReviewsResponse{}, fmt.Errorf("list tradie reviews: %w", err)
	}

	mapped := make([]dto.ReviewResponse, 0, len(items))
	for _, item := range items {
		mapped = append(mapped, toReviewResponse(item))
	}

	return dto.TradieReviewsResponse{
		Items:    mapped,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, nil
}

func (s *Service) GetTradieRatingSummary(ctx context.Context, tradieID string) (dto.TradieRatingSummaryResponse, error) {
	if _, err := uuid.Parse(tradieID); err != nil {
		return dto.TradieRatingSummaryResponse{}, ValidationError{Items: []FieldError{{
			Field:   "tradie_id",
			Message: "tradie id must be a valid UUID",
		}}}
	}

	exists, err := s.repo.TradieExists(ctx, tradieID)
	if err != nil {
		return dto.TradieRatingSummaryResponse{}, fmt.Errorf("check tradie exists: %w", err)
	}
	if !exists {
		return dto.TradieRatingSummaryResponse{}, ErrTradieNotFound
	}

	summary, err := s.repo.GetRatingSummaryByTradieID(ctx, tradieID)
	if err != nil {
		return dto.TradieRatingSummaryResponse{}, fmt.Errorf("get tradie rating summary: %w", err)
	}

	return dto.TradieRatingSummaryResponse{
		TradieID:      summary.TradieID,
		AverageRating: summary.AverageRating,
		ReviewCount:   summary.ReviewCount,
	}, nil
}

func (s *Service) ListAdminReviews(ctx context.Context, status string, page, pageSize int) (dto.AdminListReviewsResponse, error) {
	if status != "" && !validReviewStatus(status) {
		return dto.AdminListReviewsResponse{}, ValidationError{Items: []FieldError{{
			Field:   "status",
			Message: "status must be one of: published, hidden, flagged",
		}}}
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	items, total, err := s.repo.ListForAdmin(ctx, status, page, pageSize)
	if err != nil {
		return dto.AdminListReviewsResponse{}, fmt.Errorf("list admin reviews: %w", err)
	}

	mapped := make([]dto.ReviewResponse, 0, len(items))
	for _, item := range items {
		mapped = append(mapped, toReviewResponse(item))
	}

	return dto.AdminListReviewsResponse{
		Items:    mapped,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, nil
}

func (s *Service) HideReview(ctx context.Context, reviewID string) (dto.ReviewResponse, error) {
	return s.setReviewStatus(ctx, reviewID, string(dto.ReviewStatusHidden))
}

func (s *Service) PublishReview(ctx context.Context, reviewID string) (dto.ReviewResponse, error) {
	return s.setReviewStatus(ctx, reviewID, string(dto.ReviewStatusPublished))
}

func (s *Service) setReviewStatus(ctx context.Context, reviewID, status string) (dto.ReviewResponse, error) {
	if _, err := uuid.Parse(reviewID); err != nil {
		return dto.ReviewResponse{}, ValidationError{Items: []FieldError{{
			Field:   "id",
			Message: "id must be a valid UUID",
		}}}
	}

	updated, err := s.repo.UpdateStatus(ctx, reviewID, status)
	if err != nil {
		if errors.Is(err, repository.ErrReviewNotFound) {
			return dto.ReviewResponse{}, ErrReviewNotFound
		}
		return dto.ReviewResponse{}, fmt.Errorf("update review status: %w", err)
	}

	return toReviewResponse(updated), nil
}

func toReviewResponse(item model.Review) dto.ReviewResponse {
	status := dto.ReviewStatusPublished
	if validReviewStatus(item.Status) {
		status = dto.ReviewStatus(item.Status)
	}

	return dto.ReviewResponse{
		ID:             item.ID,
		JobID:          item.JobID,
		CustomerID:     item.CustomerID,
		TradieID:       item.TradieID,
		Rating:         item.Rating,
		Title:          item.Title,
		Comment:        item.Comment,
		Status:         status,
		ReviewerName:   item.ReviewerName,
		TradieBusiness: item.TradieBusiness,
		JobTitle:       item.JobTitle,
		CreatedAt:      item.CreatedAt.UTC().Format(timestampLayout),
		UpdatedAt:      item.UpdatedAt.UTC().Format(timestampLayout),
	}
}
