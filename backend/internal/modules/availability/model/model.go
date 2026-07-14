package model

// Filter defines common location/category filters for availability queries.
type Filter struct {
	Category string
	Suburb   string
	Postcode string
	Limit    int
}

// CategoryRef is the resolved category identity for availability lookups.
type CategoryRef struct {
	ID   int64
	Name string
	Slug string
}

// CategorySignal represents aggregated marketplace signals by category.
type CategorySignal struct {
	CategoryID             int64
	CategoryName           string
	CategorySlug           string
	ActiveTradies          int
	RecentJobs             int
	CompletedJobs          int
	RecentQuotes           int
	AcceptedQuotes         int
	AverageResponseMinutes *float64
}

// SuburbSignal represents aggregated marketplace signals by suburb/postcode.
type SuburbSignal struct {
	Suburb                 string
	Postcode               string
	ActiveTradies          int
	RecentJobs             int
	CompletedJobs          int
	RecentQuotes           int
	AcceptedQuotes         int
	AverageResponseMinutes *float64
}

// SnapshotSignal is a single category/location aggregate record.
type SnapshotSignal struct {
	CategoryID             int64
	CategoryName           string
	CategorySlug           string
	Suburb                 string
	Postcode               string
	ActiveTradies          int
	RecentJobs             int
	CompletedJobs          int
	RecentQuotes           int
	AcceptedQuotes         int
	AverageResponseMinutes *float64
}
