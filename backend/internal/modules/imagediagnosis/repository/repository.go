package repository

import (
	"context"
	"database/sql"
	"fmt"

	"tradieconnect/backend/internal/modules/imagediagnosis/model"
)

// Repository isolates category metadata reads for diagnosis mapping.
type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListCategories(ctx context.Context) ([]model.CategoryOption, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, name, slug
		 FROM app.categories
		 ORDER BY name ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("query categories: %w", err)
	}
	defer rows.Close()

	out := make([]model.CategoryOption, 0, 64)
	for rows.Next() {
		var category model.CategoryOption
		if err := rows.Scan(&category.ID, &category.Name, &category.Slug); err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}
		out = append(out, category)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate category rows: %w", err)
	}
	if len(out) == 0 {
		return nil, ErrNoCategoriesConfigured
	}

	return out, nil
}
