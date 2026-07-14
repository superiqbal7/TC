package dto

// UpsertProfileRequest defines input payload for create/update customer profile APIs.
type UpsertProfileRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Phone     string `json:"phone"`
	Suburb    string `json:"suburb"`
	Postcode  string `json:"postcode"`
}

// CustomerProfileResponse is the API-safe customer profile representation.
type CustomerProfileResponse struct {
	ID        string `json:"id"`
	UserID    int64  `json:"user_id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Phone     string `json:"phone"`
	Suburb    string `json:"suburb"`
	Postcode  string `json:"postcode"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
