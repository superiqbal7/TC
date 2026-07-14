package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/lib/pq"

	"tradieconnect/backend/internal/modules/reviews/dto"
	"tradieconnect/backend/internal/modules/reviews/model"
)

// Repository isolates review persistence, aggregation, and moderation queries.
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
		return "", fmt.Errorf("get customer profile id by user id: %w", err)
	}

	return customerID, nil
}

func (r *Repository) GetReviewContext(ctx context.Context, jobID, customerID string) (model.ReviewContext, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT
			j.id,
			j.status,
			q.tradie_id
		 FROM app.jobs j
		 LEFT JOIN app.quotes q ON q.job_id = j.id AND q.status = 'accepted'
		 WHERE j.id = $1 AND j.customer_id = $2`,
		jobID,
		customerID,
	)

	var out model.ReviewContext
	if err := row.Scan(&out.JobID, &out.JobStatus, &out.AcceptedTradieID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.ReviewContext{}, ErrJobNotFound
		}
		return model.ReviewContext{}, fmt.Errorf("get review context: %w", err)
	}

	return out, nil
}

func (r *Repository) GetByJobCustomerTradieID(ctx context.Context, jobID, customerID, tradieID string) (model.Review, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT
			r.id,
			r.job_id,
			r.customer_id,
			r.tradie_id,
			r.rating,
			r.title,
			r.comment,
			r.status,
			COALESCE(NULLIF(TRIM(CONCAT(cp.first_name, ' ', cp.last_name)), ''), 'Customer') AS reviewer_name,
			tp.business_name,
			j.title,
			r.created_at,
			r.updated_at
		 FROM app.reviews r
		 JOIN app.customer_profiles cp ON cp.id = r.customer_id
		 JOIN app.tradie_profiles tp ON tp.id = r.tradie_id
		 JOIN app.jobs j ON j.id = r.job_id
		 WHERE r.job_id = $1 AND r.customer_id = $2 AND r.tradie_id = $3`,
		jobID,
		customerID,
		tradieID,
	)

	var out model.Review
	if err := scanReviewRow(row, &out); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Review{}, ErrReviewNotFound
		}
		return model.Review{}, fmt.Errorf("get review by job/customer/tradie: %w", err)
	}

	return out, nil
}

func (r *Repository) Create(ctx context.Context, customerID, tradieID string, input dto.CreateReviewRequest) (model.Review, error) {
	row := r.db.QueryRowContext(
		ctx,
		`WITH inserted AS (
			INSERT INTO app.reviews (job_id, customer_id, tradie_id, rating, title, comment, status)
			VALUES ($1, $2, $3, $4, $5, $6, 'published')
			RETURNING id, job_id, customer_id, tradie_id, rating, title, comment, status, created_at, updated_at
		)
		SELECT
			i.id,
			i.job_id,
			i.customer_id,
			i.tradie_id,
			i.rating,
			i.title,
			i.comment,
			i.status,
			COALESCE(NULLIF(TRIM(CONCAT(cp.first_name, ' ', cp.last_name)), ''), 'Customer') AS reviewer_name,
			tp.business_name,
			j.title,
			i.created_at,
			i.updated_at
		FROM inserted i
		JOIN app.customer_profiles cp ON cp.id = i.customer_id
		JOIN app.tradie_profiles tp ON tp.id = i.tradie_id
		JOIN app.jobs j ON j.id = i.job_id`,
		input.JobID,
		customerID,
		tradieID,
		input.Rating,
		input.Title,
		input.Comment,
	)

	var out model.Review
	if err := scanReviewRow(row, &out); err != nil {
		if isUniqueReviewViolation(err) {
			return model.Review{}, ErrReviewConflict
		}
		return model.Review{}, fmt.Errorf("create review: %w", err)
	}

	return out, nil
}

func (r *Repository) TradieExists(ctx context.Context, tradieID string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(
		ctx,
		`SELECT EXISTS (SELECT 1 FROM app.tradie_profiles WHERE id = $1)`,
		tradieID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check tradie exists: %w", err)
	}

	return exists, nil
}

func (r *Repository) ListPublishedByTradieID(ctx context.Context, tradieID string, page, pageSize int) ([]model.Review, int, error) {
	offset := (page - 1) * pageSize

	rows, err := r.db.QueryContext(
		ctx,
		`SELECT
			r.id,
			r.job_id,
			r.customer_id,
			r.tradie_id,
			r.rating,
			r.title,
			r.comment,
			r.status,
			COALESCE(NULLIF(TRIM(CONCAT(cp.first_name, ' ', cp.last_name)), ''), 'Customer') AS reviewer_name,
			tp.business_name,
			j.title,
			r.created_at,
			r.updated_at
		 FROM app.reviews r
		 JOIN app.customer_profiles cp ON cp.id = r.customer_id
		 JOIN app.tradie_profiles tp ON tp.id = r.tradie_id
		 JOIN app.jobs j ON j.id = r.job_id
		 WHERE r.tradie_id = $1 AND r.status = 'published'
		 ORDER BY r.created_at DESC
		 LIMIT $2 OFFSET $3`,
		tradieID,
		pageSize,
		offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list published reviews by tradie: %w", err)
	}
	defer rows.Close()

	items := make([]model.Review, 0)
	for rows.Next() {
		var out model.Review
		if err := rows.Scan(
			&out.ID,
			&out.JobID,
			&out.CustomerID,
			&out.TradieID,
			&out.Rating,
			&out.Title,
			&out.Comment,
			&out.Status,
			&out.ReviewerName,
			&out.TradieBusiness,
			&out.JobTitle,
			&out.CreatedAt,
			&out.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan published review row: %w", err)
		}
		items = append(items, out)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate published review rows: %w", err)
	}

	var total int
	if err := r.db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM app.reviews WHERE tradie_id = $1 AND status = 'published'`,
		tradieID,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count published tradie reviews: %w", err)
	}

	return items, total, nil
}

func (r *Repository) GetRatingSummaryByTradieID(ctx context.Context, tradieID string) (model.RatingSummary, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT
			$1 AS tradie_id,
			COALESCE(AVG(r.rating)::double precision, 0) AS average_rating,
			COUNT(*) AS review_count
		 FROM app.reviews r
		 WHERE r.tradie_id = $1 AND r.status = 'published'`,
		tradieID,
	)

	var out model.RatingSummary
	if err := row.Scan(&out.TradieID, &out.AverageRating, &out.ReviewCount); err != nil {
		return model.RatingSummary{}, fmt.Errorf("get rating summary by tradie id: %w", err)
	}

	return out, nil
}

