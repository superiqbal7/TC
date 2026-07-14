package service

import (
	"context"
	"errors"
	"fmt"

	"tradieconnect/backend/internal/common/sanitize"
	"tradieconnect/backend/internal/modules/categories/dto"
	"tradieconnect/backend/internal/modules/categories/model"
	"tradieconnect/backend/internal/modules/categories/repository"
)

const timestampLayout = "2006-01-02T15:04:05Z07:00"

// Repository defines category persistence contract required by service workflows.
type Repository interface {
	Create(ctx context.Context, name, slug, description string) (model.Category, error)
	Update(ctx context.Context, id int64, name, slug, description string) (model.Category, error)
	Delete(ctx context.Context, id int64) error
	GetByID(ctx context.Context, id int64) (model.Category, error)
	GetBySlug(ctx context.Context, slug string) (model.Category, error)
	List(ctx context.Context, page, pageSize int) ([]model.Category, int, error)
}

// Service owns category business logic.
type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, page, pageSize int) (dto.ListCategoriesResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	categories, total, err := s.repo.List(ctx, page, pageSize)
	if err != nil {
		return dto.ListCategoriesResponse{}, fmt.Errorf("list categories: %w", err)
	}

	items := make([]dto.CategoryResponse, 0, len(categories))
	for _, category := range categories {
		items = append(items, toCategoryResponse(category))
	}

	return dto.ListCategoriesResponse{
		Items:    items,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (dto.CategoryResponse, error) {
	category, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrCategoryNotFound) {
			return dto.CategoryResponse{}, ErrCategoryNotFound
		}
		return dto.CategoryResponse{}, fmt.Errorf("get category by id: %w", err)
	}

	return toCategoryResponse(category), nil
}

func (s *Service) Create(ctx context.Context, input dto.CreateCategoryRequest) (dto.CategoryResponse, error) {
	if err := validateCreateRequest(input); err != nil {
		return dto.CategoryResponse{}, err
	}

	name := sanitize.PlainText(input.Name)
	description := sanitize.PlainText(input.Description)
	slug := generateSlug(name)
	if slug == "" {
		return dto.CategoryResponse{}, ValidationError{Items: []FieldError{{
			Field:   "name",
			Message: "name must include letters or numbers",
		}}}
	}

	created, err := s.repo.Create(ctx, name, slug, description)
	if err != nil {
		if errors.Is(err, repository.ErrCategoryConflict) {
			return dto.CategoryResponse{}, ErrCategoryConflict
		}
		return dto.CategoryResponse{}, fmt.Errorf("create category: %w", err)
	}

	return toCategoryResponse(created), nil
}

func (s *Service) Update(ctx context.Context, id int64, input dto.UpdateCategoryRequest) (dto.CategoryResponse, error) {
	if err := validateUpdateRequest(id, input); err != nil {
		return dto.CategoryResponse{}, err
	}

	name := sanitize.PlainText(input.Name)
	description := sanitize.PlainText(input.Description)
	slug := generateSlug(name)
	if slug == "" {
		return dto.CategoryResponse{}, ValidationError{Items: []FieldError{{
			Field:   "name",
			Message: "name must include letters or numbers",
		}}}
	}

	updated, err := s.repo.Update(ctx, id, name, slug, description)
	if err != nil {
		if errors.Is(err, repository.ErrCategoryNotFound) {
			return dto.CategoryResponse{}, ErrCategoryNotFound
		}
		if errors.Is(err, repository.ErrCategoryConflict) {
			return dto.CategoryResponse{}, ErrCategoryConflict
		}
		return dto.CategoryResponse{}, fmt.Errorf("update category: %w", err)
	}

	return toCategoryResponse(updated), nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return ValidationError{Items: []FieldError{{
			Field:   "id",
			Message: "id must be a positive integer",
		}}}
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, repository.ErrCategoryNotFound) {
			return ErrCategoryNotFound
		}
		return fmt.Errorf("delete category: %w", err)
	}

	return nil
}

func toCategoryResponse(category model.Category) dto.CategoryResponse {
	return dto.CategoryResponse{
		ID:          category.ID,
		Name:        category.Name,
		Slug:        category.Slug,
		Description: category.Description,
		CreatedAt:   category.CreatedAt.UTC().Format(timestampLayout),
		UpdatedAt:   category.UpdatedAt.UTC().Format(timestampLayout),
	}
}
