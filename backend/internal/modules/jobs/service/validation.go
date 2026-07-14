package service

import (
	"strings"

	"tradieconnect/backend/internal/modules/jobs/dto"
)

var (
	allowedUrgencies = map[string]struct{}{
		"urgent":      {},
		"within_week": {},
		"flexible":    {},
	}
	allowedPropertyTypes = map[string]struct{}{
		"house":      {},
		"apartment":  {},
		"commercial": {},
		"other":      {},
	}
	allowedStatuses = map[string]struct{}{
		"open":      {},
		"cancelled": {},
		"completed": {},
	}
)

func validateCreateRequest(input dto.CreateJobRequest) error {
	items := make([]FieldError, 0, 8)

	if strings.TrimSpace(input.Title) == "" {
		items = append(items, FieldError{Field: "title", Message: "title is required"})
	}
	if len(strings.TrimSpace(input.Title)) > 160 {
		items = append(items, FieldError{Field: "title", Message: "title must be 160 characters or fewer"})
	}
	if strings.TrimSpace(input.Description) == "" {
		items = append(items, FieldError{Field: "description", Message: "description is required"})
	}
	if len(strings.TrimSpace(input.Description)) > 4000 {
		items = append(items, FieldError{Field: "description", Message: "description must be 4000 characters or fewer"})
	}
	if input.CategoryID <= 0 {
		items = append(items, FieldError{Field: "category_id", Message: "category id is required"})
	}
	if _, ok := allowedUrgencies[input.Urgency]; !ok {
		items = append(items, FieldError{Field: "urgency", Message: "urgency must be one of: urgent, within_week, flexible"})
	}
	if strings.TrimSpace(input.Suburb) == "" {
		items = append(items, FieldError{Field: "suburb", Message: "suburb is required"})
	}
	if len(strings.TrimSpace(input.Suburb)) > 120 {
		items = append(items, FieldError{Field: "suburb", Message: "suburb must be 120 characters or fewer"})
	}
	if strings.TrimSpace(input.Postcode) == "" {
		items = append(items, FieldError{Field: "postcode", Message: "postcode is required"})
	}
	if len(strings.TrimSpace(input.Postcode)) > 12 {
		items = append(items, FieldError{Field: "postcode", Message: "postcode must be 12 characters or fewer"})
	}
	if len(strings.TrimSpace(input.PreferredTime)) > 255 {
		items = append(items, FieldError{Field: "preferred_time", Message: "preferred time must be 255 characters or fewer"})
	}
	if _, ok := allowedPropertyTypes[input.PropertyType]; !ok {
		items = append(items, FieldError{Field: "property_type", Message: "property type must be one of: house, apartment, commercial, other"})
	}

	validateBudgetRange(input.BudgetMin, input.BudgetMax, &items)

	if len(items) > 0 {
		return ValidationError{Items: items}
	}

	return nil
}

func validateUpdateRequest(input dto.UpdateJobRequest) error {
	items := make([]FieldError, 0, 10)

	if strings.TrimSpace(input.Title) == "" {
		items = append(items, FieldError{Field: "title", Message: "title is required"})
	}
	if len(strings.TrimSpace(input.Title)) > 160 {
		items = append(items, FieldError{Field: "title", Message: "title must be 160 characters or fewer"})
	}
	if strings.TrimSpace(input.Description) == "" {
		items = append(items, FieldError{Field: "description", Message: "description is required"})
	}
	if len(strings.TrimSpace(input.Description)) > 4000 {
		items = append(items, FieldError{Field: "description", Message: "description must be 4000 characters or fewer"})
	}
	if input.CategoryID <= 0 {
		items = append(items, FieldError{Field: "category_id", Message: "category id is required"})
	}
	if _, ok := allowedUrgencies[input.Urgency]; !ok {
		items = append(items, FieldError{Field: "urgency", Message: "urgency must be one of: urgent, within_week, flexible"})
	}
	if strings.TrimSpace(input.Suburb) == "" {
		items = append(items, FieldError{Field: "suburb", Message: "suburb is required"})
	}
	if len(strings.TrimSpace(input.Suburb)) > 120 {
		items = append(items, FieldError{Field: "suburb", Message: "suburb must be 120 characters or fewer"})
	}
	if strings.TrimSpace(input.Postcode) == "" {
		items = append(items, FieldError{Field: "postcode", Message: "postcode is required"})
	}
	if len(strings.TrimSpace(input.Postcode)) > 12 {
		items = append(items, FieldError{Field: "postcode", Message: "postcode must be 12 characters or fewer"})
	}
	if len(strings.TrimSpace(input.PreferredTime)) > 255 {
		items = append(items, FieldError{Field: "preferred_time", Message: "preferred time must be 255 characters or fewer"})
	}
	if _, ok := allowedPropertyTypes[input.PropertyType]; !ok {
		items = append(items, FieldError{Field: "property_type", Message: "property type must be one of: house, apartment, commercial, other"})
	}

	if input.Status != nil {
		if _, ok := allowedStatuses[*input.Status]; !ok {
			items = append(items, FieldError{Field: "status", Message: "status must be one of: open, cancelled, completed"})
		}
	}

	validateBudgetRange(input.BudgetMin, input.BudgetMax, &items)

	if len(items) > 0 {
		return ValidationError{Items: items}
	}

	return nil
}

func validateBudgetRange(min, max *float64, items *[]FieldError) {
	if min != nil && *min < 0 {
		*items = append(*items, FieldError{Field: "budget_min", Message: "budget min must be greater than or equal to 0"})
	}
	if max != nil && *max < 0 {
		*items = append(*items, FieldError{Field: "budget_max", Message: "budget max must be greater than or equal to 0"})
	}
	if min != nil && max != nil && *max < *min {
		*items = append(*items, FieldError{Field: "budget_max", Message: "budget max must not be less than budget min"})
	}
}
