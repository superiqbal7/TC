package model

import "time"

// DashboardSummary contains aggregated marketplace governance metrics.
type DashboardSummary struct {
	TotalUsers             int
	TotalTradies           int
	TotalJobs              int
	TotalReviews           int
	PendingVerifications   int
	FeaturedTradies        int
	PublishedReviews       int
	HiddenOrFlaggedReviews int
}

// UserSummary represents a user record for admin pages.
type UserSummary struct {
	ID        int64
	Email     string
	Role      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TradieSummary represents a tradie record for admin moderation.
type TradieSummary struct {
	ID                 string
	UserID             int64
	UserEmail          string
	BusinessName       string
	VerificationStatus string
	IsFeatured         bool
	Rating             float64
	ReviewCount        int
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// JobSummary represents job list/detail data for moderation pages.
type JobSummary struct {
	ID            string
	Title         string
	CategoryID    int64
	CategoryName  string
	CustomerID    string
	CustomerName  string
	CustomerEmail string
	Status        string
	Suburb        string
	Postcode      string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
