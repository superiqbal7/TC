package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"tradieconnect/backend/internal/modules/matching/model"
)

// Repository isolates data access required by deterministic job matching.
type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetJobForMatching(ctx context.Context, jobID string) (model.JobForMatching, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT id, category_id, suburb, postcode, status
		 FROM app.jobs
		 WHERE id = $1`,
		jobID,
	)

	var job model.JobForMatching
	if err := row.Scan(&job.ID, &job.CategoryID, &job.Suburb, &job.Postcode, &job.Status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.JobForMatching{}, ErrJobNotFound
		}
		return model.JobForMatching{}, fmt.Errorf("get job for matching: %w", err)
	}

	return job, nil
}

func (r *Repository) FindCandidateTradies(ctx context.Context, categoryID int64, suburb, postcode string) ([]model.CandidateTradie, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT
			tp.id,
			tp.business_name,
			tp.description,
			tp.phone,
			tp.website,
			tp.rating,
			tp.verification_status,
			tp.is_featured,
			MAX(CASE WHEN LOWER(sa.postcode) = LOWER($3) THEN 1 ELSE 0 END) AS postcode_match,
			MAX(CASE WHEN LOWER(sa.city) = LOWER($2) THEN 1 ELSE 0 END) AS suburb_match,
			COALESCE(perf.total_quotes, 0) AS total_quotes,
			COALESCE(perf.accepted_quotes, 0) AS accepted_quotes,
			perf.avg_response_minutes,
			COALESCE(load.active_lead_count, 0) AS active_lead_count
		 FROM app.tradie_profiles tp
		 JOIN app.tradie_categories tc ON tc.tradie_id = tp.id
		 JOIN app.service_areas sa ON sa.tradie_id = tp.id
		 JOIN app.user_roles ur ON ur.user_id = tp.user_id
		 JOIN app.roles r ON r.id = ur.role_id AND r.name = 'tradie'
		 LEFT JOIN (
			SELECT
				q.tradie_id,
				COUNT(*)::INT AS total_quotes,
				COUNT(*) FILTER (WHERE q.status = 'accepted')::INT AS accepted_quotes,
				AVG(EXTRACT(EPOCH FROM (q.created_at - jm.created_at)) / 60.0) AS avg_response_minutes
			FROM app.quotes q
			JOIN app.job_matches jm
			  ON jm.job_id = q.job_id
			 AND jm.tradie_id = q.tradie_id
			GROUP BY q.tradie_id
		 ) perf ON perf.tradie_id = tp.id
		 LEFT JOIN (
			SELECT
				jm.tradie_id,
				COUNT(*) FILTER (WHERE jm.status IN ('suggested', 'viewed', 'quoted') AND j.status = 'open')::INT AS active_lead_count
			FROM app.job_matches jm
			JOIN app.jobs j ON j.id = jm.job_id
			GROUP BY jm.tradie_id
		 ) load ON load.tradie_id = tp.id
		 WHERE tc.category_id = $1
		   AND tp.verification_status <> 'rejected'
		   AND (LOWER(sa.postcode) = LOWER($3) OR LOWER(sa.city) = LOWER($2))
		 GROUP BY
			tp.id,
			tp.business_name,
			tp.description,
			tp.phone,
			tp.website,
			tp.rating,
			tp.verification_status,
			tp.is_featured,
			perf.total_quotes,
			perf.accepted_quotes,
			perf.avg_response_minutes,
			load.active_lead_count
		 ORDER BY tp.rating DESC, tp.business_name ASC`,
		categoryID,
		suburb,
		postcode,
	)
	if err != nil {
		return nil, fmt.Errorf("find candidate tradies: %w", err)
	}
	defer rows.Close()

	items := make([]model.CandidateTradie, 0)
	for rows.Next() {
		var item model.CandidateTradie
		var postcodeMatch int
		var suburbMatch int
		if err := rows.Scan(
			&item.ID,
			&item.BusinessName,
			&item.Description,
			&item.Phone,
			&item.Website,
			&item.Rating,
			&item.VerificationStatus,
			&item.IsFeatured,
			&postcodeMatch,
			&suburbMatch,
			&item.TotalQuotes,
			&item.AcceptedQuotes,
			&item.AverageResponseMins,
			&item.ActiveLeadCount,
		); err != nil {
			return nil, fmt.Errorf("scan candidate tradie: %w", err)
		}

		item.PostcodeMatch = postcodeMatch == 1
		item.SuburbMatch = suburbMatch == 1
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate candidate tradies: %w", err)
	}

	return items, nil
}

