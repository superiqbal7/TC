package service

import "errors"

var (
	ErrPlannerDisabled = errors.New("maintenance planner is disabled")
	ErrPropertyNotFound = errors.New("property profile not found")
	ErrTaskNotFound = errors.New("maintenance task not found")
)

// FieldError represents request validation details.
type FieldError struct {
	Field   string
	Message string
}

// ValidationError groups validation errors.
type ValidationError struct {
	Items []FieldError
}

func (e ValidationError) Error() string {
	return "validation failed"
}
