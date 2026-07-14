package dto

// CreatePropertyRequest creates a property profile for maintenance planning.
type CreatePropertyRequest struct {
	PropertyType string `json:"property_type"`
	Bedrooms     int    `json:"bedrooms"`
	Bathrooms    int    `json:"bathrooms"`
	YearBuilt    *int   `json:"year_built,omitempty"`
	Location     string `json:"location"`
}

// PropertyResponse represents one property profile.
type PropertyResponse struct {
	ID           string `json:"id"`
	UserID       int64  `json:"user_id"`
	PropertyType string `json:"property_type"`
	Bedrooms     int    `json:"bedrooms"`
	Bathrooms    int    `json:"bathrooms"`
	YearBuilt    *int   `json:"year_built,omitempty"`
	Location     string `json:"location"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

// PropertyListResponse wraps list of properties for current user.
type PropertyListResponse struct {
	Items []PropertyResponse `json:"items"`
}

// MaintenanceTaskResponse represents one maintenance task in timeline views.
type MaintenanceTaskResponse struct {
	ID                        string `json:"id"`
	PropertyID                string `json:"property_id"`
	TaskType                  string `json:"task_type"`
	TaskTitle                 string `json:"task_title"`
	TaskDescription           string `json:"task_description"`
	RecommendedIntervalMonths int    `json:"recommended_interval_months"`
	LastCompletedAt           string `json:"last_completed_at,omitempty"`
	NextDueAt                 string `json:"next_due_at"`
	Status                    string `json:"status"`
	CategorySlug              string `json:"category_slug,omitempty"`
	CreatedAt                 string `json:"created_at"`
	UpdatedAt                 string `json:"updated_at"`
}

// MaintenanceTaskListResponse wraps timeline items.
type MaintenanceTaskListResponse struct {
	Items []MaintenanceTaskResponse `json:"items"`
}

// GenerateMaintenancePlanResponse returns generated tasks for a property.
type GenerateMaintenancePlanResponse struct {
	Property      PropertyResponse         `json:"property"`
	GeneratedTask int                      `json:"generated_task_count"`
	Tasks         []MaintenanceTaskResponse `json:"tasks"`
}

// CompleteMaintenanceTaskRequest optionally allows explicit completion timestamp.
type CompleteMaintenanceTaskRequest struct {
	CompletedAt string `json:"completed_at,omitempty"`
}

// CompleteMaintenanceTaskResponse returns updated task after completion.
type CompleteMaintenanceTaskResponse struct {
	Task MaintenanceTaskResponse `json:"task"`
}
