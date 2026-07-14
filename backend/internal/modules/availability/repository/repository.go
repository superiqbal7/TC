package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"tradieconnect/backend/internal/modules/availability/model"
)

// Repository isolates SQL aggregation for marketplace availability signals.
type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ResolveCategory(ctx context.Context, value string) (model.CategoryRef, error) {
	normalized := strings.TrimSpace(value)
	if normalized == "" {
		return model.CategoryRef{}, ErrCategoryNotFound
	}

	row := r.db.QueryRowContext(
		ctx,
		`SELECT id, name, slug
		 FROM app.categories
		 WHERE LOWER(slug) = LOWER($1)
		    OR LOWER(name) = LOWER($1)
		 LIMIT 1`,
		normalized,
	)

	var category model.CategoryRef
	if err := row.Scan(&category.ID, &category.Name, &category.Slug); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.CategoryRef{}, ErrCategoryNotFound
		}
		return model.CategoryRef{}, fmt.Errorf("resolve category: %w", err)
	}

	return category, nil
}

func (r *Repository) ListCategorySignals(ctx context.Context, filter model.Filter) ([]model.CategorySignal, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 12
	}
	if limit > 100 {
		limit = 100
	}

	rows, err := r.db.QueryContext(
		ctx,
		`WITH tradie_supply AS (
			SELECT
				tc.category_id,
				COUNT(DISTINCT sa.tradie_id)::INT AS active_tradies
			FROM app.service_areas sa
			JOIN app.tradie_profiles tp ON tp.id = sa.tradie_id
			JOIN app.tradie_categories tc ON tc.tradie_id = sa.tradie_id
			WHERE tp.verification_status <> 'rejected'
			  AND ($1 = '' OR LOWER(sa.city) = LOWER($1))
			  AND ($2 = '' OR LOWER(sa.postcode) = LOWER($2))
			GROUP BY tc.category_id
		),
		job_activity AS (
			SELECT
				j.category_id,
				COUNT(*) FILTER (WHERE j.created_at >= NOW() - INTERVAL '30 days')::INT AS recent_jobs,
				COUNT(*) FILTER (WHERE j.status = 'completed' AND j.updated_at >= NOW() - INTERVAL '30 days')::INT AS completed_jobs
			FROM app.jobs j
			WHERE ($1 = '' OR LOWER(j.suburb) = LOWER($1))
			  AND ($2 = '' OR LOWER(j.postcode) = LOWER($2))
			GROUP BY j.category_id
		),
		quote_activity AS (
			SELECT
				j.category_id,
				COUNT(*) FILTER (WHERE q.created_at >= NOW() - INTERVAL '30 days')::INT AS recent_quotes,
				COUNT(*) FILTER (WHERE q.status = 'accepted' AND q.created_at >= NOW() - INTERVAL '30 days')::INT AS accepted_quotes,
				AVG(EXTRACT(EPOCH FROM (q.created_at - jm.created_at)) / 60.0)
					FILTER (WHERE q.created_at >= NOW() - INTERVAL '30 days' AND jm.created_at IS NOT NULL) AS avg_response_minutes
			FROM app.quotes q
			JOIN app.jobs j ON j.id = q.job_id
			LEFT JOIN app.job_matches jm ON jm.job_id = q.job_id AND jm.tradie_id = q.tradie_id
			WHERE ($1 = '' OR LOWER(j.suburb) = LOWER($1))
			  AND ($2 = '' OR LOWER(j.postcode) = LOWER($2))
			GROUP BY j.category_id
		)
		SELECT
			c.id,
			c.name,
			c.slug,
			COALESCE(ts.active_tradies, 0) AS active_tradies,
			COALESCE(ja.recent_jobs, 0) AS recent_jobs,
			COALESCE(ja.completed_jobs, 0) AS completed_jobs,
			COALESCE(qa.recent_quotes, 0) AS recent_quotes,
			COALESCE(qa.accepted_quotes, 0) AS accepted_quotes,
			qa.avg_response_minutes
		FROM app.categories c
		LEFT JOIN tradie_supply ts ON ts.category_id = c.id
		LEFT JOIN job_activity ja ON ja.category_id = c.id
		LEFT JOIN quote_activity qa ON qa.category_id = c.id
		WHERE
			COALESCE(ts.active_tradies, 0) > 0
			OR COALESCE(ja.recent_jobs, 0) > 0
			OR COALESCE(qa.recent_quotes, 0) > 0
		ORDER BY COALESCE(ts.active_tradies, 0) DESC, COALESCE(ja.recent_jobs, 0) DESC, c.name ASC
		LIMIT $3`,
		strings.TrimSpace(filter.Suburb),
		strings.TrimSpace(filter.Postcode),
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list category availability signals: %w", err)
	}
	defer rows.Close()

	items := make([]model.CategorySignal, 0)
	for rows.Next() {
		var item model.CategorySignal
		var avgResponse sql.NullFloat64
		if err := rows.Scan(
			&item.CategoryID,
			&item.CategoryName,
			&item.CategorySlug,
			&item.ActiveTradies,
			&item.RecentJobs,
			&item.CompletedJobs,
			&item.RecentQuotes,
			&item.AcceptedQuotes,
			&avgResponse,
		); err != nil {
			return nil, fmt.Errorf("scan category availability signal: %w", err)
		}
		if avgResponse.Valid {
			value := avgResponse.Float64
			item.AverageResponseMinutes = &value
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate category availability signals: %w", err)
	}

	return items, nil
}

