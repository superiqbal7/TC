package dto

// LocationFilter echoes the location context used for availability queries.
type LocationFilter struct {
	Suburb   string `json:"suburb,omitempty"`
	Postcode string `json:"postcode,omitempty"`
}

// CategoryAvailabilityItem represents one category-level availability result.
type CategoryAvailabilityItem struct {
	CategoryID             int64    `json:"category_id"`
	CategoryName           string   `json:"category_name"`
	CategorySlug           string   `json:"category_slug"`
	AvailabilityLevel      string   `json:"availability_level"`
	AvailabilityScore      int      `json:"availability_score"`
	ActiveTradies          int      `json:"active_tradies"`
	RecentJobs             int      `json:"recent_jobs"`
	RecentQuotes           int      `json:"recent_quotes"`
	LeadAcceptanceRate     float64  `json:"lead_acceptance_rate"`
	JobCompletionRate      float64  `json:"job_completion_rate"`
	AverageResponseMinutes *float64 `json:"avg_response_minutes,omitempty"`
}

// CategoryAvailabilityResponse wraps category-level heatmap output.
type CategoryAvailabilityResponse struct {
	Enabled  bool                       `json:"enabled"`
	Location LocationFilter             `json:"location"`
	Items    []CategoryAvailabilityItem `json:"items"`
}

// SuburbAvailabilityItem represents one suburb/postcode availability result.
type SuburbAvailabilityItem struct {
	Suburb                 string   `json:"suburb"`
	Postcode               string   `json:"postcode"`
	AvailabilityLevel      string   `json:"availability_level"`
	AvailabilityScore      int      `json:"availability_score"`
	ActiveTradies          int      `json:"active_tradies"`
	RecentJobs             int      `json:"recent_jobs"`
	RecentQuotes           int      `json:"recent_quotes"`
	LeadAcceptanceRate     float64  `json:"lead_acceptance_rate"`
	JobCompletionRate      float64  `json:"job_completion_rate"`
	AverageResponseMinutes *float64 `json:"avg_response_minutes,omitempty"`
}

// SuburbAvailabilityResponse wraps suburb-level heatmap output.
type SuburbAvailabilityResponse struct {
	Enabled  bool                     `json:"enabled"`
	Category string                   `json:"category,omitempty"`
	Items    []SuburbAvailabilityItem `json:"items"`
}

// AvailabilitySnapshotResponse provides one category/location availability snapshot.
type AvailabilitySnapshotResponse struct {
	Enabled                bool     `json:"enabled"`
	Location               string   `json:"location,omitempty"`
	Category               string   `json:"category,omitempty"`
	CategorySlug           string   `json:"category_slug,omitempty"`
	AvailabilityLevel      string   `json:"availability_level,omitempty"`
	AvailabilityScore      int      `json:"availability_score,omitempty"`
	ActiveTradies          int      `json:"active_tradies,omitempty"`
	RecentJobs             int      `json:"recent_jobs,omitempty"`
	RecentQuotes           int      `json:"recent_quotes,omitempty"`
	LeadAcceptanceRate     float64  `json:"lead_acceptance_rate,omitempty"`
	JobCompletionRate      float64  `json:"job_completion_rate,omitempty"`
	AverageResponseMinutes *float64 `json:"avg_response_minutes,omitempty"`
}
