package service

// FieldError describes a single request validation issue.
type FieldError struct {
	Field   string
	Message string
}

// ValidationError aggregates request validation issues.
type ValidationError struct {
	Items []FieldError
}

func (e ValidationError) Error() string {
	return "validation failed"
}