func (r *Repository) ListForAdmin(ctx context.Context, status string, page, pageSize int) ([]model.Review, int, error) {
	offset := (page - 1) * pageSize

	queryArgs := []interface{}{pageSize, offset}
	statusFilter := ""
	if status != "" {
		statusFilter = "WHERE r.status = $3"
		queryArgs = append(queryArgs, status)
	}

	query := fmt.Sprintf(`SELECT
		r.id,
		r.job_id,
		r.customer_id,
		r.tradie_id,
		r.rating,
		r.title,
		r.comment,
		r.status,
		COALESCE(NULLIF(TRIM(CONCAT(cp.first_name, ' ', cp.last_name)), ''), 'Customer') AS reviewer_name,
		tp.business_name,
		j.title,
		r.created_at,
		r.updated_at
	 FROM app.reviews r
	 JOIN app.customer_profiles cp ON cp.id = r.customer_id
	 JOIN app.tradie_profiles tp ON tp.id = r.tradie_id
	 JOIN app.jobs j ON j.id = r.job_id
	 %s
	 ORDER BY r.created_at DESC
	 LIMIT $1 OFFSET $2`, statusFilter)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list admin reviews: %w", err)
	}
	defer rows.Close()

	items := make([]model.Review, 0)
	for rows.Next() {
		var out model.Review
		if err := rows.Scan(
			&out.ID,
			&out.JobID,
			&out.CustomerID,
			&out.TradieID,
			&out.Rating,
			&out.Title,
			&out.Comment,
			&out.Status,
			&out.ReviewerName,
			&out.TradieBusiness,
			&out.JobTitle,
			&out.CreatedAt,
			&out.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan admin review row: %w", err)
		}
		items = append(items, out)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate admin review rows: %w", err)
	}

	countArgs := []interface{}{}
	countQuery := `SELECT COUNT(*) FROM app.reviews r`
	if status != "" {
		countQuery += ` WHERE r.status = $1`
		countArgs = append(countArgs, status)
	}

	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count admin reviews: %w", err)
	}

	return items, total, nil
}

func (r *Repository) UpdateStatus(ctx context.Context, reviewID, status string) (model.Review, error) {
	row := r.db.QueryRowContext(
		ctx,
		`UPDATE app.reviews r
		 SET status = $2,
		     updated_at = NOW()
		 FROM app.customer_profiles cp, app.tradie_profiles tp, app.jobs j
		 WHERE r.id = $1
		   AND cp.id = r.customer_id
		   AND tp.id = r.tradie_id
		   AND j.id = r.job_id
		 RETURNING
			r.id,
			r.job_id,
			r.customer_id,
			r.tradie_id,
			r.rating,
			r.title,
			r.comment,
			r.status,
			COALESCE(NULLIF(TRIM(CONCAT(cp.first_name, ' ', cp.last_name)), ''), 'Customer') AS reviewer_name,
			tp.business_name,
			j.title,
			r.created_at,
			r.updated_at`,
		reviewID,
		status,
	)

	var out model.Review
	if err := scanReviewRow(row, &out); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Review{}, ErrReviewNotFound
		}
		return model.Review{}, fmt.Errorf("update review status: %w", err)
	}

	return out, nil
}

func scanReviewRow(row *sql.Row, out *model.Review) error {
	if err := row.Scan(
		&out.ID,
		&out.JobID,
		&out.CustomerID,
		&out.TradieID,
		&out.Rating,
		&out.Title,
		&out.Comment,
		&out.Status,
		&out.ReviewerName,
		&out.TradieBusiness,
		&out.JobTitle,
		&out.CreatedAt,
		&out.UpdatedAt,
	); err != nil {
		return err
	}
	return nil
}

func isUniqueReviewViolation(err error) bool {
	var pqErr *pq.Error
	if !errors.As(err, &pqErr) {
		return false
	}
	if string(pqErr.Code) != "23505" {
		return false
	}

	details := strings.ToLower(pqErr.Constraint + " " + pqErr.Detail + " " + pqErr.Message)
	return strings.Contains(details, "reviews_unique_job_customer_tradie") ||
		(strings.Contains(details, "job_id") && strings.Contains(details, "customer_id") && strings.Contains(details, "tradie_id"))
}
