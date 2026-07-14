package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"tradieconnect/backend/internal/common/sanitize"
	"tradieconnect/backend/internal/modules/jobs/dto"
	"tradieconnect/backend/internal/modules/jobs/model"
	"tradieconnect/backend/internal/modules/jobs/repository"
)

const timestampLayout = "2006-01-02T15:04:05Z07:00"

// Repository defines persistence operations required by job posting service.
type Repository interface {
	GetCustomerProfileIDByUserID(ctx context.Context, userID int64) (string, error)
	CategoryExists(ctx context.Context, categoryID int64) (bool, error)
	Create(ctx context.Context, customerID string, input dto.CreateJobRequest) (model.Job, error)
	ListByCustomerID(ctx context.Context, customerID string, page, pageSize int) ([]model.Job, int, error)
	GetByIDAndCustomerID(ctx context.Context, jobID, customerID string) (model.Job, error)
	UpdateByIDAndCustomerID(ctx context.Context, jobID, customerID string, input dto.UpdateJobRequest) (model.Job, error)
}

// Matcher allows job service to trigger deterministic matching after job creation.
type Matcher interface {
	GenerateForJob(ctx context.Context, jobID string) error
}

// Service contains customer job posting business logic.
type Service struct {
	repo    Repository
	matcher Matcher
}

func New(repo Repository, matcher Matcher) *Service {
	return &Service{
		repo:    repo,
		matcher: matcher,
	}
}

func (s *Service) CreateJob(ctx context.Context, userID int64, input dto.CreateJobRequest) (dto.JobResponse, error) {
	normalized := normalizeCreateInput(input)
	if err := validateCreateRequest(normalized); err != nil {
		return dto.JobResponse{}, err
	}

	customerID, err := s.repo.GetCustomerProfileIDByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrCustomerProfileNotFound) {
			return dto.JobResponse{}, ErrCustomerProfileNotFound
		}
		return dto.JobResponse{}, fmt.Errorf("resolve customer profile: %w", err)
	}

	categoryExists, err := s.repo.CategoryExists(ctx, normalized.CategoryID)
	if err != nil {
		return dto.JobResponse{}, fmt.Errorf("validate category exists: %w", err)
	}
	if !categoryExists {
		return dto.JobResponse{}, ValidationError{Items: []FieldError{{
			Field:   "category_id",
			Message: "category does not exist",
		}}}
	}

	created, err := s.repo.Create(ctx, customerID, normalized)
	if err != nil {
		return dto.JobResponse{}, fmt.Errorf("create job: %w", err)
	}

	if s.matcher != nil {
		if err := s.matcher.GenerateForJob(ctx, created.ID); err != nil {
			// Lead routing must not block job creation. Matching gracefully degrades when downstream scoring fails.
			return toJobResponse(created), nil
		}
	}

	return toJobResponse(created), nil
}

func (s *Service) ListJobs(ctx context.Context, userID int64, page, pageSize int) (dto.ListJobsResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	customerID, err := s.repo.GetCustomerProfileIDByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrCustomerProfileNotFound) {
			return dto.ListJobsResponse{}, ErrCustomerProfileNotFound
		}
		return dto.ListJobsResponse{}, fmt.Errorf("resolve customer profile: %w", err)
	}

	items, total, err := s.repo.ListByCustomerID(ctx, customerID, page, pageSize)
	if err != nil {
		return dto.ListJobsResponse{}, fmt.Errorf("list jobs: %w", err)
	}

	mapped := make([]dto.JobResponse, 0, len(items))
	for _, item := range items {
		mapped = append(mapped, toJobResponse(item))
	}

	return dto.ListJobsResponse{
		Items:    mapped,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, nil
}

func (s *Service) GetJobByID(ctx context.Context, userID int64, jobID string) (dto.JobResponse, error) {
	if _, err := uuid.Parse(jobID); err != nil {
		return dto.JobResponse{}, ValidationError{Items: []FieldError{{
			Field:   "id",
			Message: "id must be a valid UUID",
		}}}
	}

	customerID, err := s.repo.GetCustomerProfileIDByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrCustomerProfileNotFound) {
			return dto.JobResponse{}, ErrCustomerProfileNotFound
		}
		return dto.JobResponse{}, fmt.Errorf("resolve customer profile: %w", err)
	}

	job, err := s.repo.GetByIDAndCustomerID(ctx, jobID, customerID)
	if err != nil {
		if errors.Is(err, repository.ErrJobNotFound) {
			return dto.JobResponse{}, ErrJobNotFound
		}
		return dto.JobResponse{}, fmt.Errorf("get job by id: %w", err)
	}

	return toJobResponse(job), nil
}

