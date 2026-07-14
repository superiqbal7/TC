package service

import "errors"

var (
	ErrNoCategoriesConfigured = errors.New("no categories configured")
)

// FieldError represents a structured validation issue.
type FieldError struct {
	Field   string
	Message string
}

// ValidationError groups field-level issues for API transport.
type ValidationError struct {
	Items []FieldError
}

func (e ValidationError) Error() string {
	return "validation failed"
}
