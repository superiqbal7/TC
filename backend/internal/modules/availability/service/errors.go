package service

import "errors"

var (
	ErrCategoryNotFound = errors.New("category not found")
)

// FieldError represents validation details.
type FieldError struct {
	Field   string
	Message string
}

// ValidationError groups request validation errors.
type ValidationError struct {
	Items []FieldError
}

func (e ValidationError) Error() string {
	return "validation failed"
}
