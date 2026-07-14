package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"tradieconnect/backend/internal/modules/matching/dto"
	"tradieconnect/backend/internal/modules/matching/model"
	"tradieconnect/backend/internal/modules/matching/repository"
)

const timestampLayout = "2006-01-02T15:04:05Z07:00"

// Repository defines persistence operations required by matching service.
type Repository interface {
	GetJobForMatching(ctx context.Context, jobID string) (model.JobForMatching, error)
	FindCandidateTradies(ctx context.Context, categoryID int64, suburb, postcode string) ([]model.CandidateTradie, error)
	InsertMatches(ctx context.Context, matches []model.NewJobMatch) error
	GetCustomerProfileIDByUserID(ctx context.Context, userID int64) (string, error)
	JobBelongsToCustomer(ctx context.Context, jobID, customerID string) (bool, error)
	ListByJobID(ctx context.Context, jobID string) ([]model.CustomerJobMatch, error)
	ListByJobIDForAdmin(ctx context.Context, jobID string) ([]model.CustomerJobMatch, error)
	GetTradieProfileIDByUserID(ctx context.Context, userID int64) (string, error)
	ListByTradieID(ctx context.Context, tradieID string, page, pageSize int) ([]model.TradieJobMatch, int, error)
	MarkViewed(ctx context.Context, matchID, tradieID string) error
	GetByIDAndTradieID(ctx context.Context, matchID, tradieID string) (model.TradieJobMatch, error)
}

// FeatureFlagChecker centralizes optional capability checks.
type FeatureFlagChecker interface {
	IsEnabled(ctx context.Context, key string) (bool, error)
}

// Service contains deterministic matching and match retrieval logic.
type Service struct {
	repo         Repository
	featureFlags FeatureFlagChecker
}

func New(repo Repository, featureFlags ...FeatureFlagChecker) *Service {
	var checker FeatureFlagChecker
	if len(featureFlags) > 0 {
		checker = featureFlags[0]
	}

	return &Service{
		repo:         repo,
		featureFlags: checker,
	}
}

// GenerateForJob runs deterministic matching for a specific job id.
func (s *Service) GenerateForJob(ctx context.Context, jobID string) error {
	if _, err := uuid.Parse(jobID); err != nil {
		return ValidationError{Items: []FieldError{{
			Field:   "job_id",
			Message: "job id must be a valid UUID",
		}}}
	}

	job, err := s.repo.GetJobForMatching(ctx, jobID)
	if err != nil {
		if errors.Is(err, repository.ErrJobNotFound) {
			return ErrJobNotFound
		}
		return fmt.Errorf("get job for matching: %w", err)
	}

	if job.Status != "open" {
		// Matching should only produce suggestions for open jobs.
		return nil
	}

	candidates, err := s.repo.FindCandidateTradies(ctx, job.CategoryID, job.Suburb, job.Postcode)
	if err != nil {
		return fmt.Errorf("find candidate tradies: %w", err)
	}

	useSmartScoring := s.isSmartLeadMatchingEnabled(ctx)
	matches := make([]model.NewJobMatch, 0, len(candidates))
	routedAt := time.Now().UTC()
	for _, candidate := range candidates {
		score, reason, breakdown := scoreCandidateBaseline(candidate)
		if useSmartScoring {
			score, reason, breakdown = scoreCandidateSmart(candidate)
		}

		breakdownJSON, marshalErr := json.Marshal(breakdown)
		if marshalErr != nil {
			fallbackScore, fallbackReason, fallbackBreakdown := scoreCandidateBaseline(candidate)
			score = fallbackScore
			reason = fallbackReason
			breakdownJSON, _ = json.Marshal(fallbackBreakdown)
		}

		matches = append(matches, model.NewJobMatch{
			JobID:          job.ID,
			TradieID:       candidate.ID,
			MatchScore:     score,
			MatchReason:    reason,
			LeadScore:      score,
			LeadReason:     reason,
			ScoreBreakdown: breakdownJSON,
			RoutedAt:       routedAt,
		})
	}

	sort.Slice(matches, func(i, j int) bool {
		if matches[i].LeadScore == matches[j].LeadScore {
			return matches[i].TradieID < matches[j].TradieID
		}
		return matches[i].LeadScore > matches[j].LeadScore
	})

	if err := s.repo.InsertMatches(ctx, matches); err != nil {
		return fmt.Errorf("insert job matches: %w", err)
	}

	return nil
}

