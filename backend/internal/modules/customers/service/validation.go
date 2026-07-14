package service

import (
	"strings"

	"tradieconnect/backend/internal/modules/customers/dto"
)

func validateUpsertRequest(input dto.UpsertProfileRequest) error {
	items := make([]FieldError, 0, 5)

	if strings.TrimSpace(input.FirstName) == "" {
		items = append(items, FieldError{Field: "first_name", Message: "first name is required"})
	}
	if len(strings.TrimSpace(input.FirstName)) > 80 {
		items = append(items, FieldError{Field: "first_name", Message: "first name must be 80 characters or fewer"})
	}

	if strings.TrimSpace(input.LastName) == "" {
		items = append(items, FieldError{Field: "last_name", Message: "last name is required"})
	}
	if len(strings.TrimSpace(input.LastName)) > 80 {
		items = append(items, FieldError{Field: "last_name", Message: "last name must be 80 characters or fewer"})
	}

	if len(strings.TrimSpace(input.Phone)) > 30 {
		items = append(items, FieldError{Field: "phone", Message: "phone must be 30 characters or fewer"})
	}
	if len(strings.TrimSpace(input.Suburb)) > 120 {
		items = append(items, FieldError{Field: "suburb", Message: "suburb must be 120 characters or fewer"})
	}
	if len(strings.TrimSpace(input.Postcode)) > 12 {
		items = append(items, FieldError{Field: "postcode", Message: "postcode must be 12 characters or fewer"})
	}

	if len(items) > 0 {
		return ValidationError{Items: items}
	}

	return nil
}
