package dto

// DiagnoseImageResponse contains advisory diagnosis output for a single uploaded image.
type DiagnoseImageResponse struct {
	JobID                  string   `json:"job_id"`
	ImageKey               string   `json:"image_key"`
	ImageURL               string   `json:"image_url,omitempty"`
	PossibleIssues         []string `json:"possible_issues"`
	RecommendedTrades      []string `json:"recommended_trades"`
	RecommendedCategoryIDs []int64  `json:"recommended_category_ids,omitempty"`
	Confidence             float64  `json:"confidence"`
	AnalysisStatus         string   `json:"analysis_status"`
	Message                string   `json:"message"`
	AnalysisEnabled        bool     `json:"analysis_enabled"`
	AdvisoryOnly           bool     `json:"advisory_only"`
}
