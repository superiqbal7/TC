package dto

// QuoteComparisonItem is a customer-facing comparison row/card.
type QuoteComparisonItem struct {
	QuoteID             string   `json:"quote_id"`
	TradieID            string   `json:"tradie_id"`
	TradieName          string   `json:"tradie_name"`
	Price               float64  `json:"price"`
	Rating              float64  `json:"rating"`
	DistanceKM          float64  `json:"distance_km"`
	ResponseTimeMinutes int      `json:"response_time_minutes"`
	CompletionRate      float64  `json:"completion_rate"`
	Status              string   `json:"status"`
	Score               *float64 `json:"score,omitempty"`
	Insights            []string `json:"insights,omitempty"`
}

// QuoteComparisonResponse wraps quote analysis output for one job.
type QuoteComparisonResponse struct {
	Quotes             []QuoteComparisonItem `json:"quotes"`
	RecommendedQuoteID string                `json:"recommended_quote_id,omitempty"`
	ComparisonEnabled  bool                  `json:"comparison_enabled"`
}
