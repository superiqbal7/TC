package service

import "errors"

var (
	ErrCategoryNotFound = errors.New("category not found")
	ErrCategoryConflict = errors.New("category already exists")
)

// FieldError represents field-level validation metadata.
type FieldError struct {
	Field   string
	Message string
}

// ValidationError groups payload validation issues.
type ValidationError struct {
	Items []FieldError
}

func (e ValidationError) Error() string {
	return "validation failed"
}
