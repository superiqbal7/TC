package model

import (
	"database/sql"
	"encoding/json"
	"time"
)

// JobForMatching is the minimal job shape needed for deterministic matching.
type JobForMatching struct {
	ID         string
	CategoryID int64
	Suburb     string
	Postcode   string
	Status     string
}

// CandidateTradie contains candidate tradie attributes used for scoring.
type CandidateTradie struct {
	ID                  string
	BusinessName        string
	Description         string
	Phone               string
	Website             string
	Rating              float64
	VerificationStatus  string
	IsFeatured          bool
	PostcodeMatch       bool
	SuburbMatch         bool
	TotalQuotes         int
	AcceptedQuotes      int
	AverageResponseMins sql.NullFloat64
	ActiveLeadCount     int
}

// NewJobMatch captures data persisted when generating matches.
type NewJobMatch struct {
	JobID          string
	TradieID       string
	MatchScore     int
	MatchReason    string
	LeadScore      int
	LeadReason     string
	ScoreBreakdown json.RawMessage
	RoutedAt       time.Time
}

// ScoreBreakdown stores weighted contributions for lead-fit scoring.
type ScoreBreakdown struct {
	CategoryFit  int `json:"category_fit"`
	LocationFit  int `json:"location_fit"`
	RatingFit    int `json:"rating_fit"`
	ResponseFit  int `json:"response_fit"`
	Availability int `json:"availability_fit"`
	Verification int `json:"verification_fit"`
}

// CustomerJobMatch includes tradie details for customer-facing match views.
type CustomerJobMatch struct {
	ID             string
	JobID          string
	TradieID       string
	MatchScore     int
	MatchReason    string
	LeadScore      int
	LeadReason     string
	ScoreBreakdown json.RawMessage
	RoutedAt       sql.NullTime
	Status         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	BusinessName   string
	Description    string
	Phone          string
	Website        string
	Rating         float64
}

// TradieJobMatch includes job details for tradie-facing match views.
type TradieJobMatch struct {
	ID             string
	JobID          string
	TradieID       string
	MatchScore     int
	MatchReason    string
	LeadScore      int
	LeadReason     string
	ScoreBreakdown json.RawMessage
	RoutedAt       sql.NullTime
	Status         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	CategoryID     int64
	Title          string
	Description    string
	Urgency        string
	PreferredTime  string
	Suburb         string
	Postcode       string
	BudgetMin      sql.NullFloat64
	BudgetMax      sql.NullFloat64
	PropertyType   string
	JobStatus      string
}
