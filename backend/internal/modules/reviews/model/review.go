package model

import (
	"database/sql"
	"time"
)

// Review stores review entity fields with joined display metadata.
type Review struct {
	ID             string
	JobID          string
	CustomerID     string
	TradieID       string
	Rating         int
	Title          string
	Comment        string
	Status         string
	ReviewerName   string
	TradieBusiness string
	JobTitle       string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// ReviewContext stores customer job context required for review eligibility checks.
type ReviewContext struct {
	JobID            string
	JobStatus        string
	AcceptedTradieID sql.NullString
}

// RatingSummary stores aggregated trust metrics for a tradie.
type RatingSummary struct {
	TradieID      string
	AverageRating float64
	ReviewCount   int
}
