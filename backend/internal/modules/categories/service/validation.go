package service

import (
	"strings"

	"tradieconnect/backend/internal/modules/categories/dto"
)

func validateCreateRequest(input dto.CreateCategoryRequest) error {
	items := make([]FieldError, 0, 2)
	name := strings.TrimSpace(input.Name)

	if name == "" {
		items = append(items, FieldError{Field: "name", Message: "name is required"})
	}
	if len(name) > 120 {
		items = append(items, FieldError{Field: "name", Message: "name must be 120 characters or fewer"})
	}
	if len(strings.TrimSpace(input.Description)) > 500 {
		items = append(items, FieldError{Field: "description", Message: "description must be 500 characters or fewer"})
	}

	if len(items) > 0 {
		return ValidationError{Items: items}
	}

	return nil
}

func validateUpdateRequest(id int64, input dto.UpdateCategoryRequest) error {
	items := make([]FieldError, 0, 3)
	if id <= 0 {
		items = append(items, FieldError{Field: "id", Message: "id must be a positive integer"})
	}

	name := strings.TrimSpace(input.Name)
	if name == "" {
		items = append(items, FieldError{Field: "name", Message: "name is required"})
	}
	if len(name) > 120 {
		items = append(items, FieldError{Field: "name", Message: "name must be 120 characters or fewer"})
	}
	if len(strings.TrimSpace(input.Description)) > 500 {
		items = append(items, FieldError{Field: "description", Message: "description must be 500 characters or fewer"})
	}

	if len(items) > 0 {
		return ValidationError{Items: items}
	}

	return nil
}