func (s *Service) GetJobMatchesForCustomer(ctx context.Context, userID int64, jobID string) (dto.CustomerJobMatchesResponse, error) {
	if _, err := uuid.Parse(jobID); err != nil {
		return dto.CustomerJobMatchesResponse{}, ValidationError{Items: []FieldError{{
			Field:   "id",
			Message: "id must be a valid UUID",
		}}}
	}

	customerID, err := s.repo.GetCustomerProfileIDByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrCustomerProfileNotFound) {
			return dto.CustomerJobMatchesResponse{}, ErrCustomerProfileNotFound
		}
		return dto.CustomerJobMatchesResponse{}, fmt.Errorf("resolve customer profile: %w", err)
	}

	belongs, err := s.repo.JobBelongsToCustomer(ctx, jobID, customerID)
	if err != nil {
		return dto.CustomerJobMatchesResponse{}, fmt.Errorf("check job ownership: %w", err)
	}
	if !belongs {
		return dto.CustomerJobMatchesResponse{}, ErrJobNotFound
	}

	items, err := s.repo.ListByJobID(ctx, jobID)
	if err != nil {
		return dto.CustomerJobMatchesResponse{}, fmt.Errorf("list job matches: %w", err)
	}

	mapped := make([]dto.CustomerJobMatchResponse, 0, len(items))
	for _, item := range items {
		mapped = append(mapped, toCustomerJobMatch(item))
	}

	return dto.CustomerJobMatchesResponse{Items: mapped}, nil
}

func (s *Service) GetJobMatchesForAdmin(ctx context.Context, jobID string) (dto.CustomerJobMatchesResponse, error) {
	if _, err := uuid.Parse(jobID); err != nil {
		return dto.CustomerJobMatchesResponse{}, ValidationError{Items: []FieldError{{
			Field:   "id",
			Message: "id must be a valid UUID",
		}}}
	}

	items, err := s.repo.ListByJobIDForAdmin(ctx, jobID)
	if err != nil {
		return dto.CustomerJobMatchesResponse{}, fmt.Errorf("list admin job matches: %w", err)
	}

	mapped := make([]dto.CustomerJobMatchResponse, 0, len(items))
	for _, item := range items {
		mapped = append(mapped, toCustomerJobMatch(item))
	}

	return dto.CustomerJobMatchesResponse{Items: mapped}, nil
}

func (s *Service) ListTradieMatches(ctx context.Context, userID int64, page, pageSize int) (dto.TradieMatchesResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	tradieID, err := s.repo.GetTradieProfileIDByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrTradieProfileNotFound) {
			return dto.TradieMatchesResponse{}, ErrTradieProfileNotFound
		}
		return dto.TradieMatchesResponse{}, fmt.Errorf("resolve tradie profile: %w", err)
	}

	items, total, err := s.repo.ListByTradieID(ctx, tradieID, page, pageSize)
	if err != nil {
		return dto.TradieMatchesResponse{}, fmt.Errorf("list tradie matches: %w", err)
	}

	mapped := make([]dto.TradieJobMatchResponse, 0, len(items))
	for _, item := range items {
		mapped = append(mapped, toTradieJobMatch(item))
	}

	return dto.TradieMatchesResponse{
		Items:    mapped,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, nil
}

func (s *Service) GetTradieMatchByID(ctx context.Context, userID int64, matchID string) (dto.TradieJobMatchResponse, error) {
	if _, err := uuid.Parse(matchID); err != nil {
		return dto.TradieJobMatchResponse{}, ValidationError{Items: []FieldError{{
			Field:   "id",
			Message: "id must be a valid UUID",
		}}}
	}

	tradieID, err := s.repo.GetTradieProfileIDByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrTradieProfileNotFound) {
			return dto.TradieJobMatchResponse{}, ErrTradieProfileNotFound
		}
		return dto.TradieJobMatchResponse{}, fmt.Errorf("resolve tradie profile: %w", err)
	}

	if err := s.repo.MarkViewed(ctx, matchID, tradieID); err != nil {
		return dto.TradieJobMatchResponse{}, fmt.Errorf("mark match viewed: %w", err)
	}

	item, err := s.repo.GetByIDAndTradieID(ctx, matchID, tradieID)
	if err != nil {
		if errors.Is(err, repository.ErrMatchNotFound) {
			return dto.TradieJobMatchResponse{}, ErrMatchNotFound
		}
		return dto.TradieJobMatchResponse{}, fmt.Errorf("get tradie match by id: %w", err)
	}

	return toTradieJobMatch(item), nil
}

