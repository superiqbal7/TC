package model

import "time"

// ServiceArea stores tradie servicing coverage used for proximity scoring.
type ServiceArea struct {
	TradieID string
	City     string
	Postcode string
}

// JobMeta stores ownership-checked job details needed for analysis.
type JobMeta struct {
	ID        string
	Suburb    string
	Postcode  string
	CreatedAt time.Time
}

// QuoteCandidate stores quote + tradie signals used to compute analysis scores.
type QuoteCandidate struct {
	QuoteID             string
	JobID               string
	TradieID            string
	TradieName          string
	Amount              float64
	Rating              float64
	Status              string
	CreatedAt           time.Time
	CompletionRateScore float64
	ServiceAreas        []ServiceArea
}
