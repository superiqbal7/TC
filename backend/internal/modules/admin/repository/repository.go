package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"tradieconnect/backend/internal/modules/admin/model"
	"tradieconnect/backend/internal/platform/database"
)

// Repository isolates persistence concerns for admin governance operations.
type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetDashboardSummary(ctx context.Context) (model.DashboardSummary, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT
			(SELECT COUNT(*) FROM app.users),
			(SELECT COUNT(*) FROM app.tradie_profiles),
			(SELECT COUNT(*) FROM app.jobs),
			(SELECT COUNT(*) FROM app.reviews),
			(SELECT COUNT(*) FROM app.tradie_profiles WHERE verification_status = 'pending'),
			(SELECT COUNT(*) FROM app.tradie_profiles WHERE is_featured = TRUE),
			(SELECT COUNT(*) FROM app.reviews WHERE status = 'published'),
			(SELECT COUNT(*) FROM app.reviews WHERE status IN ('hidden', 'flagged'))`,
	)

	var out model.DashboardSummary
	if err := row.Scan(
		&out.TotalUsers,
		&out.TotalTradies,
		&out.TotalJobs,
		&out.TotalReviews,
		&out.PendingVerifications,
		&out.FeaturedTradies,
		&out.PublishedReviews,
		&out.HiddenOrFlaggedReviews,
	); err != nil {
		return model.DashboardSummary{}, fmt.Errorf("get dashboard summary: %w", err)
	}

	return out, nil
}

func (r *Repository) ListUsers(ctx context.Context, role string, page, pageSize int) ([]model.UserSummary, int, error) {
	offset := (page - 1) * pageSize
	args := []interface{}{pageSize, offset}

	where := ""
	if role != "" {
		where = "WHERE ro.name = $3"
		args = append(args, role)
	}

	query := fmt.Sprintf(`SELECT
		u.id,
		u.email,
		ro.name AS role,
		u.created_at,
		u.updated_at
	 FROM app.users u
	 JOIN app.user_roles ur ON ur.user_id = u.id
	 JOIN app.roles ro ON ro.id = ur.role_id
	 %s
	 ORDER BY u.created_at DESC
	 LIMIT $1 OFFSET $2`, where)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	items := make([]model.UserSummary, 0)
	for rows.Next() {
		var item model.UserSummary
		if err := rows.Scan(&item.ID, &item.Email, &item.Role, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan user row: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate user rows: %w", err)
	}

	countQuery := `SELECT COUNT(*) FROM app.users u
		JOIN app.user_roles ur ON ur.user_id = u.id
		JOIN app.roles ro ON ro.id = ur.role_id`
	countArgs := []interface{}{}
	if role != "" {
		countQuery += ` WHERE ro.name = $1`
		countArgs = append(countArgs, role)
	}

	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}

	return items, total, nil
}

func (r *Repository) GetUserByID(ctx context.Context, userID int64) (model.UserSummary, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT
			u.id,
			u.email,
			ro.name AS role,
			u.created_at,
			u.updated_at
		 FROM app.users u
		 JOIN app.user_roles ur ON ur.user_id = u.id
		 JOIN app.roles ro ON ro.id = ur.role_id
		 WHERE u.id = $1`,
		userID,
	)

	var out model.UserSummary
	if err := row.Scan(&out.ID, &out.Email, &out.Role, &out.CreatedAt, &out.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.UserSummary{}, ErrUserNotFound
		}
		return model.UserSummary{}, fmt.Errorf("get user by id: %w", err)
	}

	return out, nil
}

