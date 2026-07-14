package service

import "errors"

var (
	ErrTradieProfileNotFound = errors.New("tradie profile not found")
	ErrTradieProfileConflict = errors.New("tradie profile conflict")
)

// FieldError represents payload validation details.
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
