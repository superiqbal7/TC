package dto

// MatchStatus represents lifecycle state of a job match.
type MatchStatus string

const (
	MatchStatusSuggested MatchStatus = "suggested"
	MatchStatusViewed    MatchStatus = "viewed"
	MatchStatusQuoted    MatchStatus = "quoted"
	MatchStatusRejected  MatchStatus = "rejected"
)

// TradieSummaryResponse is used in customer match views.
type TradieSummaryResponse struct {
	ID           string  `json:"id"`
	BusinessName string  `json:"business_name"`
	Description  string  `json:"description"`
	Phone        string  `json:"phone"`
	Website      string  `json:"website"`
	Rating       float64 `json:"rating"`
}

// JobSummaryResponse is used in tradie match views.
type JobSummaryResponse struct {
	ID            string   `json:"id"`
	CategoryID    int64    `json:"category_id"`
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	Urgency       string   `json:"urgency"`
	PreferredTime string   `json:"preferred_time"`
	Suburb        string   `json:"suburb"`
	Postcode      string   `json:"postcode"`
	BudgetMin     *float64 `json:"budget_min"`
	BudgetMax     *float64 `json:"budget_max"`
	PropertyType  string   `json:"property_type"`
	Status        string   `json:"status"`
}

// ScoreBreakdownResponse captures weighted score components for transparency.
type ScoreBreakdownResponse struct {
	CategoryFit  int `json:"category_fit"`
	LocationFit  int `json:"location_fit"`
	RatingFit    int `json:"rating_fit"`
	ResponseFit  int `json:"response_fit"`
	Availability int `json:"availability_fit"`
	Verification int `json:"verification_fit"`
}

// CustomerJobMatchResponse represents customer-visible match output.
type CustomerJobMatchResponse struct {
	ID             string                 `json:"id"`
	JobID          string                 `json:"job_id"`
	TradieID       string                 `json:"tradie_id"`
	MatchScore     int                    `json:"match_score"`
	MatchReason    string                 `json:"match_reason"`
	LeadScore      int                    `json:"lead_score"`
	LeadReason     string                 `json:"lead_reason"`
	ScoreBreakdown ScoreBreakdownResponse `json:"score_breakdown"`
	RoutedAt       *string                `json:"routed_at,omitempty"`
	Status         MatchStatus            `json:"status"`
	CreatedAt      string                 `json:"created_at"`
	UpdatedAt      string                 `json:"updated_at"`
	Tradie         TradieSummaryResponse  `json:"tradie"`
}

// TradieJobMatchResponse represents tradie-visible match output.
type TradieJobMatchResponse struct {
	ID             string                 `json:"id"`
	JobID          string                 `json:"job_id"`
	TradieID       string                 `json:"tradie_id"`
	MatchScore     int                    `json:"match_score"`
	MatchReason    string                 `json:"match_reason"`
	LeadScore      int                    `json:"lead_score"`
	LeadReason     string                 `json:"lead_reason"`
	ScoreBreakdown ScoreBreakdownResponse `json:"score_breakdown"`
	RoutedAt       *string                `json:"routed_at,omitempty"`
	Status         MatchStatus            `json:"status"`
	CreatedAt      string                 `json:"created_at"`
	UpdatedAt      string                 `json:"updated_at"`
	Job            JobSummaryResponse     `json:"job"`
}

// CustomerJobMatchesResponse wraps customer job matches list.
type CustomerJobMatchesResponse struct {
	Items []CustomerJobMatchResponse `json:"items"`
}

// TradieMatchesResponse wraps tradie job matches list.
type TradieMatchesResponse struct {
	Items    []TradieJobMatchResponse `json:"items"`
	Page     int                      `json:"page"`
	PageSize int                      `json:"page_size"`
	Total    int                      `json:"total"`
}
