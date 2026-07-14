package service

import "errors"

var (
	ErrCustomerProfileNotFound = errors.New("customer profile not found")
	ErrCustomerProfileConflict = errors.New("customer profile conflict")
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
