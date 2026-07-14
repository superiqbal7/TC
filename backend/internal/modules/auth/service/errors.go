package service

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidToken       = errors.New("invalid token")
)

// FieldError represents validation error details for client payload mapping.
type FieldError struct {
	Field   string
	Message string
}

// ValidationError carries field-level request validation issues.
type ValidationError struct {
	Items []FieldError
}

func (e ValidationError) Error() string {
	return "validation failed"
}

func newValidationError(items ...FieldError) error {
	return ValidationError{Items: items}
}

func wrapValidationError(err error, field, fallback string) error {
	if err == nil {
		return nil
	}
	return ValidationError{Items: []FieldError{{Field: field, Message: fmt.Sprintf("%s: %s", fallback, err.Error())}}}
}
