package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"

	"tradieconnect/backend/internal/modules/quoteanalysis/model"
)

// Repository isolates data access for quote comparison analysis.
type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetCustomerProfileIDByUserID(ctx context.Context, userID int64) (string, error) {
	var customerID string
	if err := r.db.QueryRowContext(
		ctx,
		`SELECT id FROM app.customer_profiles WHERE user_id = $1`,
		userID,
	).Scan(&customerID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrCustomerProfileNotFound
		}
		return "", fmt.Errorf("get customer profile id by user id: %w", err)
	}

	return customerID, nil
}

func (r *Repository) GetJobForCustomer(ctx context.Context, jobID, customerID string) (model.JobMeta, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT id, suburb, postcode, created_at
		 FROM app.jobs
		 WHERE id = $1 AND customer_id = $2`,
		jobID,
		customerID,
	)

	var out model.JobMeta
	if err := row.Scan(&out.ID, &out.Suburb, &out.Postcode, &out.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.JobMeta{}, ErrJobNotFound
		}
		return model.JobMeta{}, fmt.Errorf("get job for customer: %w", err)
	}

	return out, nil
}

func (r *Repository) ListQuoteCandidates(ctx context.Context, jobID string) ([]model.QuoteCandidate, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`WITH tradie_quote_stats AS (
			SELECT
				tradie_id,
				COUNT(*) FILTER (WHERE status = 'accepted')::DOUBLE PRECISION AS accepted_count,
				COUNT(*)::DOUBLE PRECISION AS total_count
			FROM app.quotes
			GROUP BY tradie_id
		)
		SELECT
			q.id,
			q.job_id,
			q.tradie_id,
			tp.business_name,
			q.amount,
			tp.rating,
			q.status,
			q.created_at,
			COALESCE(tqs.accepted_count / NULLIF(tqs.total_count, 0), 0)
		FROM app.quotes q
		JOIN app.tradie_profiles tp ON tp.id = q.tradie_id
		LEFT JOIN tradie_quote_stats tqs ON tqs.tradie_id = q.tradie_id
		WHERE q.job_id = $1
		ORDER BY
			CASE q.status
				WHEN 'accepted' THEN 0
				WHEN 'submitted' THEN 1
				WHEN 'rejected' THEN 2
				WHEN 'withdrawn' THEN 3
				ELSE 4
			END,
			q.amount ASC,
			q.created_at ASC`,
		jobID,
	)
	if err != nil {
		return nil, fmt.Errorf("list quote candidates: %w", err)
	}
	defer rows.Close()

	candidates := make([]model.QuoteCandidate, 0, 16)
	tradieIDs := make([]string, 0, 16)
	seenTradies := make(map[string]struct{})

	for rows.Next() {
		var item model.QuoteCandidate
		if err := rows.Scan(
			&item.QuoteID,
			&item.JobID,
			&item.TradieID,
			&item.TradieName,
			&item.Amount,
			&item.Rating,
			&item.Status,
			&item.CreatedAt,
			&item.CompletionRateScore,
		); err != nil {
			return nil, fmt.Errorf("scan quote candidate row: %w", err)
		}

		if _, ok := seenTradies[item.TradieID]; !ok {
			seenTradies[item.TradieID] = struct{}{}
			tradieIDs = append(tradieIDs, item.TradieID)
		}

		candidates = append(candidates, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate quote candidate rows: %w", err)
	}

	if len(candidates) == 0 {
		return candidates, nil
	}

	serviceAreasByTradie, err := r.getServiceAreasByTradieID(ctx, tradieIDs)
	if err != nil {
		return nil, err
	}

	for index := range candidates {
		candidates[index].ServiceAreas = serviceAreasByTradie[candidates[index].TradieID]
	}

	return candidates, nil
}

func (r *Repository) getServiceAreasByTradieID(ctx context.Context, tradieIDs []string) (map[string][]model.ServiceArea, error) {
	if len(tradieIDs) == 0 {
		return map[string][]model.ServiceArea{}, nil
	}

	rows, err := r.db.QueryContext(
		ctx,
		`SELECT tradie_id, city, postcode
		 FROM app.service_areas
		 WHERE tradie_id = ANY($1)`,
		pq.Array(tradieIDs),
	)
	if err != nil {
		return nil, fmt.Errorf("get service areas by tradie id: %w", err)
	}
	defer rows.Close()

	areasByTradie := make(map[string][]model.ServiceArea, len(tradieIDs))
	for rows.Next() {
		var area model.ServiceArea
		if err := rows.Scan(&area.TradieID, &area.City, &area.Postcode); err != nil {
			return nil, fmt.Errorf("scan service area: %w", err)
		}
		areasByTradie[area.TradieID] = append(areasByTradie[area.TradieID], area)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate service area rows: %w", err)
	}

	return areasByTradie, nil
}