func (s *Service) UpdateJob(ctx context.Context, userID int64, jobID string, input dto.UpdateJobRequest) (dto.JobResponse, error) {
	if _, err := uuid.Parse(jobID); err != nil {
		return dto.JobResponse{}, ValidationError{Items: []FieldError{{
			Field:   "id",
			Message: "id must be a valid UUID",
		}}}
	}

	normalized := normalizeUpdateInput(input)
	if err := validateUpdateRequest(normalized); err != nil {
		return dto.JobResponse{}, err
	}

	customerID, err := s.repo.GetCustomerProfileIDByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrCustomerProfileNotFound) {
			return dto.JobResponse{}, ErrCustomerProfileNotFound
		}
		return dto.JobResponse{}, fmt.Errorf("resolve customer profile: %w", err)
	}

	existing, err := s.repo.GetByIDAndCustomerID(ctx, jobID, customerID)
	if err != nil {
		if errors.Is(err, repository.ErrJobNotFound) {
			return dto.JobResponse{}, ErrJobNotFound
		}
		return dto.JobResponse{}, fmt.Errorf("load existing job: %w", err)
	}

	if existing.Status != "open" {
		return dto.JobResponse{}, ErrJobNotEditable
	}

	categoryExists, err := s.repo.CategoryExists(ctx, normalized.CategoryID)
	if err != nil {
		return dto.JobResponse{}, fmt.Errorf("validate category exists: %w", err)
	}
	if !categoryExists {
		return dto.JobResponse{}, ValidationError{Items: []FieldError{{
			Field:   "category_id",
			Message: "category does not exist",
		}}}
	}

	if normalized.Status == nil {
		normalized.Status = &existing.Status
	}

	updated, err := s.repo.UpdateByIDAndCustomerID(ctx, jobID, customerID, normalized)
	if err != nil {
		if errors.Is(err, repository.ErrJobNotFound) {
			return dto.JobResponse{}, ErrJobNotFound
		}
		return dto.JobResponse{}, fmt.Errorf("update job: %w", err)
	}

	return toJobResponse(updated), nil
}

func normalizeCreateInput(input dto.CreateJobRequest) dto.CreateJobRequest {
	return dto.CreateJobRequest{
		Title:         sanitize.PlainText(input.Title),
		Description:   sanitize.PlainText(input.Description),
		CategoryID:    input.CategoryID,
		Urgency:       strings.TrimSpace(input.Urgency),
		PreferredTime: sanitize.PlainText(input.PreferredTime),
		Suburb:        sanitize.PlainText(input.Suburb),
		Postcode:      sanitize.PlainText(input.Postcode),
		BudgetMin:     input.BudgetMin,
		BudgetMax:     input.BudgetMax,
		PropertyType:  strings.TrimSpace(input.PropertyType),
	}
}

func normalizeUpdateInput(input dto.UpdateJobRequest) dto.UpdateJobRequest {
	var status *string
	if input.Status != nil {
		trimmed := strings.TrimSpace(*input.Status)
		status = &trimmed
	}

	return dto.UpdateJobRequest{
		Title:         sanitize.PlainText(input.Title),
		Description:   sanitize.PlainText(input.Description),
		CategoryID:    input.CategoryID,
		Urgency:       strings.TrimSpace(input.Urgency),
		PreferredTime: sanitize.PlainText(input.PreferredTime),
		Suburb:        sanitize.PlainText(input.Suburb),
		Postcode:      sanitize.PlainText(input.Postcode),
		BudgetMin:     input.BudgetMin,
		BudgetMax:     input.BudgetMax,
		PropertyType:  strings.TrimSpace(input.PropertyType),
		Status:        status,
	}
}

func toJobResponse(job model.Job) dto.JobResponse {
	var budgetMin *float64
	if job.BudgetMin.Valid {
		value := job.BudgetMin.Float64
		budgetMin = &value
	}

	var budgetMax *float64
	if job.BudgetMax.Valid {
		value := job.BudgetMax.Float64
		budgetMax = &value
	}

	return dto.JobResponse{
		ID:            job.ID,
		CustomerID:    job.CustomerID,
		CategoryID:    job.CategoryID,
		Title:         job.Title,
		Description:   job.Description,
		Urgency:       job.Urgency,
		PreferredTime: job.PreferredTime,
		Suburb:        job.Suburb,
		Postcode:      job.Postcode,
		BudgetMin:     budgetMin,
		BudgetMax:     budgetMax,
		PropertyType:  job.PropertyType,
		Status:        job.Status,
		CreatedAt:     job.CreatedAt.UTC().Format(timestampLayout),
		UpdatedAt:     job.UpdatedAt.UTC().Format(timestampLayout),
	}
}