func scoreCandidateBaseline(candidate model.CandidateTradie) (int, string, model.ScoreBreakdown) {
	breakdown := model.ScoreBreakdown{
		CategoryFit: 35,
	}
	reasons := []string{"strong category match"}
	score := breakdown.CategoryFit

	if candidate.PostcodeMatch {
		breakdown.LocationFit = 25
		reasons = append(reasons, "serves this postcode")
	} else if candidate.SuburbMatch {
		breakdown.LocationFit = 20
		reasons = append(reasons, "serves this suburb")
	}

	if candidate.Rating > 0 {
		breakdown.RatingFit = clampInt(int(math.Round((candidate.Rating/5.0)*15.0)), 0, 15)
		reasons = append(reasons, "highly rated")
	}
	breakdown.ResponseFit = 5
	breakdown.Availability = 5
	breakdown.Verification = verificationScore(candidate.VerificationStatus)

	if len(reasons) == 0 {
		reasons = append(reasons, "category and service area match")
	}

	score += breakdown.LocationFit + breakdown.RatingFit + breakdown.ResponseFit + breakdown.Availability + breakdown.Verification
	return score, strings.Join(reasons, "; "), breakdown
}

func scoreCandidateSmart(candidate model.CandidateTradie) (int, string, model.ScoreBreakdown) {
	breakdown := model.ScoreBreakdown{
		CategoryFit: 35,
	}

	reasons := []string{"strong category match"}
	if candidate.PostcodeMatch {
		breakdown.LocationFit = 25
		reasons = append(reasons, "strong postcode fit")
	} else if candidate.SuburbMatch {
		breakdown.LocationFit = 20
		reasons = append(reasons, "strong suburb fit")
	}

	breakdown.RatingFit = clampInt(int(math.Round((candidate.Rating/5.0)*15.0)), 0, 15)
	if breakdown.RatingFit >= 12 {
		reasons = append(reasons, "highly rated")
	}

	breakdown.ResponseFit = responseSpeedScore(candidate)
	if breakdown.ResponseFit >= 7 {
		reasons = append(reasons, "fast responder")
	}

	breakdown.Availability = availabilityScore(candidate)
	if breakdown.Availability >= 7 {
		reasons = append(reasons, "good current availability")
	}

	breakdown.Verification = verificationScore(candidate.VerificationStatus)
	if breakdown.Verification == 5 {
		reasons = append(reasons, "verified tradie")
	}

	if candidate.IsFeatured {
		reasons = append(reasons, "featured listing")
	}
	if candidate.TotalQuotes >= 5 && candidate.AcceptedQuotes > 0 {
		winRate := (float64(candidate.AcceptedQuotes) / float64(candidate.TotalQuotes)) * 100
		if winRate >= 30 {
			reasons = append(reasons, "strong quote win history")
		}
	}

	if len(reasons) == 0 {
		reasons = append(reasons, "strong service fit")
	}

	score := breakdown.CategoryFit + breakdown.LocationFit + breakdown.RatingFit + breakdown.ResponseFit + breakdown.Availability + breakdown.Verification
	return clampInt(score, 0, 100), strings.Join(reasons, "; "), breakdown
}

func responseSpeedScore(candidate model.CandidateTradie) int {
	if !candidate.AverageResponseMins.Valid {
		return 6 // neutral default when no history exists
	}

	value := candidate.AverageResponseMins.Float64
	switch {
	case value <= 20:
		return 10
	case value <= 60:
		return 8
	case value <= 180:
		return 6
	case value <= 480:
		return 4
	default:
		return 2
	}
}

