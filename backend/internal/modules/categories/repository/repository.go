package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/lib/pq"

	"tradieconnect/backend/internal/modules/categories/model"
)

// Repository encapsulates category persistence operations.
type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, name, slug, description string) (model.Category, error) {
	row := r.db.QueryRowContext(
		ctx,
		`INSERT INTO app.categories (name, slug, description)
		 VALUES ($1, $2, $3)
		 RETURNING id, name, slug, description, created_at, updated_at`,
		name,
		slug,
		description,
	)

	return scanCategoryRow(row)
}

func (r *Repository) Update(ctx context.Context, id int64, name, slug, description string) (model.Category, error) {
	row := r.db.QueryRowContext(
		ctx,
		`UPDATE app.categories
		 SET name = $2, slug = $3, description = $4, updated_at = NOW()
		 WHERE id = $1
		 RETURNING id, name, slug, description, created_at, updated_at`,
		id,
		name,
		slug,
		description,
	)

	return scanCategoryRow(row)
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM app.categories WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete category: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected for delete category: %w", err)
	}

	if rows == 0 {
		return ErrCategoryNotFound
	}

	return nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (model.Category, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT id, name, slug, description, created_at, updated_at
		 FROM app.categories
		 WHERE id = $1`,
		id,
	)

	return scanCategoryRow(row)
}

func (r *Repository) GetBySlug(ctx context.Context, slug string) (model.Category, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT id, name, slug, description, created_at, updated_at
		 FROM app.categories
		 WHERE slug = $1`,
		slug,
	)

	return scanCategoryRow(row)
}

func (r *Repository) List(ctx context.Context, page, pageSize int) ([]model.Category, int, error) {
	offset := (page - 1) * pageSize

	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, name, slug, description, created_at, updated_at
		 FROM app.categories
		 ORDER BY name ASC
		 LIMIT $1 OFFSET $2`,
		pageSize,
		offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list categories: %w", err)
	}
	defer rows.Close()

	items := make([]model.Category, 0)
	for rows.Next() {
		var category model.Category
		if err := rows.Scan(
			&category.ID,
			&category.Name,
			&category.Slug,
			&category.Description,
			&category.CreatedAt,
			&category.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan category list row: %w", err)
		}
		items = append(items, category)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate category rows: %w", err)
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM app.categories`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count categories: %w", err)
	}

	return items, total, nil
}

func scanCategoryRow(row *sql.Row) (model.Category, error) {
	var category model.Category
	if err := row.Scan(
		&category.ID,
		&category.Name,
		&category.Slug,
		&category.Description,
		&category.CreatedAt,
		&category.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Category{}, ErrCategoryNotFound
		}
		if isUniqueViolation(err) {
			return model.Category{}, ErrCategoryConflict
		}
		return model.Category{}, fmt.Errorf("scan category row: %w", err)
	}

	return category, nil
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
	return strings.Contains(details, "slug") || strings.Contains(details, "name")
}
