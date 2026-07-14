package service

import (
	"strings"

	"tradieconnect/backend/internal/modules/quotes/dto"
)

var (
	allowedQuoteStatuses = map[string]struct{}{
		"submitted": {},
		"accepted":  {},
		"rejected":  {},
		"withdrawn": {},
	}
)

func validateSubmitRequest(input dto.SubmitQuoteRequest) error {
	items := make([]FieldError, 0, 3)

	if input.Amount <= 0 {
		items = append(items, FieldError{Field: "amount", Message: "amount must be greater than 0"})
	}
	if strings.TrimSpace(input.EstimatedTimeline) == "" {
		items = append(items, FieldError{Field: "estimated_timeline", Message: "estimated timeline is required"})
	}
	if len(strings.TrimSpace(input.EstimatedTimeline)) > 255 {
		items = append(items, FieldError{Field: "estimated_timeline", Message: "estimated timeline must be 255 characters or fewer"})
	}
	if len(strings.TrimSpace(input.Message)) > 2000 {
		items = append(items, FieldError{Field: "message", Message: "message must be 2000 characters or fewer"})
	}

	if len(items) > 0 {
		return ValidationError{Items: items}
	}

	return nil
}

func isQuoteStatus(status string) bool {
	_, ok := allowedQuoteStatuses[status]
	return ok
}
