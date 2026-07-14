package service

import (
	"strings"

	"tradieconnect/backend/internal/common/sanitize"
	"tradieconnect/backend/internal/modules/reviews/dto"
)

var allowedStatuses = map[string]struct{}{
	"published": {},
	"hidden":    {},
	"flagged":   {},
}

func validateCreateRequest(input dto.CreateReviewRequest) error {
	items := make([]FieldError, 0, 4)

	if strings.TrimSpace(input.JobID) == "" {
		items = append(items, FieldError{Field: "job_id", Message: "job id is required"})
	}
	if input.Rating < 1 || input.Rating > 5 {
		items = append(items, FieldError{Field: "rating", Message: "rating must be between 1 and 5"})
	}
	if len(strings.TrimSpace(input.Title)) > 120 {
		items = append(items, FieldError{Field: "title", Message: "title must be 120 characters or fewer"})
	}
	if len(strings.TrimSpace(input.Comment)) < 10 {
		items = append(items, FieldError{Field: "comment", Message: "comment must be at least 10 characters"})
	}
	if len(strings.TrimSpace(input.Comment)) > 2000 {
		items = append(items, FieldError{Field: "comment", Message: "comment must be 2000 characters or fewer"})
	}

	if len(items) > 0 {
		return ValidationError{Items: items}
	}

	return nil
}

func normalizeCreateInput(input dto.CreateReviewRequest) dto.CreateReviewRequest {
	return dto.CreateReviewRequest{
		JobID:   sanitize.PlainText(input.JobID),
		Rating:  input.Rating,
		Title:   sanitize.PlainText(input.Title),
		Comment: sanitize.PlainText(input.Comment),
	}
}

func validReviewStatus(status string) bool {
	_, ok := allowedStatuses[status]
	return ok
}
