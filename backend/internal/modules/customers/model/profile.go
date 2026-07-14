package model

import "time"

// CustomerProfile stores customer-specific profile data.
type CustomerProfile struct {
	ID        string
	UserID    int64
	FirstName string
	LastName  string
	Phone     string
	Suburb    string
	Postcode  string
	CreatedAt time.Time
	UpdatedAt time.Time
}