func (r *Repository) ListTradies(ctx context.Context, page, pageSize int) ([]model.TradieSummary, int, error) {
	offset := (page - 1) * pageSize
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT
			tp.id,
			tp.user_id,
			u.email,
			tp.business_name,
			tp.verification_status,
			tp.is_featured,
			COALESCE(rs.average_rating, 0),
			COALESCE(rs.review_count, 0),
			tp.created_at,
			tp.updated_at
		 FROM app.tradie_profiles tp
		 JOIN app.users u ON u.id = tp.user_id
		 LEFT JOIN (
			SELECT tradie_id, AVG(rating)::double precision AS average_rating, COUNT(*)::INT AS review_count
			FROM app.reviews
			WHERE status = 'published'
			GROUP BY tradie_id
		 ) rs ON rs.tradie_id = tp.id
		 ORDER BY tp.is_featured DESC, tp.business_name ASC
		 LIMIT $1 OFFSET $2`,
		pageSize,
		offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list tradies: %w", err)
	}
	defer rows.Close()

	items := make([]model.TradieSummary, 0)
	for rows.Next() {
		var item model.TradieSummary
		if err := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.UserEmail,
			&item.BusinessName,
			&item.VerificationStatus,
			&item.IsFeatured,
			&item.Rating,
			&item.ReviewCount,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan tradie row: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate tradie rows: %w", err)
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM app.tradie_profiles`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count tradies: %w", err)
	}

	return items, total, nil
}

func (r *Repository) SetTradieVerificationStatus(ctx context.Context, adminUserID int64, tradieID, status, details string) (model.TradieSummary, error) {
	var updated model.TradieSummary

	err := database.InTx(ctx, r.db, func(tx *sql.Tx) error {
		row := tx.QueryRowContext(
			ctx,
			`UPDATE app.tradie_profiles tp
			 SET verification_status = $2,
			     updated_at = NOW()
			 FROM app.users u
			 WHERE tp.id = $1
			   AND u.id = tp.user_id
			 RETURNING
				tp.id,
				tp.user_id,
				u.email,
				tp.business_name,
				tp.verification_status,
				tp.is_featured,
				COALESCE((SELECT AVG(r.rating)::double precision FROM app.reviews r WHERE r.tradie_id = tp.id AND r.status = 'published'), 0) AS rating,
				COALESCE((SELECT COUNT(*)::INT FROM app.reviews r WHERE r.tradie_id = tp.id AND r.status = 'published'), 0) AS review_count,
				tp.created_at,
				tp.updated_at`,
			tradieID,
			status,
		)

		if err := row.Scan(
			&updated.ID,
			&updated.UserID,
			&updated.UserEmail,
			&updated.BusinessName,
			&updated.VerificationStatus,
			&updated.IsFeatured,
			&updated.Rating,
			&updated.ReviewCount,
			&updated.CreatedAt,
			&updated.UpdatedAt,
		); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrTradieNotFound
			}
			return fmt.Errorf("update tradie verification status: %w", err)
		}

		if err := insertAdminAction(ctx, tx, adminUserID, "tradie."+status, "tradie_profile", tradieID, details); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return model.TradieSummary{}, err
	}

	return updated, nil
}

func (r *Repository) SetTradieFeatured(ctx context.Context, adminUserID int64, tradieID string, isFeatured bool, details string) (model.TradieSummary, error) {
	var updated model.TradieSummary

	err := database.InTx(ctx, r.db, func(tx *sql.Tx) error {
		row := tx.QueryRowContext(
			ctx,
			`UPDATE app.tradie_profiles tp
			 SET is_featured = $2,
			     updated_at = NOW()
			 FROM app.users u
			 WHERE tp.id = $1
			   AND u.id = tp.user_id
			 RETURNING
				tp.id,
				tp.user_id,
				u.email,
				tp.business_name,
				tp.verification_status,
				tp.is_featured,
				COALESCE((SELECT AVG(r.rating)::double precision FROM app.reviews r WHERE r.tradie_id = tp.id AND r.status = 'published'), 0) AS rating,
				COALESCE((SELECT COUNT(*)::INT FROM app.reviews r WHERE r.tradie_id = tp.id AND r.status = 'published'), 0) AS review_count,
				tp.created_at,
				tp.updated_at`,
			tradieID,
			isFeatured,
		)

		if err := row.Scan(
			&updated.ID,
			&updated.UserID,
			&updated.UserEmail,
			&updated.BusinessName,
			&updated.VerificationStatus,
			&updated.IsFeatured,
			&updated.Rating,
			&updated.ReviewCount,
			&updated.CreatedAt,
			&updated.UpdatedAt,
		); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrTradieNotFound
			}
			return fmt.Errorf("update tradie featured status: %w", err)
		}

		action := "tradie.feature"
		if !isFeatured {
			action = "tradie.unfeature"
		}
		if err := insertAdminAction(ctx, tx, adminUserID, action, "tradie_profile", tradieID, details); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return model.TradieSummary{}, err
	}

	return updated, nil
}

