package service

import "errors"

var (
	ErrCustomerProfileNotFound = errors.New("customer profile not found")
	ErrJobNotFound             = errors.New("job not found")
	ErrJobNotEditable          = errors.New("job not editable")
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
