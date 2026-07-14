package database

import (
	"context"
	"database/sql"
)

// CheckHealth validates that the app can reach PostgreSQL.
func CheckHealth(ctx context.Context, db *sql.DB) error {
	return db.PingContext(ctx)
}