func (r *Repository) InsertMatches(ctx context.Context, matches []model.NewJobMatch) error {
	if len(matches) == 0 {
		return nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin match insert tx: %w", err)
	}

	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	for _, match := range matches {
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO app.job_matches (
				job_id,
				tradie_id,
				match_score,
				match_reason,
				lead_score,
				lead_reason,
				score_breakdown,
				routed_at,
				status
			)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'suggested')
			 ON CONFLICT (job_id, tradie_id) DO UPDATE
			 SET
				match_score = EXCLUDED.match_score,
				match_reason = EXCLUDED.match_reason,
				lead_score = EXCLUDED.lead_score,
				lead_reason = EXCLUDED.lead_reason,
				score_breakdown = EXCLUDED.score_breakdown,
				routed_at = EXCLUDED.routed_at,
				updated_at = NOW()`,
			match.JobID,
			match.TradieID,
			match.MatchScore,
			match.MatchReason,
			match.LeadScore,
			match.LeadReason,
			match.ScoreBreakdown,
			match.RoutedAt,
		); err != nil {
			return fmt.Errorf("insert job match: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit match insert tx: %w", err)
	}
	committed = true
	return nil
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
		return "", fmt.Errorf("get customer profile id by user id: %w", err)
	}

	return customerID, nil
}

func (r *Repository) JobBelongsToCustomer(ctx context.Context, jobID, customerID string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(
		ctx,
		`SELECT EXISTS (SELECT 1 FROM app.jobs WHERE id = $1 AND customer_id = $2)`,
		jobID,
		customerID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check job belongs to customer: %w", err)
	}

	return exists, nil
}

func (r *Repository) ListByJobID(ctx context.Context, jobID string) ([]model.CustomerJobMatch, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT
			jm.id,
			jm.job_id,
			jm.tradie_id,
			jm.match_score,
			jm.match_reason,
			jm.lead_score,
			jm.lead_reason,
			jm.score_breakdown,
			jm.routed_at,
			jm.status,
			jm.created_at,
			jm.updated_at,
			tp.business_name,
			tp.description,
			tp.phone,
			tp.website,
			tp.rating
		 FROM app.job_matches jm
		 JOIN app.tradie_profiles tp ON tp.id = jm.tradie_id
		 WHERE jm.job_id = $1
		 ORDER BY COALESCE(jm.lead_score, jm.match_score) DESC, jm.created_at ASC`,
		jobID,
	)
	if err != nil {
		return nil, fmt.Errorf("list matches by job id: %w", err)
	}
	defer rows.Close()

	items := make([]model.CustomerJobMatch, 0)
	for rows.Next() {
		var item model.CustomerJobMatch
		if err := rows.Scan(
			&item.ID,
			&item.JobID,
			&item.TradieID,
			&item.MatchScore,
			&item.MatchReason,
			&item.LeadScore,
			&item.LeadReason,
			&item.ScoreBreakdown,
			&item.RoutedAt,
			&item.Status,
			&item.CreatedAt,
			&item.UpdatedAt,
			&item.BusinessName,
			&item.Description,
			&item.Phone,
			&item.Website,
			&item.Rating,
		); err != nil {
			return nil, fmt.Errorf("scan customer job match: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate customer job matches: %w", err)
	}

	return items, nil
}

func (r *Repository) GetTradieProfileIDByUserID(ctx context.Context, userID int64) (string, error) {
	var tradieID string
	err := r.db.QueryRowContext(
		ctx,
		`SELECT id FROM app.tradie_profiles WHERE user_id = $1`,
		userID,
	).Scan(&tradieID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrTradieProfileNotFound
		}
		return "", fmt.Errorf("get tradie profile id by user id: %w", err)
	}

	return tradieID, nil
}

