package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"tradieconnect/backend/internal/modules/tradies/dto"
	"tradieconnect/backend/internal/modules/tradies/model"
	"tradieconnect/backend/internal/platform/database"
)

// Repository isolates database operations for tradie onboarding.
type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CountExistingCategories(ctx context.Context, categoryIDs []int64) (int, error) {
	if len(categoryIDs) == 0 {
		return 0, nil
	}

	query := `SELECT COUNT(*) FROM app.categories WHERE id = ANY($1)`
	var count int
	if err := r.db.QueryRowContext(ctx, query, pq.Array(categoryIDs)).Scan(&count); err != nil {
		return 0, fmt.Errorf("count existing categories: %w", err)
	}

	return count, nil
}

func (r *Repository) CreateProfile(ctx context.Context, userID int64, input dto.UpsertProfileRequest) (model.TradieProfile, error) {
	var created model.TradieProfile

	err := database.InTx(ctx, r.db, func(tx *sql.Tx) error {
		profileID := uuid.New().String()

		row := tx.QueryRowContext(
			ctx,
			`INSERT INTO app.tradie_profiles (
				id, user_id, business_name, description, phone, website
			)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id, user_id, business_name, description, phone, website, verification_status, is_featured, rating, 0::INT, created_at, updated_at`,
			profileID,
			userID,
			input.BusinessName,
			input.Description,
			input.Phone,
			input.Website,
		)

		if err := scanTradieProfileRow(row, &created); err != nil {
			if isUniqueViolation(err) {
				return ErrTradieProfileConflict
			}
			return fmt.Errorf("insert tradie profile: %w", err)
		}

		if err := replaceMappings(ctx, tx, created.ID, input.CategoryIDs, input.ServiceAreas); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return model.TradieProfile{}, err
	}

	return r.GetByID(ctx, created.ID)
}

func (r *Repository) UpdateProfile(ctx context.Context, profileID string, userID int64, input dto.UpsertProfileRequest) (model.TradieProfile, error) {
	err := database.InTx(ctx, r.db, func(tx *sql.Tx) error {
		row := tx.QueryRowContext(
			ctx,
			`UPDATE app.tradie_profiles
			 SET business_name = $3,
			     description = $4,
			     phone = $5,
			     website = $6,
			     updated_at = NOW()
			 WHERE id = $1 AND user_id = $2
			 RETURNING id`,
			profileID,
			userID,
			input.BusinessName,
			input.Description,
			input.Phone,
			input.Website,
		)

		var updatedID string
		if err := row.Scan(&updatedID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrTradieProfileNotFound
			}
			if isUniqueViolation(err) {
				return ErrTradieProfileConflict
			}
			return fmt.Errorf("update tradie profile: %w", err)
		}

		if err := replaceMappings(ctx, tx, updatedID, input.CategoryIDs, input.ServiceAreas); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return model.TradieProfile{}, err
	}

	return r.GetByID(ctx, profileID)
}

func (r *Repository) GetByUserID(ctx context.Context, userID int64) (model.TradieProfile, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT
			tp.id,
			tp.user_id,
			tp.business_name,
			tp.description,
			tp.phone,
			tp.website,
			tp.verification_status,
			tp.is_featured,
			COALESCE(rs.average_rating, 0) AS rating,
			COALESCE(rs.review_count, 0) AS review_count,
			tp.created_at,
			tp.updated_at
		 FROM app.tradie_profiles tp
		 LEFT JOIN (
			SELECT tradie_id, AVG(rating)::double precision AS average_rating, COUNT(*)::INT AS review_count
			FROM app.reviews
			WHERE status = 'published'
			GROUP BY tradie_id
		 ) rs ON rs.tradie_id = tp.id
		 WHERE tp.user_id = $1`,
		userID,
	)

	var profile model.TradieProfile
	if err := scanTradieProfileRow(row, &profile); err != nil {
		return model.TradieProfile{}, mapRowError(err)
	}

	if err := r.attachAssociations(ctx, &profile); err != nil {
		return model.TradieProfile{}, err
	}

	return profile, nil
}

func (r *Repository) GetByID(ctx context.Context, profileID string) (model.TradieProfile, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT
			tp.id,
			tp.user_id,
			tp.business_name,
			tp.description,
			tp.phone,
			tp.website,
			tp.verification_status,
			tp.is_featured,
			COALESCE(rs.average_rating, 0) AS rating,
			COALESCE(rs.review_count, 0) AS review_count,
			tp.created_at,
			tp.updated_at
		 FROM app.tradie_profiles tp
		 LEFT JOIN (
			SELECT tradie_id, AVG(rating)::double precision AS average_rating, COUNT(*)::INT AS review_count
			FROM app.reviews
			WHERE status = 'published'
			GROUP BY tradie_id
		 ) rs ON rs.tradie_id = tp.id
		 WHERE tp.id = $1`,
		profileID,
	)

	var profile model.TradieProfile
	if err := scanTradieProfileRow(row, &profile); err != nil {
		return model.TradieProfile{}, mapRowError(err)
	}

	if err := r.attachAssociations(ctx, &profile); err != nil {
		return model.TradieProfile{}, err
	}

	return profile, nil
}

