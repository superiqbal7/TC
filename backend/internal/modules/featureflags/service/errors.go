package service

import "errors"

var (
	ErrFeatureFlagNotFound = errors.New("feature flag not found")
)

// FieldError represents structured validation details for client responses.
type FieldError struct {
	Field   string
	Message string
}

// ValidationError groups field-level errors.
type ValidationError struct {
	Items []FieldError
}

func (e ValidationError) Error() string {
	return "validation failed"
}