func (r *Repository) ListJobs(ctx context.Context, page, pageSize int) ([]model.JobSummary, int, error) {
	offset := (page - 1) * pageSize
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT
			j.id,
			j.title,
			j.category_id,
			c.name,
			j.customer_id,
			COALESCE(NULLIF(TRIM(CONCAT(cp.first_name, ' ', cp.last_name)), ''), 'Customer') AS customer_name,
			u.email AS customer_email,
			j.status,
			j.suburb,
			j.postcode,
			j.created_at,
			j.updated_at
		 FROM app.jobs j
		 JOIN app.categories c ON c.id = j.category_id
		 JOIN app.customer_profiles cp ON cp.id = j.customer_id
		 JOIN app.users u ON u.id = cp.user_id
		 ORDER BY j.created_at DESC
		 LIMIT $1 OFFSET $2`,
		pageSize,
		offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list jobs: %w", err)
	}
	defer rows.Close()

	items := make([]model.JobSummary, 0)
	for rows.Next() {
		var item model.JobSummary
		if err := rows.Scan(
			&item.ID,
			&item.Title,
			&item.CategoryID,
			&item.CategoryName,
			&item.CustomerID,
			&item.CustomerName,
			&item.CustomerEmail,
			&item.Status,
			&item.Suburb,
			&item.Postcode,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan job row: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate job rows: %w", err)
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM app.jobs`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count jobs: %w", err)
	}

	return items, total, nil
}

func (r *Repository) GetJobByID(ctx context.Context, jobID string) (model.JobSummary, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT
			j.id,
			j.title,
			j.category_id,
			c.name,
			j.customer_id,
			COALESCE(NULLIF(TRIM(CONCAT(cp.first_name, ' ', cp.last_name)), ''), 'Customer') AS customer_name,
			u.email AS customer_email,
			j.status,
			j.suburb,
			j.postcode,
			j.created_at,
			j.updated_at
		 FROM app.jobs j
		 JOIN app.categories c ON c.id = j.category_id
		 JOIN app.customer_profiles cp ON cp.id = j.customer_id
		 JOIN app.users u ON u.id = cp.user_id
		 WHERE j.id = $1`,
		jobID,
	)

	var out model.JobSummary
	if err := row.Scan(
		&out.ID,
		&out.Title,
		&out.CategoryID,
		&out.CategoryName,
		&out.CustomerID,
		&out.CustomerName,
		&out.CustomerEmail,
		&out.Status,
		&out.Suburb,
		&out.Postcode,
		&out.CreatedAt,
		&out.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.JobSummary{}, ErrJobNotFound
		}
		return model.JobSummary{}, fmt.Errorf("get job by id: %w", err)
	}

	return out, nil
}

func (r *Repository) InsertAdminAction(ctx context.Context, adminUserID int64, actionType, targetType, targetID, details string) error {
	return insertAdminAction(ctx, r.db, adminUserID, actionType, targetType, targetID, details)
}

func insertAdminAction(ctx context.Context, exec database.Executor, adminUserID int64, actionType, targetType, targetID, details string) error {
	if _, err := exec.ExecContext(
		ctx,
		`INSERT INTO app.admin_actions (
			admin_user_id, action_type, target_type, target_id, details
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
