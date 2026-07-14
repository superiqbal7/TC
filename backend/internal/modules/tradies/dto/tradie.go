package dto

// ServiceAreaInput represents service area payload entry.
type ServiceAreaInput struct {
	City     string `json:"city"`
	Postcode string `json:"postcode"`
}

// UpsertProfileRequest is used for create and update profile APIs.
type UpsertProfileRequest struct {
	BusinessName string             `json:"business_name"`
	Description  string             `json:"description"`
	Phone        string             `json:"phone"`
	Website      string             `json:"website"`
	CategoryIDs  []int64            `json:"category_ids"`
	ServiceAreas []ServiceAreaInput `json:"service_areas"`
}

// CategoryResponse is the API-safe category representation on tradie responses.
type CategoryResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// ServiceAreaResponse is the API-safe service area representation.
type ServiceAreaResponse struct {
	ID       int64  `json:"id"`
	City     string `json:"city"`
	Postcode string `json:"postcode"`
}

// TradieProfileResponse is the API output shape for tradie profile entities.
type TradieProfileResponse struct {
	ID                 string                `json:"id"`
	UserID             int64                 `json:"user_id"`
	BusinessName       string                `json:"business_name"`
	Description        string                `json:"description"`
	Phone              string                `json:"phone"`
	Website            string                `json:"website"`
	VerificationStatus string                `json:"verification_status"`
	IsFeatured         bool                  `json:"is_featured"`
	Rating             float64               `json:"rating"`
	ReviewCount        int                   `json:"review_count"`
	Categories         []CategoryResponse    `json:"categories"`
	ServiceAreas       []ServiceAreaResponse `json:"service_areas"`
	CreatedAt          string                `json:"created_at"`
	UpdatedAt          string                `json:"updated_at"`
}

// ListTradiesResponse wraps paginated tradie list output.
type ListTradiesResponse struct {
	Items    []TradieProfileResponse `json:"items"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"page_size"`
	Total    int                     `json:"total"`
}

// ListTradiesQuery defines public tradie discovery filters.
type ListTradiesQuery struct {
	Page      int
	PageSize  int
	Category  string
	Suburb    string
	Postcode  string
	Search    string
	Sort      string
	Verified  *bool
	Featured  *bool
	MinRating *float64
}
