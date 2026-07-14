package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"tradieconnect/backend/internal/modules/maintenance/dto"
	"tradieconnect/backend/internal/modules/maintenance/model"
)

// Repository isolates persistence logic for maintenance planner workflows.
type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateProperty(
	ctx context.Context,
	userID int64,
	input dto.CreatePropertyRequest,
) (model.PropertyProfile, error) {
	row := r.db.QueryRowContext(
		ctx,
		`INSERT INTO app.property_profiles (
			user_id,
			property_type,
			bedrooms,
			bathrooms,
			year_built,
			location
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, user_id, property_type, bedrooms, bathrooms, year_built, location, created_at, updated_at`,
		userID,
		input.PropertyType,
		input.Bedrooms,
		input.Bathrooms,
		input.YearBuilt,
		input.Location,
	)

	var property model.PropertyProfile
	if err := scanPropertyRow(row, &property); err != nil {
		return model.PropertyProfile{}, fmt.Errorf("create property profile: %w", err)
	}

	return property, nil
}

func (r *Repository) ListPropertiesByUser(
	ctx context.Context,
	userID int64,
) ([]model.PropertyProfile, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, user_id, property_type, bedrooms, bathrooms, year_built, location, created_at, updated_at
		 FROM app.property_profiles
		 WHERE user_id = $1
		 ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list properties by user: %w", err)
	}
	defer rows.Close()

	items := make([]model.PropertyProfile, 0)
	for rows.Next() {
		item, scanErr := scanPropertyRows(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate property rows: %w", err)
	}

	return items, nil
}

func (r *Repository) GetPropertyByIDForUser(
	ctx context.Context,
	propertyID string,
	userID int64,
) (model.PropertyProfile, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT id, user_id, property_type, bedrooms, bathrooms, year_built, location, created_at, updated_at
		 FROM app.property_profiles
		 WHERE id = $1 AND user_id = $2`,
		propertyID,
		userID,
	)

	var property model.PropertyProfile
	if err := scanPropertyRow(row, &property); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.PropertyProfile{}, ErrPropertyNotFound
		}
		return model.PropertyProfile{}, fmt.Errorf("get property by id for user: %w", err)
	}

	return property, nil
}

func (r *Repository) ListTasksByProperty(
	ctx context.Context,
	propertyID string,
) ([]model.MaintenanceTask, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, property_id, task_type, recommended_interval_months, last_completed_at, next_due_at, created_at, updated_at
		 FROM app.maintenance_tasks
		 WHERE property_id = $1
		 ORDER BY next_due_at ASC, task_type ASC`,
		propertyID,
	)
	if err != nil {
		return nil, fmt.Errorf("list tasks by property: %w", err)
	}
	defer rows.Close()

	items := make([]model.MaintenanceTask, 0)
	for rows.Next() {
		item, scanErr := scanTaskRows(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate maintenance task rows: %w", err)
	}

	return items, nil
}

func (r *Repository) UpsertTask(
	ctx context.Context,
	input model.UpsertMaintenanceTask,
) (model.MaintenanceTask, error) {
	row := r.db.QueryRowContext(
		ctx,
		`INSERT INTO app.maintenance_tasks (
			property_id,
			task_type,
			recommended_interval_months,
			last_completed_at,
			next_due_at
		)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (property_id, task_type) DO UPDATE
		SET
			recommended_interval_months = EXCLUDED.recommended_interval_months,
			last_completed_at = EXCLUDED.last_completed_at,
			next_due_at = EXCLUDED.next_due_at,
			updated_at = NOW()
		RETURNING id, property_id, task_type, recommended_interval_months, last_completed_at, next_due_at, created_at, updated_at`,
		input.PropertyID,
		input.TaskType,
		input.RecommendedIntervalMonths,
		input.LastCompletedAt,
		input.NextDueAt,
	)

	var task model.MaintenanceTask
	if err := scanTaskRow(row, &task); err != nil {
		return model.MaintenanceTask{}, fmt.Errorf("upsert maintenance task: %w", err)
	}

	return task, nil
}

