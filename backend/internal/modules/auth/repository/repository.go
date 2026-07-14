package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/lib/pq"

	"tradieconnect/backend/internal/modules/auth/model"
	"tradieconnect/backend/internal/platform/database"
)

// Repository isolates SQL access for auth entities.
type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// CreateUserWithRole inserts a user and assigns an initial role atomically.
func (r *Repository) CreateUserWithRole(ctx context.Context, email, passwordHash, role string) (model.UserWithRole, error) {
	var created model.User

	err := database.InTx(ctx, r.db, func(tx *sql.Tx) error {
		row := tx.QueryRowContext(
			ctx,
			`INSERT INTO app.users (email, password_hash) VALUES ($1, $2)
			 RETURNING id, email, password_hash, created_at, updated_at`,
			email,
			passwordHash,
		)

		if scanErr := row.Scan(
			&created.ID,
			&created.Email,
			&created.PasswordHash,
			&created.CreatedAt,
			&created.UpdatedAt,
		); scanErr != nil {
			if isUniqueEmailViolation(scanErr) {
				return ErrEmailAlreadyUsed
			}
			return fmt.Errorf("insert user: %w", scanErr)
		}

		var roleID int64
		if scanErr := tx.QueryRowContext(
			ctx,
			`SELECT id FROM app.roles WHERE name = $1`,
			role,
		).Scan(&roleID); scanErr != nil {
			if errors.Is(scanErr, sql.ErrNoRows) {
				return ErrRoleNotFound
			}
			return fmt.Errorf("select role: %w", scanErr)
		}

		if _, execErr := tx.ExecContext(
			ctx,
			`INSERT INTO app.user_roles (user_id, role_id) VALUES ($1, $2)`,
			created.ID,
			roleID,
		); execErr != nil {
			return fmt.Errorf("insert user role: %w", execErr)
		}

		return nil
	})
	if err != nil {
		return model.UserWithRole{}, err
	}

	return model.UserWithRole{User: created, Role: role}, nil
}

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (model.UserWithRole, error) {
	return r.getUserWithRole(ctx, `
		SELECT u.id, u.email, u.password_hash, u.created_at, u.updated_at, r.name
		FROM app.users u
		JOIN app.user_roles ur ON ur.user_id = u.id
		JOIN app.roles r ON r.id = ur.role_id
		WHERE u.email = $1
	`, email)
}

func (r *Repository) GetUserByID(ctx context.Context, userID int64) (model.UserWithRole, error) {
	return r.getUserWithRole(ctx, `
		SELECT u.id, u.email, u.password_hash, u.created_at, u.updated_at, r.name
		FROM app.users u
		JOIN app.user_roles ur ON ur.user_id = u.id
		JOIN app.roles r ON r.id = ur.role_id
		WHERE u.id = $1
	`, userID)
}

func (r *Repository) getUserWithRole(ctx context.Context, query string, arg interface{}) (model.UserWithRole, error) {
	var user model.UserWithRole

	err := r.db.QueryRowContext(ctx, query, arg).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.Role,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.UserWithRole{}, ErrUserNotFound
		}
		return model.UserWithRole{}, fmt.Errorf("get user with role: %w", err)
	}

	return user, nil
}

func isUniqueEmailViolation(err error) bool {
	var pqErr *pq.Error
	if !errors.As(err, &pqErr) {
		return false
	}

	if string(pqErr.Code) != "23505" {
		return false
	}

	// Constraint naming can vary across environments; checking field names keeps this portable.
	details := strings.ToLower(pqErr.Constraint + " " + pqErr.Detail + " " + pqErr.Message)
	return strings.Contains(details, "email")
}
