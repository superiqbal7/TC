package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/lib/pq"

	"tradieconnect/backend/internal/modules/customers/dto"
	"tradieconnect/backend/internal/modules/customers/model"
)

// Repository isolates database operations for customer profiles.
type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateProfile(ctx context.Context, userID int64, input dto.UpsertProfileRequest) (model.CustomerProfile, error) {
	row := r.db.QueryRowContext(
		ctx,
		`INSERT INTO app.customer_profiles (
			user_id, first_name, last_name, phone, suburb, postcode
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, user_id, first_name, last_name, phone, suburb, postcode, created_at, updated_at`,
		userID,
		input.FirstName,
		input.LastName,
		input.Phone,
		input.Suburb,
		input.Postcode,
	)

	var profile model.CustomerProfile
	if err := scanCustomerProfileRow(row, &profile); err != nil {
		if isUniqueViolation(err) {
			return model.CustomerProfile{}, ErrCustomerProfileConflict
		}
		return model.CustomerProfile{}, fmt.Errorf("create customer profile: %w", err)
	}

	return profile, nil
}

func (r *Repository) UpdateProfile(ctx context.Context, profileID string, userID int64, input dto.UpsertProfileRequest) (model.CustomerProfile, error) {
	row := r.db.QueryRowContext(
		ctx,
		`UPDATE app.customer_profiles
		 SET first_name = $3,
		     last_name = $4,
		     phone = $5,
		     suburb = $6,
		     postcode = $7,
		     updated_at = NOW()
		 WHERE id = $1 AND user_id = $2
		 RETURNING id, user_id, first_name, last_name, phone, suburb, postcode, created_at, updated_at`,
		profileID,
		userID,
		input.FirstName,
		input.LastName,
		input.Phone,
		input.Suburb,
		input.Postcode,
	)

	var profile model.CustomerProfile
	if err := scanCustomerProfileRow(row, &profile); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.CustomerProfile{}, ErrCustomerProfileNotFound
		}
		if isUniqueViolation(err) {
			return model.CustomerProfile{}, ErrCustomerProfileConflict
		}
		return model.CustomerProfile{}, fmt.Errorf("update customer profile: %w", err)
	}

	return profile, nil
}

func (r *Repository) GetByUserID(ctx context.Context, userID int64) (model.CustomerProfile, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT id, user_id, first_name, last_name, phone, suburb, postcode, created_at, updated_at
		 FROM app.customer_profiles
		 WHERE user_id = $1`,
		userID,
	)

	var profile model.CustomerProfile
	if err := scanCustomerProfileRow(row, &profile); err != nil {
		return model.CustomerProfile{}, mapRowError(err)
	}

	return profile, nil
}

func scanCustomerProfileRow(row *sql.Row, out *model.CustomerProfile) error {
	if err := row.Scan(
		&out.ID,
		&out.UserID,
		&out.FirstName,
		&out.LastName,
		&out.Phone,
		&out.Suburb,
		&out.Postcode,
		&out.CreatedAt,
		&out.UpdatedAt,
	); err != nil {
		return err
	}

	return nil
}

func mapRowError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrCustomerProfileNotFound
	}

	return fmt.Errorf("query customer profile: %w", err)
}

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	if !errors.As(err, &pqErr) {
		return false
	}

	if string(pqErr.Code) != "23505" {
		return false
	}

	details := strings.ToLower(pqErr.Constraint + " " + pqErr.Detail + " " + pqErr.Message)
	return strings.Contains(details, "user_id")
}