func (r *Repository) ListSuburbSignals(ctx context.Context, filter model.Filter) ([]model.SuburbSignal, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 200 {
		limit = 200
	}

	rows, err := r.db.QueryContext(
		ctx,
		`WITH selected_category AS (
			SELECT id
			FROM app.categories
			WHERE $1 = ''
			   OR LOWER(slug) = LOWER($1)
			   OR LOWER(name) = LOWER($1)
		),
		tradie_supply AS (
			SELECT
				LOWER(sa.city) AS suburb,
				LOWER(sa.postcode) AS postcode,
				COUNT(DISTINCT sa.tradie_id)::INT AS active_tradies
			FROM app.service_areas sa
			JOIN app.tradie_profiles tp ON tp.id = sa.tradie_id
			JOIN app.tradie_categories tc ON tc.tradie_id = sa.tradie_id
			LEFT JOIN selected_category sc ON sc.id = tc.category_id
			WHERE tp.verification_status <> 'rejected'
			  AND ($1 = '' OR sc.id IS NOT NULL)
			GROUP BY LOWER(sa.city), LOWER(sa.postcode)
		),
		job_activity AS (
			SELECT
				LOWER(j.suburb) AS suburb,
				LOWER(j.postcode) AS postcode,
				COUNT(*) FILTER (WHERE j.created_at >= NOW() - INTERVAL '30 days')::INT AS recent_jobs,
				COUNT(*) FILTER (WHERE j.status = 'completed' AND j.updated_at >= NOW() - INTERVAL '30 days')::INT AS completed_jobs
			FROM app.jobs j
			LEFT JOIN selected_category sc ON sc.id = j.category_id
			WHERE ($1 = '' OR sc.id IS NOT NULL)
			GROUP BY LOWER(j.suburb), LOWER(j.postcode)
		),
		quote_activity AS (
			SELECT
				LOWER(j.suburb) AS suburb,
				LOWER(j.postcode) AS postcode,
				COUNT(*) FILTER (WHERE q.created_at >= NOW() - INTERVAL '30 days')::INT AS recent_quotes,
				COUNT(*) FILTER (WHERE q.status = 'accepted' AND q.created_at >= NOW() - INTERVAL '30 days')::INT AS accepted_quotes,
				AVG(EXTRACT(EPOCH FROM (q.created_at - jm.created_at)) / 60.0)
					FILTER (WHERE q.created_at >= NOW() - INTERVAL '30 days' AND jm.created_at IS NOT NULL) AS avg_response_minutes
			FROM app.quotes q
			JOIN app.jobs j ON j.id = q.job_id
			LEFT JOIN app.job_matches jm ON jm.job_id = q.job_id AND jm.tradie_id = q.tradie_id
			LEFT JOIN selected_category sc ON sc.id = j.category_id
			WHERE ($1 = '' OR sc.id IS NOT NULL)
			GROUP BY LOWER(j.suburb), LOWER(j.postcode)
		)
		SELECT
			COALESCE(ts.suburb, ja.suburb, qa.suburb) AS suburb,
			COALESCE(ts.postcode, ja.postcode, qa.postcode) AS postcode,
			COALESCE(ts.active_tradies, 0) AS active_tradies,
			COALESCE(ja.recent_jobs, 0) AS recent_jobs,
			COALESCE(ja.completed_jobs, 0) AS completed_jobs,
			COALESCE(qa.recent_quotes, 0) AS recent_quotes,
			COALESCE(qa.accepted_quotes, 0) AS accepted_quotes,
			qa.avg_response_minutes
		FROM tradie_supply ts
		FULL OUTER JOIN job_activity ja ON ja.suburb = ts.suburb AND ja.postcode = ts.postcode
		FULL OUTER JOIN quote_activity qa
		  ON qa.suburb = COALESCE(ts.suburb, ja.suburb)
		 AND qa.postcode = COALESCE(ts.postcode, ja.postcode)
		WHERE
			COALESCE(ts.active_tradies, 0) > 0
			OR COALESCE(ja.recent_jobs, 0) > 0
			OR COALESCE(qa.recent_quotes, 0) > 0
		ORDER BY COALESCE(ts.active_tradies, 0) DESC, COALESCE(ja.recent_jobs, 0) DESC, suburb ASC
		LIMIT $2`,
		strings.TrimSpace(filter.Category),
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list suburb availability signals: %w", err)
	}
	defer rows.Close()

	items := make([]model.SuburbSignal, 0)
	for rows.Next() {
		var item model.SuburbSignal
		var avgResponse sql.NullFloat64
		if err := rows.Scan(
			&item.Suburb,
			&item.Postcode,
			&item.ActiveTradies,
			&item.RecentJobs,
			&item.CompletedJobs,
			&item.RecentQuotes,
			&item.AcceptedQuotes,
			&avgResponse,
		); err != nil {
			return nil, fmt.Errorf("scan suburb availability signal: %w", err)
		}
		if avgResponse.Valid {
			value := avgResponse.Float64
			item.AverageResponseMinutes = &value
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate suburb availability signals: %w", err)
	}

	return items, nil
}

func (r *Repository) GetCategoryLocationSignal(
	ctx context.Context,
	categoryID int64,
	suburb string,
	postcode string,
) (model.SnapshotSignal, error) {
	row := r.db.QueryRowContext(
		ctx,
		`WITH tradie_supply AS (
			SELECT COUNT(DISTINCT sa.tradie_id)::INT AS active_tradies
			FROM app.service_areas sa
			JOIN app.tradie_profiles tp ON tp.id = sa.tradie_id
			JOIN app.tradie_categories tc ON tc.tradie_id = sa.tradie_id
			WHERE tc.category_id = $1
			  AND tp.verification_status <> 'rejected'
			  AND ($2 = '' OR LOWER(sa.city) = LOWER($2))
			  AND ($3 = '' OR LOWER(sa.postcode) = LOWER($3))
		),
		job_activity AS (
			SELECT
				COUNT(*) FILTER (WHERE j.created_at >= NOW() - INTERVAL '30 days')::INT AS recent_jobs,
				COUNT(*) FILTER (WHERE j.status = 'completed' AND j.updated_at >= NOW() - INTERVAL '30 days')::INT AS completed_jobs
			FROM app.jobs j
			WHERE j.category_id = $1
			  AND ($2 = '' OR LOWER(j.suburb) = LOWER($2))
			  AND ($3 = '' OR LOWER(j.postcode) = LOWER($3))
		),
		quote_activity AS (
			SELECT
				COUNT(*) FILTER (WHERE q.created_at >= NOW() - INTERVAL '30 days')::INT AS recent_quotes,
				COUNT(*) FILTER (WHERE q.status = 'accepted' AND q.created_at >= NOW() - INTERVAL '30 days')::INT AS accepted_quotes,
				AVG(EXTRACT(EPOCH FROM (q.created_at - jm.created_at)) / 60.0)
					FILTER (WHERE q.created_at >= NOW() - INTERVAL '30 days' AND jm.created_at IS NOT NULL) AS avg_response_minutes
			FROM app.quotes q
			JOIN app.jobs j ON j.id = q.job_id
			LEFT JOIN app.job_matches jm ON jm.job_id = q.job_id AND jm.tradie_id = q.tradie_id
			WHERE j.category_id = $1
			  AND ($2 = '' OR LOWER(j.suburb) = LOWER($2))
			  AND ($3 = '' OR LOWER(j.postcode) = LOWER($3))
		)
		SELECT
			c.id,
			c.name,
			c.slug,
			COALESCE((SELECT active_tradies FROM tradie_supply), 0) AS active_tradies,
			COALESCE((SELECT recent_jobs FROM job_activity), 0) AS recent_jobs,
			COALESCE((SELECT completed_jobs FROM job_activity), 0) AS completed_jobs,
			COALESCE((SELECT recent_quotes FROM quote_activity), 0) AS recent_quotes,
			COALESCE((SELECT accepted_quotes FROM quote_activity), 0) AS accepted_quotes,
			(SELECT avg_response_minutes FROM quote_activity) AS avg_response_minutes
		FROM app.categories c
		WHERE c.id = $1`,
		categoryID,
		strings.TrimSpace(suburb),
		strings.TrimSpace(postcode),
	)

	var signal model.SnapshotSignal
	var avgResponse sql.NullFloat64
	if err := row.Scan(
		&signal.CategoryID,
		&signal.CategoryName,
		&signal.CategorySlug,
		&signal.ActiveTradies,
		&signal.RecentJobs,
		&signal.CompletedJobs,
		&signal.RecentQuotes,
		&signal.AcceptedQuotes,
		&avgResponse,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.SnapshotSignal{}, ErrCategoryNotFound
		}
		return model.SnapshotSignal{}, fmt.Errorf("get category location availability signal: %w", err)
	}

	signal.Suburb = strings.TrimSpace(suburb)
	signal.Postcode = strings.TrimSpace(postcode)
	if avgResponse.Valid {
		value := avgResponse.Float64
		signal.AverageResponseMinutes = &value
	}

	return signal, nil
}
