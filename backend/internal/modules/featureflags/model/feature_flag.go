package model

import "time"

// FeatureFlag represents persisted flag state and metadata.
type FeatureFlag struct {
	ID          string
	Key         string
	Name        string
	Description string
	IsEnabled   bool
	Scope       string
	ConfigJSON  []byte
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
