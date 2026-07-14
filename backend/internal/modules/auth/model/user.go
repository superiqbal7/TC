package model

import "time"

// User represents the authentication account record.
type User struct {
	ID           int64
	Email        string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// UserWithRole is the normalized user shape required by auth flows.
type UserWithRole struct {
	User
	Role string
}
