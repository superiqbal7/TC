package model

import "time"

// TradieProfile stores tradie onboarding and marketplace profile information.
type TradieProfile struct {
	ID                 string
	UserID             int64
	BusinessName       string
	Description        string
	Phone              string
	Website            string
	VerificationStatus string
	IsFeatured         bool
	Rating             float64
	ReviewCount        int
	CreatedAt          time.Time
	UpdatedAt          time.Time
	Categories         []Category
	ServiceAreas       []ServiceArea
}

// Category is a read model for tradie-category mapping output.
type Category struct {
	ID   int64
	Name string
	Slug string
}

// ServiceArea defines where a tradie provides services.
type ServiceArea struct {
	ID       int64
	City     string
	Postcode string
}
