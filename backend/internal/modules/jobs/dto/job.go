package dto

// CreateJobRequest defines payload for creating customer jobs.
type CreateJobRequest struct {
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	CategoryID    int64    `json:"category_id"`
	Urgency       string   `json:"urgency"`
	PreferredTime string   `json:"preferred_time"`
	Suburb        string   `json:"suburb"`
	Postcode      string   `json:"postcode"`
	BudgetMin     *float64 `json:"budget_min"`
	BudgetMax     *float64 `json:"budget_max"`
	PropertyType  string   `json:"property_type"`
}

// UpdateJobRequest defines payload for updating customer jobs.
type UpdateJobRequest struct {
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	CategoryID    int64    `json:"category_id"`
	Urgency       string   `json:"urgency"`
	PreferredTime string   `json:"preferred_time"`
	Suburb        string   `json:"suburb"`
	Postcode      string   `json:"postcode"`
	BudgetMin     *float64 `json:"budget_min"`
	BudgetMax     *float64 `json:"budget_max"`
	PropertyType  string   `json:"property_type"`
	Status        *string  `json:"status"`
}

// JobResponse defines API-safe job output shape.
type JobResponse struct {
	ID            string   `json:"id"`
	CustomerID    string   `json:"customer_id"`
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
	CreatedAt     string   `json:"created_at"`
	UpdatedAt     string   `json:"updated_at"`
}

// ListJobsResponse wraps paginated customer jobs.
type ListJobsResponse struct {
	Items    []JobResponse `json:"items"`
	Page     int           `json:"page"`
	PageSize int           `json:"page_size"`
	Total    int           `json:"total"`
}
