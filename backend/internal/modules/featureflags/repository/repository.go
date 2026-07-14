package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"tradieconnect/backend/internal/modules/featureflags/model"
	"tradieconnect/backend/internal/platform/database"
)

// Repository isolates feature-flag persistence and audit writes.
type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context) ([]model.FeatureFlag, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT
			id,
			key,
			name,
			description,
			is_enabled,
			scope,
			config_json,
			created_at,
			updated_at
		 FROM app.feature_flags
		 ORDER BY key ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("list feature flags: %w", err)
	}
	defer rows.Close()

	items := make([]model.FeatureFlag, 0, 32)
	for rows.Next() {
		var item model.FeatureFlag
		if err := rows.Scan(
			&item.ID,
			&item.Key,
			&item.Name,
			&item.Description,
			&item.IsEnabled,
			&item.Scope,
			&item.ConfigJSON,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan feature flag row: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate feature flag rows: %w", err)
	}

	return items, nil
}

func (r *Repository) GetEnabledState(ctx context.Context, key string) (bool, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT is_enabled
		 FROM app.feature_flags
		 WHERE key = $1`,
		strings.TrimSpace(key),
	)

	var isEnabled bool
	if err := row.Scan(&isEnabled); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, ErrFeatureFlagNotFound
		}
		return false, fmt.Errorf("get feature flag state: %w", err)
	}

	return isEnabled, nil
}

func (r *Repository) UpdateByKey(
	ctx context.Context,
	adminUserID int64,
	key string,
	isEnabled bool,
	configJSON *string,
) (model.FeatureFlag, error) {
	var updated model.FeatureFlag

	err := database.InTx(ctx, r.db, func(tx *sql.Tx) error {
		row := tx.QueryRowContext(
			ctx,
			`UPDATE app.feature_flags
			 SET
				is_enabled = $2,
				config_json = COALESCE($3::jsonb, config_json),
				updated_at = NOW()
			 WHERE key = $1
			 RETURNING
				id,
				key,
				name,
				description,
				is_enabled,
				scope,
				config_json,
				created_at,
				updated_at`,
			strings.TrimSpace(key),
			isEnabled,
			configJSON,
		)

		if err := row.Scan(
			&updated.ID,
			&updated.Key,
			&updated.Name,
			&updated.Description,
			&updated.IsEnabled,
			&updated.Scope,
			&updated.ConfigJSON,
			&updated.CreatedAt,
			&updated.UpdatedAt,
		); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrFeatureFlagNotFound
			}
			return fmt.Errorf("update feature flag: %w", err)
		}

		auditDetails := fmt.Sprintf("feature flag %s set to enabled=%t", updated.Key, updated.IsEnabled)
		if err := insertAdminAction(ctx, tx, adminUserID, "feature_flag.update", "feature_flag", updated.Key, auditDetails); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return model.FeatureFlag{}, err
	}

	return updated, nil
}

func insertAdminAction(
	ctx context.Context,
	exec database.Executor,
	adminUserID int64,
	actionType string,
	targetType string,
	targetID string,
	details string,
) error {
	if _, err := exec.ExecContext(
		ctx,
		`INSERT INTO app.admin_actions (
			admin_user_id,
			action_type,
			target_type,
			target_id,
			details
		)
		VALUES ($1, $2, $3, $4, $5)`,
		adminUserID,
		strings.TrimSpace(actionType),
		strings.TrimSpace(targetType),
		strings.TrimSpace(targetID),
		strings.TrimSpace(details),
	); err != nil {
		return fmt.Errorf("insert admin action: %w", err)
	}
	return nil
}