func availabilityScore(candidate model.CandidateTradie) int {
	switch {
	case candidate.ActiveLeadCount <= 1:
		return 10
	case candidate.ActiveLeadCount <= 3:
		return 8
	case candidate.ActiveLeadCount <= 6:
		return 6
	case candidate.ActiveLeadCount <= 10:
		return 4
	default:
		return 2
	}
}

func verificationScore(status string) int {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "verified":
		return 5
	case "pending":
		return 2
	default:
		return 0
	}
}

func clampInt(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func (s *Service) isSmartLeadMatchingEnabled(ctx context.Context) bool {
	if s.featureFlags == nil {
		return false
	}

	enabled, err := s.featureFlags.IsEnabled(ctx, "smart_lead_matching")
	if err != nil {
		return false
	}

	return enabled
}

func toCustomerJobMatch(item model.CustomerJobMatch) dto.CustomerJobMatchResponse {
	breakdown := decodeScoreBreakdown(item.ScoreBreakdown)
	var routedAt *string
	if item.RoutedAt.Valid {
		value := item.RoutedAt.Time.UTC().Format(timestampLayout)
		routedAt = &value
	}

	return dto.CustomerJobMatchResponse{
		ID:             item.ID,
		JobID:          item.JobID,
		TradieID:       item.TradieID,
		MatchScore:     item.MatchScore,
		MatchReason:    item.MatchReason,
		LeadScore:      item.LeadScore,
		LeadReason:     item.LeadReason,
		ScoreBreakdown: breakdown,
		RoutedAt:       routedAt,
		Status:         dto.MatchStatus(item.Status),
		CreatedAt:      item.CreatedAt.UTC().Format(timestampLayout),
		UpdatedAt:      item.UpdatedAt.UTC().Format(timestampLayout),
		Tradie: dto.TradieSummaryResponse{
			ID:           item.TradieID,
			BusinessName: item.BusinessName,
			Description:  item.Description,
			Phone:        item.Phone,
			Website:      item.Website,
			Rating:       item.Rating,
		},
	}
}

func toTradieJobMatch(item model.TradieJobMatch) dto.TradieJobMatchResponse {
	var budgetMin *float64
	if item.BudgetMin.Valid {
		value := item.BudgetMin.Float64
		budgetMin = &value
	}

	var budgetMax *float64
	if item.BudgetMax.Valid {
		value := item.BudgetMax.Float64
		budgetMax = &value
	}

	breakdown := decodeScoreBreakdown(item.ScoreBreakdown)
	var routedAt *string
	if item.RoutedAt.Valid {
		value := item.RoutedAt.Time.UTC().Format(timestampLayout)
		routedAt = &value
	}

	return dto.TradieJobMatchResponse{
		ID:             item.ID,
		JobID:          item.JobID,
		TradieID:       item.TradieID,
		MatchScore:     item.MatchScore,
		MatchReason:    item.MatchReason,
		LeadScore:      item.LeadScore,
		LeadReason:     item.LeadReason,
		ScoreBreakdown: breakdown,
		RoutedAt:       routedAt,
		Status:         dto.MatchStatus(item.Status),
		CreatedAt:      item.CreatedAt.UTC().Format(timestampLayout),
		UpdatedAt:      item.UpdatedAt.UTC().Format(timestampLayout),
		Job: dto.JobSummaryResponse{
			ID:            item.JobID,
			CategoryID:    item.CategoryID,
			Title:         item.Title,
			Description:   item.Description,
			Urgency:       item.Urgency,
			PreferredTime: item.PreferredTime,
			Suburb:        item.Suburb,
			Postcode:      item.Postcode,
			BudgetMin:     budgetMin,
			BudgetMax:     budgetMax,
			PropertyType:  item.PropertyType,
			Status:        item.JobStatus,
		},
	}
}

func decodeScoreBreakdown(raw json.RawMessage) dto.ScoreBreakdownResponse {
	if len(raw) == 0 {
		return dto.ScoreBreakdownResponse{}
	}

	var decoded dto.ScoreBreakdownResponse
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return dto.ScoreBreakdownResponse{}
	}

	return decoded
}
