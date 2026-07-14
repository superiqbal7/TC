package dto

// QuoteStatus represents lifecycle state of a quote.
type QuoteStatus string

const (
	QuoteStatusSubmitted QuoteStatus = "submitted"
	QuoteStatusAccepted  QuoteStatus = "accepted"
	QuoteStatusRejected  QuoteStatus = "rejected"
	QuoteStatusWithdrawn QuoteStatus = "withdrawn"
)

// SubmitQuoteRequest defines payload for tradie quote submission.
type SubmitQuoteRequest struct {
	Amount            float64 `json:"amount"`
	Message           string  `json:"message"`
	EstimatedTimeline string  `json:"estimated_timeline"`
}

// QuoteResponse defines API-safe quote output shape.
type QuoteResponse struct {
	ID                 string      `json:"id"`
	JobID              string      `json:"job_id"`
	TradieID           string      `json:"tradie_id"`
	Amount             float64     `json:"amount"`
	Message            string      `json:"message"`
	EstimatedTimeline  string      `json:"estimated_timeline"`
	Status             QuoteStatus `json:"status"`
	CreatedAt          string      `json:"created_at"`
	UpdatedAt          string      `json:"updated_at"`
	TradieBusinessName string      `json:"tradie_business_name,omitempty"`
	TradieRating       float64     `json:"tradie_rating,omitempty"`
}

// ListJobQuotesResponse wraps quote list for a customer job.
type ListJobQuotesResponse struct {
	Items []QuoteResponse `json:"items"`
}
