package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/lib/pq"

	"tradieconnect/backend/internal/modules/quotes/dto"
	"tradieconnect/backend/internal/modules/quotes/model"
	"tradieconnect/backend/internal/platform/database"
)

// Repository isolates quote persistence and ownership checks.
type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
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

func (r *Repository) GetMatchByIDAndTradieID(ctx context.Context, matchID, tradieID string) (model.MatchForQuote, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT jm.id, jm.job_id, jm.tradie_id, jm.status, j.status
		 FROM app.job_matches jm
		 JOIN app.jobs j ON j.id = jm.job_id
		 WHERE jm.id = $1 AND jm.tradie_id = $2`,
		matchID,
		tradieID,
	)

	var out model.MatchForQuote
	if err := row.Scan(&out.ID, &out.JobID, &out.TradieID, &out.MatchStatus, &out.JobStatus); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.MatchForQuote{}, ErrMatchNotFound
		}
		return model.MatchForQuote{}, fmt.Errorf("get match by id and tradie id: %w", err)
	}

	return out, nil
}

func (r *Repository) Create(ctx context.Context, jobID, tradieID string, input dto.SubmitQuoteRequest) (model.Quote, error) {
	row := r.db.QueryRowContext(
		ctx,
		`WITH inserted AS (
			INSERT INTO app.quotes (job_id, tradie_id, amount, message, estimated_timeline, status)
			VALUES ($1, $2, $3, $4, $5, 'submitted')
			RETURNING id, job_id, tradie_id, amount, message, estimated_timeline, status, created_at, updated_at
		 )
		 SELECT
			i.id,
			i.job_id,
			i.tradie_id,
			i.amount,
			i.message,
			i.estimated_timeline,
			i.status,
			i.created_at,
			i.updated_at,
			tp.business_name,
			tp.rating
		 FROM inserted i
		 JOIN app.tradie_profiles tp ON tp.id = i.tradie_id`,
		jobID,
		tradieID,
		input.Amount,
		input.Message,
		input.EstimatedTimeline,
	)

	var out model.Quote
	if err := scanQuoteRow(row, &out); err != nil {
		if isUniqueQuoteViolation(err) {
			return model.Quote{}, ErrQuoteAlreadyExists
		}
		return model.Quote{}, fmt.Errorf("create quote: %w", err)
	}

	return out, nil
}

func (r *Repository) GetByJobAndTradieID(ctx context.Context, jobID, tradieID string) (model.Quote, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT
			q.id,
			q.job_id,
			q.tradie_id,
			q.amount,
			q.message,
			q.estimated_timeline,
			q.status,
			q.created_at,
			q.updated_at,
			tp.business_name,
			tp.rating
		 FROM app.quotes q
		 JOIN app.tradie_profiles tp ON tp.id = q.tradie_id
		 WHERE q.job_id = $1 AND q.tradie_id = $2`,
		jobID,
		tradieID,
	)

	var out model.Quote
	if err := scanQuoteRow(row, &out); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Quote{}, ErrQuoteNotFound
		}
		return model.Quote{}, fmt.Errorf("get quote by job and tradie id: %w", err)
	}

	return out, nil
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

func (r *Repository) ListByJobID(ctx context.Context, jobID string) ([]model.Quote, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT
			q.id,
			q.job_id,
			q.tradie_id,
			q.amount,
			q.message,
			q.estimated_timeline,
			q.status,
			q.created_at,
			q.updated_at,
			tp.business_name,
			tp.rating
		 FROM app.quotes q
		 JOIN app.tradie_profiles tp ON tp.id = q.tradie_id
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
		return nil, fmt.Errorf("list quotes by job id: %w", err)
	}
	defer rows.Close()

	items := make([]model.Quote, 0)
	for rows.Next() {
		var out model.Quote
		if err := rows.Scan(
			&out.ID,
			&out.JobID,
			&out.TradieID,
			&out.Amount,
			&out.Message,
			&out.EstimatedTimeline,
			&out.Status,
			&out.CreatedAt,
			&out.UpdatedAt,
			&out.TradieBusinessName,
			&out.TradieRating,
		); err != nil {
			return nil, fmt.Errorf("scan quote row: %w", err)
		}
		items = append(items, out)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate quote rows: %w", err)
	}

	return items, nil
}

func (r *Repository) GetByIDAndCustomerID(ctx context.Context, quoteID, customerID string) (model.Quote, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT
			q.id,
			q.job_id,
			q.tradie_id,
			q.amount,
			q.message,
			q.estimated_timeline,
			q.status,
			q.created_at,
			q.updated_at,
			tp.business_name,
			tp.rating
		 FROM app.quotes q
		 JOIN app.jobs j ON j.id = q.job_id
		 JOIN app.tradie_profiles tp ON tp.id = q.tradie_id
		 WHERE q.id = $1 AND j.customer_id = $2`,
		quoteID,
		customerID,
	)

	var out model.Quote
	if err := scanQuoteRow(row, &out); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Quote{}, ErrQuoteNotFound
		}
		return model.Quote{}, fmt.Errorf("get quote by id and customer id: %w", err)
	}

	return out, nil
}

func (r *Repository) GetByIDAndTradieID(ctx context.Context, quoteID, tradieID string) (model.Quote, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT
			q.id,
			q.job_id,
			q.tradie_id,
			q.amount,
			q.message,
			q.estimated_timeline,
			q.status,
			q.created_at,
			q.updated_at,
			tp.business_name,
			tp.rating
		 FROM app.quotes q
		 JOIN app.tradie_profiles tp ON tp.id = q.tradie_id
		 WHERE q.id = $1 AND q.tradie_id = $2`,
		quoteID,
		tradieID,
	)

	var out model.Quote
	if err := scanQuoteRow(row, &out); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Quote{}, ErrQuoteNotFound
		}
		return model.Quote{}, fmt.Errorf("get quote by id and tradie id: %w", err)
	}

	return out, nil
}