func (r *Repository) List(ctx context.Context, query dto.ListTradiesQuery) ([]model.TradieProfile, int, error) {
	offset := (query.Page - 1) * query.PageSize

	whereClause, args, err := buildTradieListWhere(query)
	if err != nil {
		return nil, 0, err
	}

	sortClause := tradieSortClause(query.Sort)
	selectSQL := fmt.Sprintf(`SELECT
			tp.id,
			tp.user_id,
			tp.business_name,
			tp.description,
			tp.phone,
			tp.website,
			tp.verification_status,
			tp.is_featured,
			COALESCE(rs.average_rating, 0) AS rating,
			COALESCE(rs.review_count, 0) AS review_count,
			tp.created_at,
			tp.updated_at
		 FROM app.tradie_profiles tp
		 LEFT JOIN (
			SELECT tradie_id, AVG(rating)::double precision AS average_rating, COUNT(*)::INT AS review_count
			FROM app.reviews
			WHERE status = 'published'
			GROUP BY tradie_id
		 ) rs ON rs.tradie_id = tp.id
		 WHERE %s
		 ORDER BY %s
		 LIMIT $%d OFFSET $%d`,
		whereClause,
		sortClause,
		len(args)+1,
		len(args)+2,
	)
	selectArgs := append(append([]interface{}{}, args...), query.PageSize, offset)

	rows, err := r.db.QueryContext(ctx, selectSQL, selectArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list tradie profiles: %w", err)
	}
	defer rows.Close()

	items := make([]model.TradieProfile, 0)
	for rows.Next() {
		var profile model.TradieProfile
		if err := rows.Scan(
			&profile.ID,
			&profile.UserID,
			&profile.BusinessName,
			&profile.Description,
			&profile.Phone,
			&profile.Website,
			&profile.VerificationStatus,
			&profile.IsFeatured,
			&profile.Rating,
			&profile.ReviewCount,
			&profile.CreatedAt,
			&profile.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan tradie profile row: %w", err)
		}
		items = append(items, profile)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate tradie profile rows: %w", err)
	}

	countSQL := fmt.Sprintf(`SELECT COUNT(*)
		FROM app.tradie_profiles tp
		LEFT JOIN (
			SELECT tradie_id, AVG(rating)::double precision AS average_rating
			FROM app.reviews
			WHERE status = 'published'
			GROUP BY tradie_id
		) rs ON rs.tradie_id = tp.id
		WHERE %s`, whereClause)

	var total int
	if err := r.db.QueryRowContext(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count tradie profiles: %w", err)
	}

	if len(items) == 0 {
		return items, total, nil
	}

	if err := r.attachAssociationsBatch(ctx, items); err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func buildTradieListWhere(query dto.ListTradiesQuery) (string, []interface{}, error) {
	conditions := []string{"tp.verification_status <> 'rejected'"}
	args := make([]interface{}, 0, 8)

	if query.Verified != nil && *query.Verified {
		conditions = append(conditions, "tp.verification_status = 'verified'")
	}
	if query.Featured != nil && *query.Featured {
		conditions = append(conditions, "tp.is_featured = TRUE")
	}
	if query.MinRating != nil {
		args = append(args, *query.MinRating)
		conditions = append(conditions, fmt.Sprintf("COALESCE(rs.average_rating, 0) >= $%d", len(args)))
	}
	if query.Postcode != "" {
		args = append(args, strings.TrimSpace(query.Postcode))
		// Use EXISTS to keep one-row-per-tradie without GROUP BY / DISTINCT on the main query.
		conditions = append(conditions, fmt.Sprintf(`EXISTS (
			SELECT 1
			FROM app.service_areas sa
			WHERE sa.tradie_id = tp.id
			  AND sa.postcode = $%d
		)`, len(args)))
	}
	if query.Suburb != "" {
		args = append(args, "%"+strings.TrimSpace(query.Suburb)+"%")
		// Use EXISTS to avoid duplicate tradie rows when multiple service areas match.
		conditions = append(conditions, fmt.Sprintf(`EXISTS (
			SELECT 1
			FROM app.service_areas sa
			WHERE sa.tradie_id = tp.id
			  AND sa.city ILIKE $%d
		)`, len(args)))
	}
	if query.Category != "" {
		if categoryID, parseErr := strconv.ParseInt(query.Category, 10, 64); parseErr == nil {
			args = append(args, categoryID)
			conditions = append(conditions, fmt.Sprintf(`EXISTS (
				SELECT 1
				FROM app.tradie_categories tc
				WHERE tc.tradie_id = tp.id
				  AND tc.category_id = $%d
			)`, len(args)))
		} else {
			args = append(args, strings.ToLower(strings.TrimSpace(query.Category)))
			conditions = append(conditions, fmt.Sprintf(`EXISTS (
				SELECT 1
				FROM app.tradie_categories tc
				JOIN app.categories c ON c.id = tc.category_id
				WHERE tc.tradie_id = tp.id
				  AND LOWER(c.slug) = $%d
			)`, len(args)))
		}
	}
	if query.Search != "" {
		args = append(args, "%"+strings.TrimSpace(query.Search)+"%")
		conditions = append(conditions, fmt.Sprintf(`(
			tp.business_name ILIKE $%d
			OR tp.description ILIKE $%d
		)`, len(args), len(args)))
	}

	return strings.Join(conditions, " AND "), args, nil
}

func tradieSortClause(sort string) string {
	switch sort {
	case "rating_desc":
		return "COALESCE(rs.average_rating, 0) DESC, tp.is_featured DESC, tp.business_name ASC"
	case "rating_asc":
		return "COALESCE(rs.average_rating, 0) ASC, tp.is_featured DESC, tp.business_name ASC"
	case "newest":
		return "tp.created_at DESC, tp.is_featured DESC, tp.business_name ASC"
	case "name_desc":
		return "tp.business_name DESC"
	case "name_asc":
		return "tp.business_name ASC"
	case "featured":
		fallthrough
	default:
		return "tp.is_featured DESC, COALESCE(rs.average_rating, 0) DESC, tp.business_name ASC"
	}
}

func replaceMappings(ctx context.Context, tx *sql.Tx, profileID string, categoryIDs []int64, areas []dto.ServiceAreaInput) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM app.tradie_categories WHERE tradie_id = $1`, profileID); err != nil {
		return fmt.Errorf("clear tradie categories: %w", err)
	}

	for _, categoryID := range categoryIDs {
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO app.tradie_categories (tradie_id, category_id) VALUES ($1, $2)`,
			profileID,
			categoryID,
		); err != nil {
			return fmt.Errorf("insert tradie category mapping: %w", err)
		}
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM app.service_areas WHERE tradie_id = $1`, profileID); err != nil {
		return fmt.Errorf("clear tradie service areas: %w", err)
	}

	for _, area := range areas {
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO app.service_areas (tradie_id, city, postcode) VALUES ($1, $2, $3)`,
			profileID,
			area.City,
			area.Postcode,
		); err != nil {
			return fmt.Errorf("insert service area: %w", err)
		}
	}

	return nil
}

