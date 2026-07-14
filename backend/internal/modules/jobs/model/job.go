package model

import (
	"database/sql"
	"time"
)

// Job stores a customer job request entity.
type Job struct {
	ID            string
	CustomerID    string
	CategoryID    int64
	Title         string
	Description   string
	Urgency       string
	PreferredTime string
	Suburb        string
	Postcode      string
	BudgetMin     sql.NullFloat64
	BudgetMax     sql.NullFloat64
	PropertyType  string
	Status        string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