func (r *Repository) MarkMatchQuoted(ctx context.Context, matchID, tradieID string) error {
	if _, err := r.db.ExecContext(
		ctx,
		`UPDATE app.job_matches
		 SET status = 'quoted', updated_at = NOW()
		 WHERE id = $1 AND tradie_id = $2 AND status IN ('suggested', 'viewed')`,
		matchID,
		tradieID,
	); err != nil {
		return fmt.Errorf("mark match quoted: %w", err)
	}

	return nil
}

func (r *Repository) AcceptQuoteAndRejectCompeting(ctx context.Context, quoteID, jobID, tradieID string) error {
	return database.InTx(ctx, r.db, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(
			ctx,
			`UPDATE app.quotes
			 SET status = 'accepted', updated_at = NOW()
			 WHERE id = $1 AND job_id = $2 AND tradie_id = $3 AND status = 'submitted'`,
			quoteID,
			jobID,
			tradieID,
		)
		if err != nil {
			return fmt.Errorf("accept quote: %w", err)
		}

		rowsAffected, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("read accept quote rows affected: %w", err)
		}
		if rowsAffected == 0 {
			return ErrQuoteStatusConflict
		}

		if _, err := tx.ExecContext(
			ctx,
			`UPDATE app.quotes
			 SET status = 'rejected', updated_at = NOW()
			 WHERE job_id = $1 AND id <> $2 AND status = 'submitted'`,
			jobID,
			quoteID,
		); err != nil {
			return fmt.Errorf("reject competing quotes: %w", err)
		}

		// Match status mirrors quote outcomes for tradie lead visibility.
		if _, err := tx.ExecContext(
			ctx,
			`UPDATE app.job_matches
			 SET status = 'quoted', updated_at = NOW()
			 WHERE job_id = $1 AND tradie_id = $2`,
			jobID,
			tradieID,
		); err != nil {
			return fmt.Errorf("mark accepted tradie match quoted: %w", err)
		}

		if _, err := tx.ExecContext(
			ctx,
			`UPDATE app.job_matches
			 SET status = 'rejected', updated_at = NOW()
			 WHERE job_id = $1 AND tradie_id <> $2 AND status IN ('suggested', 'viewed', 'quoted')`,
			jobID,
			tradieID,
		); err != nil {
			return fmt.Errorf("mark competing tradie matches rejected: %w", err)
		}

		return nil
	})
}

func (r *Repository) RejectQuoteForCustomer(ctx context.Context, quoteID, jobID, tradieID string) error {
	return database.InTx(ctx, r.db, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(
			ctx,
			`UPDATE app.quotes
			 SET status = 'rejected', updated_at = NOW()
			 WHERE id = $1 AND job_id = $2 AND tradie_id = $3 AND status = 'submitted'`,
			quoteID,
			jobID,
			tradieID,
		)
		if err != nil {
			return fmt.Errorf("reject quote: %w", err)
		}

		rowsAffected, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("read reject quote rows affected: %w", err)
		}
		if rowsAffected == 0 {
			return ErrQuoteStatusConflict
		}

		if _, err := tx.ExecContext(
			ctx,
			`UPDATE app.job_matches
			 SET status = 'rejected', updated_at = NOW()
			 WHERE job_id = $1 AND tradie_id = $2 AND status IN ('suggested', 'viewed', 'quoted')`,
			jobID,
			tradieID,
		); err != nil {
			return fmt.Errorf("mark tradie match rejected: %w", err)
		}

		return nil
	})
}

func scanQuoteRow(row *sql.Row, out *model.Quote) error {
	if err := row.Scan(
		&out.ID,
		&out.JobID,
		&out.TradieID,
		&out.Amount,
		&out.Message,
		&out.EstimatedTimeline,
		&out.Status,
		&out.CreatedAt,
		&out.UpdatedAt,
		&out.TradieBusinessName,
		&out.TradieRating,
	); err != nil {
		return err
	}

	return nil
}

func isUniqueQuoteViolation(err error) bool {
	var pqErr *pq.Error
	if !errors.As(err, &pqErr) {
		return false
	}
	if string(pqErr.Code) != "23505" {
		return false
	}

	details := strings.ToLower(pqErr.Constraint + " " + pqErr.Detail + " " + pqErr.Message)
	return strings.Contains(details, "quotes_unique_job_tradie") ||
		(strings.Contains(details, "job_id") && strings.Contains(details, "tradie_id"))
}