func (r *Repository) GetTaskByIDForUser(
	ctx context.Context,
	taskID string,
	userID int64,
) (model.MaintenanceTask, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT mt.id, mt.property_id, mt.task_type, mt.recommended_interval_months, mt.last_completed_at, mt.next_due_at, mt.created_at, mt.updated_at
		 FROM app.maintenance_tasks mt
		 JOIN app.property_profiles pp ON pp.id = mt.property_id
		 WHERE mt.id = $1 AND pp.user_id = $2`,
		taskID,
		userID,
	)

	var task model.MaintenanceTask
	if err := scanTaskRow(row, &task); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.MaintenanceTask{}, ErrTaskNotFound
		}
		return model.MaintenanceTask{}, fmt.Errorf("get task by id for user: %w", err)
	}

	return task, nil
}

func (r *Repository) CompleteTask(
	ctx context.Context,
	taskID string,
	lastCompletedAt time.Time,
	nextDueAt time.Time,
) (model.MaintenanceTask, error) {
	row := r.db.QueryRowContext(
		ctx,
		`UPDATE app.maintenance_tasks
		 SET last_completed_at = $2,
		     next_due_at = $3,
		     updated_at = NOW()
		 WHERE id = $1
		 RETURNING id, property_id, task_type, recommended_interval_months, last_completed_at, next_due_at, created_at, updated_at`,
		taskID,
		lastCompletedAt,
		nextDueAt,
	)

	var task model.MaintenanceTask
	if err := scanTaskRow(row, &task); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.MaintenanceTask{}, ErrTaskNotFound
		}
		return model.MaintenanceTask{}, fmt.Errorf("complete maintenance task: %w", err)
	}

	return task, nil
}

func scanPropertyRow(row *sql.Row, out *model.PropertyProfile) error {
	var yearBuilt sql.NullInt64
	if err := row.Scan(
		&out.ID,
		&out.UserID,
		&out.PropertyType,
		&out.Bedrooms,
		&out.Bathrooms,
		&yearBuilt,
		&out.Location,
		&out.CreatedAt,
		&out.UpdatedAt,
	); err != nil {
		return err
	}
	if yearBuilt.Valid {
		value := int(yearBuilt.Int64)
		out.YearBuilt = &value
	}
	return nil
}

func scanPropertyRows(rows *sql.Rows) (model.PropertyProfile, error) {
	var out model.PropertyProfile
	var yearBuilt sql.NullInt64
	if err := rows.Scan(
		&out.ID,
		&out.UserID,
		&out.PropertyType,
		&out.Bedrooms,
		&out.Bathrooms,
		&yearBuilt,
		&out.Location,
		&out.CreatedAt,
		&out.UpdatedAt,
	); err != nil {
		return model.PropertyProfile{}, fmt.Errorf("scan property row: %w", err)
	}
	if yearBuilt.Valid {
		value := int(yearBuilt.Int64)
		out.YearBuilt = &value
	}
	return out, nil
}

func scanTaskRow(row *sql.Row, out *model.MaintenanceTask) error {
	var completedAt sql.NullTime
	if err := row.Scan(
		&out.ID,
		&out.PropertyID,
		&out.TaskType,
		&out.RecommendedIntervalMonths,
		&completedAt,
		&out.NextDueAt,
		&out.CreatedAt,
		&out.UpdatedAt,
	); err != nil {
		return err
	}
	if completedAt.Valid {
		value := completedAt.Time
		out.LastCompletedAt = &value
	}
	return nil
}

func scanTaskRows(rows *sql.Rows) (model.MaintenanceTask, error) {
	var out model.MaintenanceTask
	var completedAt sql.NullTime
	if err := rows.Scan(
		&out.ID,
		&out.PropertyID,
		&out.TaskType,
		&out.RecommendedIntervalMonths,
		&completedAt,
		&out.NextDueAt,
		&out.CreatedAt,
		&out.UpdatedAt,
	); err != nil {
		return model.MaintenanceTask{}, fmt.Errorf("scan maintenance task row: %w", err)
	}
	if completedAt.Valid {
		value := completedAt.Time
		out.LastCompletedAt = &value
	}
	return out, nil
}
