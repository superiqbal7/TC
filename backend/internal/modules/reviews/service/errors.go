package service

import "errors"

var (
	ErrCustomerProfileNotFound = errors.New("customer profile not found")
	ErrJobNotFound             = errors.New("job not found")
	ErrTradieNotFound          = errors.New("tradie not found")
	ErrReviewNotFound          = errors.New("review not found")
	ErrReviewAlreadyExists     = errors.New("review already exists")
	ErrJobNotCompleted         = errors.New("job not completed")
	ErrReviewNotEligible       = errors.New("review not eligible")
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
