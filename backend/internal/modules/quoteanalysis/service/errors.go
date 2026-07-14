package service

import "errors"

var (
	ErrCustomerProfileNotFound = errors.New("customer profile not found")
	ErrJobNotFound             = errors.New("job not found")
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