func (r *Repository) attachAssociations(ctx context.Context, profile *model.TradieProfile) error {
	categories, err := r.getCategoriesByTradieID(ctx, profile.ID)
	if err != nil {
		return err
	}

	serviceAreas, err := r.getServiceAreasByTradieID(ctx, profile.ID)
	if err != nil {
		return err
	}

	profile.Categories = categories
	profile.ServiceAreas = serviceAreas
	return nil
}

func (r *Repository) attachAssociationsBatch(ctx context.Context, items []model.TradieProfile) error {
	for i := range items {
		if err := r.attachAssociations(ctx, &items[i]); err != nil {
			return err
		}
	}

	return nil
}

func (r *Repository) getCategoriesByTradieID(ctx context.Context, tradieID string) ([]model.Category, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT c.id, c.name, c.slug
		 FROM app.tradie_categories tc
		 JOIN app.categories c ON c.id = tc.category_id
		 WHERE tc.tradie_id = $1
		 ORDER BY c.name ASC`,
		tradieID,
	)
	if err != nil {
		return nil, fmt.Errorf("get tradie categories: %w", err)
	}
	defer rows.Close()

	categories := make([]model.Category, 0)
	for rows.Next() {
		var category model.Category
		if err := rows.Scan(&category.ID, &category.Name, &category.Slug); err != nil {
			return nil, fmt.Errorf("scan tradie category: %w", err)
		}
		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tradie categories: %w", err)
	}

	return categories, nil
}

func (r *Repository) getServiceAreasByTradieID(ctx context.Context, tradieID string) ([]model.ServiceArea, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, city, postcode
		 FROM app.service_areas
		 WHERE tradie_id = $1
		 ORDER BY city ASC, postcode ASC`,
		tradieID,
	)
	if err != nil {
		return nil, fmt.Errorf("get tradie service areas: %w", err)
	}
	defer rows.Close()

	areas := make([]model.ServiceArea, 0)
	for rows.Next() {
		var area model.ServiceArea
		if err := rows.Scan(&area.ID, &area.City, &area.Postcode); err != nil {
			return nil, fmt.Errorf("scan service area: %w", err)
		}
		areas = append(areas, area)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate service areas: %w", err)
	}

	return areas, nil
}

func scanTradieProfileRow(row *sql.Row, out *model.TradieProfile) error {
	if err := row.Scan(
		&out.ID,
		&out.UserID,
		&out.BusinessName,
		&out.Description,
		&out.Phone,
		&out.Website,
		&out.VerificationStatus,
		&out.IsFeatured,
		&out.Rating,
		&out.ReviewCount,
		&out.CreatedAt,
		&out.UpdatedAt,
	); err != nil {
		return err
	}

	return nil
}

func mapRowError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrTradieProfileNotFound
	}
	return fmt.Errorf("query tradie profile: %w", err)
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
	return strings.Contains(details, "user_id") || strings.Contains(details, "business_name")
}
