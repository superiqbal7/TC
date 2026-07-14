package dto

import categoriesdto "tradieconnect/backend/internal/modules/categories/dto"

// DashboardSummaryResponse contains top-level governance metrics for admin UI.
type DashboardSummaryResponse struct {
	TotalUsers             int `json:"total_users"`
	TotalTradies           int `json:"total_tradies"`
	TotalJobs              int `json:"total_jobs"`
	TotalReviews           int `json:"total_reviews"`
	PendingVerifications   int `json:"pending_verifications"`
	FeaturedTradies        int `json:"featured_tradies"`
	PublishedReviews       int `json:"published_reviews"`
	HiddenOrFlaggedReviews int `json:"hidden_or_flagged_reviews"`
}

// AdminUserResponse represents user data shown in admin governance UI.
type AdminUserResponse struct {
	ID        int64  `json:"id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// ListUsersResponse is paginated admin users output.
type ListUsersResponse struct {
	Items    []AdminUserResponse `json:"items"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
	Total    int                 `json:"total"`
}

// AdminTradieResponse represents tradie moderation details visible to admins.
type AdminTradieResponse struct {
	ID                 string  `json:"id"`
	UserID             int64   `json:"user_id"`
	UserEmail          string  `json:"user_email"`
	BusinessName       string  `json:"business_name"`
	VerificationStatus string  `json:"verification_status"`
	IsFeatured         bool    `json:"is_featured"`
	Rating             float64 `json:"rating"`
	ReviewCount        int     `json:"review_count"`
	CreatedAt          string  `json:"created_at"`
	UpdatedAt          string  `json:"updated_at"`
}

// ListTradiesResponse is paginated tradie moderation output.
type ListTradiesResponse struct {
	Items    []AdminTradieResponse `json:"items"`
	Page     int                   `json:"page"`
	PageSize int                   `json:"page_size"`
	Total    int                   `json:"total"`
}

// AdminJobResponse contains job summary information for moderation dashboards.
type AdminJobResponse struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	CategoryID    int64  `json:"category_id"`
	CategoryName  string `json:"category_name"`
	CustomerID    string `json:"customer_id"`
	CustomerName  string `json:"customer_name"`
	CustomerEmail string `json:"customer_email"`
	Status        string `json:"status"`
	Suburb        string `json:"suburb"`
	Postcode      string `json:"postcode"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

// ListJobsResponse is paginated jobs moderation output.
type ListJobsResponse struct {
	Items    []AdminJobResponse `json:"items"`
	Page     int                `json:"page"`
	PageSize int                `json:"page_size"`
	Total    int                `json:"total"`
}

// CategoryListResponse is paginated category output for admin area.
type CategoryListResponse struct {
	Items    []categoriesdto.CategoryResponse `json:"items"`
	Page     int                              `json:"page"`
	PageSize int                              `json:"page_size"`
	Total    int                              `json:"total"`
}
