package dto

// ReviewStatus represents review moderation state.
type ReviewStatus string

const (
	ReviewStatusPublished ReviewStatus = "published"
	ReviewStatusHidden    ReviewStatus = "hidden"
	ReviewStatusFlagged   ReviewStatus = "flagged"
)

// CreateReviewRequest defines payload for customer review submission.
type CreateReviewRequest struct {
	JobID   string `json:"job_id"`
	Rating  int    `json:"rating"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
}

// ReviewResponse defines API-safe review output shape.
type ReviewResponse struct {
	ID             string       `json:"id"`
	JobID          string       `json:"job_id"`
	CustomerID     string       `json:"customer_id"`
	TradieID       string       `json:"tradie_id"`
	Rating         int          `json:"rating"`
	Title          string       `json:"title"`
	Comment        string       `json:"comment"`
	Status         ReviewStatus `json:"status"`
	ReviewerName   string       `json:"reviewer_name,omitempty"`
	TradieBusiness string       `json:"tradie_business_name,omitempty"`
	JobTitle       string       `json:"job_title,omitempty"`
	CreatedAt      string       `json:"created_at"`
	UpdatedAt      string       `json:"updated_at"`
}

// TradieReviewsResponse wraps public tradie reviews with pagination.
type TradieReviewsResponse struct {
	Items    []ReviewResponse `json:"items"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
	Total    int              `json:"total"`
}

// TradieRatingSummaryResponse exposes tradie trust summary metrics.
type TradieRatingSummaryResponse struct {
	TradieID      string  `json:"tradie_id"`
	AverageRating float64 `json:"average_rating"`
	ReviewCount   int     `json:"review_count"`
}

// AdminListReviewsResponse wraps admin moderation review list.
type AdminListReviewsResponse struct {
	Items    []ReviewResponse `json:"items"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
	Total    int              `json:"total"`
}
