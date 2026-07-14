package service

import (
	"strings"

	"tradieconnect/backend/internal/modules/auth/dto"
)

const minimumPasswordLength = 8
const maximumEmailLength = 320
const maximumPasswordLength = 128

func validateRegisterRequest(input dto.RegisterRequest) error {
	items := make([]FieldError, 0, 3)

	email := normalizeEmail(input.Email)
	if email == "" {
		items = append(items, FieldError{Field: "email", Message: "email is required"})
	} else if len(email) > maximumEmailLength {
		items = append(items, FieldError{Field: "email", Message: "email must be 320 characters or fewer"})
	}

	if len(input.Password) < minimumPasswordLength {
		items = append(items, FieldError{Field: "password", Message: "password must be at least 8 characters"})
	}
	if len(input.Password) > maximumPasswordLength {
		items = append(items, FieldError{Field: "password", Message: "password must be 128 characters or fewer"})
	}

	if input.Role != "customer" && input.Role != "tradie" {
		items = append(items, FieldError{Field: "role", Message: "role must be either customer or tradie"})
	}

	if len(items) > 0 {
		return ValidationError{Items: items}
	}

	return nil
}

func validateLoginRequest(input dto.LoginRequest) error {
	items := make([]FieldError, 0, 2)

	email := normalizeEmail(input.Email)
	if email == "" {
		items = append(items, FieldError{Field: "email", Message: "email is required"})
	} else if len(email) > maximumEmailLength {
		items = append(items, FieldError{Field: "email", Message: "email must be 320 characters or fewer"})
	}

	if input.Password == "" {
		items = append(items, FieldError{Field: "password", Message: "password is required"})
	}
	if len(input.Password) > maximumPasswordLength {
		items = append(items, FieldError{Field: "password", Message: "password must be 128 characters or fewer"})
	}

	if len(items) > 0 {
		return ValidationError{Items: items}
	}

	return nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
