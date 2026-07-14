package model

import "time"

// Quote stores quote entity fields with joined tradie summary data.
type Quote struct {
	ID                 string
	JobID              string
	TradieID           string
	Amount             float64
	Message            string
	EstimatedTimeline  string
	Status             string
	CreatedAt          time.Time
	UpdatedAt          time.Time
	TradieBusinessName string
	TradieRating       float64
}

// MatchForQuote stores match + job status required to validate tradie quote eligibility.
type MatchForQuote struct {
	ID          string
	JobID       string
	TradieID    string
	MatchStatus string
	JobStatus   string
}
