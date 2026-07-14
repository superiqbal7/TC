package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"tradieconnect/backend/internal/modules/jobs/dto"
	"tradieconnect/backend/internal/modules/jobs/model"
)

// Repository isolates job posting persistence operations.
type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetCustomerProfileIDByUserID(ctx context.Context, userID int64) (string, error) {
	var customerID string
	err := r.db.QueryRowContext(
		ctx,
		`SELECT id FROM app.customer_profiles WHERE user_id = $1`,
		userID,
	).Scan(&customerID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrCustomerProfileNotFound
		}
		return "", fmt.Errorf("get customer profile id: %w", err)
	}

	return customerID, nil
}

func (r *Repository) CategoryExists(ctx context.Context, categoryID int64) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(
		ctx,
		`SELECT EXISTS (SELECT 1 FROM app.categories WHERE id = $1)`,
		categoryID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check category exists: %w", err)
	}

	return exists, nil
}

func (r *Repository) Create(ctx context.Context, customerID string, input dto.CreateJobRequest) (model.Job, error) {
	row := r.db.QueryRowContext(
		ctx,
		`INSERT INTO app.jobs (
			customer_id, category_id, title, description, urgency, preferred_time,
			suburb, postcode, budget_min, budget_max, property_type
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, customer_id, category_id, title, description, urgency, preferred_time,
		          suburb, postcode, budget_min, budget_max, property_type, status, created_at, updated_at`,
		customerID,
		input.CategoryID,
		input.Title,
		input.Description,
		input.Urgency,
		input.PreferredTime,
		input.Suburb,
		input.Postcode,
		input.BudgetMin,
		input.BudgetMax,
		input.PropertyType,
	)

	var job model.Job
	if err := scanJobRow(row, &job); err != nil {
		return model.Job{}, fmt.Errorf("create job: %w", err)
	}

	return job, nil
}

func (r *Repository) ListByCustomerID(ctx context.Context, customerID string, page, pageSize int) ([]model.Job, int, error) {
	offset := (page - 1) * pageSize

	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, customer_id, category_id, title, description, urgency, preferred_time,
		        suburb, postcode, budget_min, budget_max, property_type, status, created_at, updated_at
		 FROM app.jobs
		 WHERE customer_id = $1
		 ORDER BY created_at DESC
		 LIMIT $2 OFFSET $3`,
		customerID,
		pageSize,
		offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list jobs: %w", err)
	}
	defer rows.Close()

	items := make([]model.Job, 0)
	for rows.Next() {
		var item model.Job
		if err := rows.Scan(
			&item.ID,
			&item.CustomerID,
			&item.CategoryID,
			&item.Title,
			&item.Description,
			&item.Urgency,
			&item.PreferredTime,
			&item.Suburb,
			&item.Postcode,
			&item.BudgetMin,
			&item.BudgetMax,
			&item.PropertyType,
			&item.Status,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan job list row: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate jobs rows: %w", err)
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM app.jobs WHERE customer_id = $1`, customerID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count jobs: %w", err)
	}

	return items, total, nil
}

func (r *Repository) GetByIDAndCustomerID(ctx context.Context, jobID, customerID string) (model.Job, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT id, customer_id, category_id, title, description, urgency, preferred_time,
		        suburb, postcode, budget_min, budget_max, property_type, status, created_at, updated_at
		 FROM app.jobs
		 WHERE id = $1 AND customer_id = $2`,
		jobID,
		customerID,
	)

	var job model.Job
	if err := scanJobRow(row, &job); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Job{}, ErrJobNotFound
		}
		return model.Job{}, fmt.Errorf("get job by id: %w", err)
	}

	return job, nil
}

func (r *Repository) UpdateByIDAndCustomerID(ctx context.Context, jobID, customerID string, input dto.UpdateJobRequest) (model.Job, error) {
	row := r.db.QueryRowContext(
		ctx,
		`UPDATE app.jobs
		 SET category_id = $3,
		     title = $4,
		     description = $5,
		     urgency = $6,
		     preferred_time = $7,
		     suburb = $8,
		     postcode = $9,
		     budget_min = $10,
		     budget_max = $11,
		     property_type = $12,
		     status = $13,
		     updated_at = NOW()
		 WHERE id = $1 AND customer_id = $2
		 RETURNING id, customer_id, category_id, title, description, urgency, preferred_time,
		           suburb, postcode, budget_min, budget_max, property_type, status, created_at, updated_at`,
		jobID,
		customerID,
		input.CategoryID,
		input.Title,
		input.Description,
		input.Urgency,
		input.PreferredTime,
		input.Suburb,
		input.Postcode,
		input.BudgetMin,
		input.BudgetMax,
		input.PropertyType,
		*input.Status,
	)

	var job model.Job
	if err := scanJobRow(row, &job); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Job{}, ErrJobNotFound
		}
		return model.Job{}, fmt.Errorf("update job: %w", err)
	}

	return job, nil
}

func scanJobRow(row *sql.Row, out *model.Job) error {
	if err := row.Scan(
		&out.ID,
		&out.CustomerID,
		&out.CategoryID,
		&out.Title,
		&out.Description,
		&out.Urgency,
		&out.PreferredTime,
		&out.Suburb,
		&out.Postcode,
		&out.BudgetMin,
		&out.BudgetMax,
		&out.PropertyType,
		&out.Status,
		&out.CreatedAt,
		&out.UpdatedAt,
	); err != nil {
		return err
	}

	return nil
}
