package service

import "errors"

var (
	ErrTradieProfileNotFound   = errors.New("tradie profile not found")
	ErrCustomerProfileNotFound = errors.New("customer profile not found")
	ErrMatchNotFound           = errors.New("match not found")
	ErrJobNotFound             = errors.New("job not found")
	ErrQuoteNotFound           = errors.New("quote not found")
	ErrQuoteAlreadyExists      = errors.New("quote already exists")
	ErrQuoteDecisionNotAllowed = errors.New("quote decision not allowed")
	ErrJobNotOpen              = errors.New("job not open")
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
