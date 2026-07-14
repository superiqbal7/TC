package model

import "time"

// PropertyProfile stores customer property details for maintenance planning.
type PropertyProfile struct {
	ID           string
	UserID       int64
	PropertyType string
	Bedrooms     int
	Bathrooms    int
	YearBuilt    *int
	Location     string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// MaintenanceTask represents one recurring maintenance recommendation.
type MaintenanceTask struct {
	ID                        string
	PropertyID                string
	TaskType                  string
	RecommendedIntervalMonths int
	LastCompletedAt           *time.Time
	NextDueAt                 time.Time
	CreatedAt                 time.Time
	UpdatedAt                 time.Time
}

// UpsertMaintenanceTask contains persistence payload for generated tasks.
type UpsertMaintenanceTask struct {
	PropertyID                string
	TaskType                  string
	RecommendedIntervalMonths int
	LastCompletedAt           *time.Time
	NextDueAt                 time.Time
}