func (r *Repository) ListByTradieID(ctx context.Context, tradieID string, page, pageSize int) ([]model.TradieJobMatch, int, error) {
	offset := (page - 1) * pageSize

	rows, err := r.db.QueryContext(
		ctx,
		`SELECT
			jm.id,
			jm.job_id,
			jm.tradie_id,
			jm.match_score,
			jm.match_reason,
			jm.lead_score,
			jm.lead_reason,
			jm.score_breakdown,
			jm.routed_at,
			jm.status,
			jm.created_at,
			jm.updated_at,
			j.category_id,
			j.title,
			j.description,
			j.urgency,
			j.preferred_time,
			j.suburb,
			j.postcode,
			j.budget_min,
			j.budget_max,
			j.property_type,
			j.status
		 FROM app.job_matches jm
		 JOIN app.jobs j ON j.id = jm.job_id
		 WHERE jm.tradie_id = $1
		 ORDER BY COALESCE(jm.lead_score, jm.match_score) DESC, jm.created_at DESC
		 LIMIT $2 OFFSET $3`,
		tradieID,
		pageSize,
		offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list matches by tradie id: %w", err)
	}
	defer rows.Close()

	items := make([]model.TradieJobMatch, 0)
	for rows.Next() {
		var item model.TradieJobMatch
		if err := rows.Scan(
			&item.ID,
			&item.JobID,
			&item.TradieID,
			&item.MatchScore,
			&item.MatchReason,
			&item.LeadScore,
			&item.LeadReason,
			&item.ScoreBreakdown,
			&item.RoutedAt,
			&item.Status,
			&item.CreatedAt,
			&item.UpdatedAt,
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
			&item.JobStatus,
		); err != nil {
			return nil, 0, fmt.Errorf("scan tradie match row: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate tradie matches rows: %w", err)
	}

	var total int
	if err := r.db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM app.job_matches WHERE tradie_id = $1`,
		tradieID,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count tradie matches: %w", err)
	}

	return items, total, nil
}

func (r *Repository) MarkViewed(ctx context.Context, matchID, tradieID string) error {
	if _, err := r.db.ExecContext(
		ctx,
		`UPDATE app.job_matches
		 SET status = 'viewed', updated_at = NOW()
		 WHERE id = $1 AND tradie_id = $2 AND status = 'suggested'`,
		matchID,
		tradieID,
	); err != nil {
		return fmt.Errorf("mark match viewed: %w", err)
	}

	return nil
}

func (r *Repository) GetByIDAndTradieID(ctx context.Context, matchID, tradieID string) (model.TradieJobMatch, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT
			jm.id,
			jm.job_id,
			jm.tradie_id,
			jm.match_score,
			jm.match_reason,
			jm.lead_score,
			jm.lead_reason,
			jm.score_breakdown,
			jm.routed_at,
			jm.status,
			jm.created_at,
			jm.updated_at,
			j.category_id,
			j.title,
			j.description,
			j.urgency,
			j.preferred_time,
			j.suburb,
			j.postcode,
			j.budget_min,
			j.budget_max,
			j.property_type,
			j.status
		 FROM app.job_matches jm
		 JOIN app.jobs j ON j.id = jm.job_id
		 WHERE jm.id = $1 AND jm.tradie_id = $2`,
		matchID,
		tradieID,
	)

	var item model.TradieJobMatch
	if err := row.Scan(
		&item.ID,
		&item.JobID,
		&item.TradieID,
		&item.MatchScore,
		&item.MatchReason,
		&item.LeadScore,
		&item.LeadReason,
		&item.ScoreBreakdown,
		&item.RoutedAt,
		&item.Status,
		&item.CreatedAt,
		&item.UpdatedAt,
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
		&item.JobStatus,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.TradieJobMatch{}, ErrMatchNotFound
		}
		return model.TradieJobMatch{}, fmt.Errorf("get tradie match by id: %w", err)
	}

	return item, nil
}

func (r *Repository) ListByJobIDForAdmin(ctx context.Context, jobID string) ([]model.CustomerJobMatch, error) {
	return r.ListByJobID(ctx, jobID)
}
