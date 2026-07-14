package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"tradieconnect/backend/internal/modules/availability/dto"
	"tradieconnect/backend/internal/modules/availability/model"
	"tradieconnect/backend/internal/modules/availability/repository"
)

const (
	maxCategoryLimit = 100
	maxSuburbLimit   = 200
)

// Repository defines availability persistence/aggregation requirements.
type Repository interface {
	ResolveCategory(ctx context.Context, value string) (model.CategoryRef, error)
	ListCategorySignals(ctx context.Context, filter model.Filter) ([]model.CategorySignal, error)
	ListSuburbSignals(ctx context.Context, filter model.Filter) ([]model.SuburbSignal, error)
	GetCategoryLocationSignal(ctx context.Context, categoryID int64, suburb, postcode string) (model.SnapshotSignal, error)
}

// FeatureFlagChecker centralizes optional capability checks.
type FeatureFlagChecker interface {
	IsEnabled(ctx context.Context, key string) (bool, error)
}

// Service computes deterministic marketplace availability signals.
type Service struct {
	repo         Repository
	featureFlags FeatureFlagChecker
}

func New(repo Repository, featureFlags FeatureFlagChecker) *Service {
	return &Service{
		repo:         repo,
		featureFlags: featureFlags,
	}
}

func (s *Service) ListCategories(ctx context.Context, filter model.Filter) (dto.CategoryAvailabilityResponse, error) {
	normalized := normalizeFilter(filter)
	if normalized.Limit > maxCategoryLimit {
		return dto.CategoryAvailabilityResponse{}, ValidationError{Items: []FieldError{{
			Field:   "limit",
			Message: "limit must be 100 or lower",
		}}}
	}

	enabled := s.isEnabled(ctx)
	if !enabled {
		return dto.CategoryAvailabilityResponse{
			Enabled: false,
			Location: dto.LocationFilter{
				Suburb:   normalized.Suburb,
				Postcode: normalized.Postcode,
			},
			Items: []dto.CategoryAvailabilityItem{},
		}, nil
	}

	rows, err := s.repo.ListCategorySignals(ctx, normalized)
	if err != nil {
		return dto.CategoryAvailabilityResponse{}, fmt.Errorf("list category availability signals: %w", err)
	}

	items := make([]dto.CategoryAvailabilityItem, 0, len(rows))
	for _, row := range rows {
		metrics := computeMetrics(
			row.ActiveTradies,
			row.RecentJobs,
			row.CompletedJobs,
			row.RecentQuotes,
			row.AcceptedQuotes,
		)
		items = append(items, dto.CategoryAvailabilityItem{
			CategoryID:             row.CategoryID,
			CategoryName:           row.CategoryName,
			CategorySlug:           row.CategorySlug,
			AvailabilityLevel:      metrics.Level,
			AvailabilityScore:      metrics.Score,
			ActiveTradies:          row.ActiveTradies,
			RecentJobs:             row.RecentJobs,
			RecentQuotes:           row.RecentQuotes,
			LeadAcceptanceRate:     round1(metrics.LeadAcceptanceRate),
			JobCompletionRate:      round1(metrics.JobCompletionRate),
			AverageResponseMinutes: roundPtr1(row.AverageResponseMinutes),
		})
	}

	return dto.CategoryAvailabilityResponse{
		Enabled: true,
		Location: dto.LocationFilter{
			Suburb:   normalized.Suburb,
			Postcode: normalized.Postcode,
		},
		Items: items,
	}, nil
}

func (s *Service) ListSuburbs(ctx context.Context, filter model.Filter) (dto.SuburbAvailabilityResponse, error) {
	normalized := normalizeFilter(filter)
	if normalized.Limit > maxSuburbLimit {
		return dto.SuburbAvailabilityResponse{}, ValidationError{Items: []FieldError{{
			Field:   "limit",
			Message: "limit must be 200 or lower",
		}}}
	}

	enabled := s.isEnabled(ctx)
	if !enabled {
		return dto.SuburbAvailabilityResponse{
			Enabled:  false,
			Category: normalized.Category,
			Items:    []dto.SuburbAvailabilityItem{},
		}, nil
	}

	rows, err := s.repo.ListSuburbSignals(ctx, normalized)
	if err != nil {
		return dto.SuburbAvailabilityResponse{}, fmt.Errorf("list suburb availability signals: %w", err)
	}

	items := make([]dto.SuburbAvailabilityItem, 0, len(rows))
	for _, row := range rows {
		metrics := computeMetrics(
			row.ActiveTradies,
			row.RecentJobs,
			row.CompletedJobs,
			row.RecentQuotes,
			row.AcceptedQuotes,
		)
		items = append(items, dto.SuburbAvailabilityItem{
			Suburb:                 formatLabel(row.Suburb),
			Postcode:               strings.TrimSpace(row.Postcode),
			AvailabilityLevel:      metrics.Level,
			AvailabilityScore:      metrics.Score,
			ActiveTradies:          row.ActiveTradies,
			RecentJobs:             row.RecentJobs,
			RecentQuotes:           row.RecentQuotes,
			LeadAcceptanceRate:     round1(metrics.LeadAcceptanceRate),
			JobCompletionRate:      round1(metrics.JobCompletionRate),
			AverageResponseMinutes: roundPtr1(row.AverageResponseMinutes),
		})
	}

	return dto.SuburbAvailabilityResponse{
		Enabled:  true,
		Category: normalized.Category,
		Items:    items,
	}, nil
}

func (s *Service) GetSnapshot(
	ctx context.Context,
	category string,
	suburb string,
	postcode string,
) (dto.AvailabilitySnapshotResponse, error) {
	normalizedCategory := strings.TrimSpace(category)
	normalizedSuburb := strings.TrimSpace(suburb)
	normalizedPostcode := strings.TrimSpace(postcode)

	validationItems := make([]FieldError, 0, 2)
	if normalizedCategory == "" {
		validationItems = append(validationItems, FieldError{
			Field:   "category",
			Message: "category is required",
		})
	}
	if normalizedSuburb == "" && normalizedPostcode == "" {
		validationItems = append(validationItems, FieldError{
			Field:   "location",
			Message: "suburb or postcode is required",
		})
	}
	if len(validationItems) > 0 {
		return dto.AvailabilitySnapshotResponse{}, ValidationError{Items: validationItems}
	}

	enabled := s.isEnabled(ctx)
	if !enabled {
		return dto.AvailabilitySnapshotResponse{Enabled: false}, nil
	}

	resolvedCategory, err := s.repo.ResolveCategory(ctx, normalizedCategory)
	if err != nil {
		if errors.Is(err, repository.ErrCategoryNotFound) {
			return dto.AvailabilitySnapshotResponse{}, ErrCategoryNotFound
		}
		return dto.AvailabilitySnapshotResponse{}, fmt.Errorf("resolve category: %w", err)
	}

	signal, err := s.repo.GetCategoryLocationSignal(
		ctx,
		resolvedCategory.ID,
		normalizedSuburb,
		normalizedPostcode,
	)
	if err != nil {
		if errors.Is(err, repository.ErrCategoryNotFound) {
			return dto.AvailabilitySnapshotResponse{}, ErrCategoryNotFound
		}
		return dto.AvailabilitySnapshotResponse{}, fmt.Errorf("get category location signal: %w", err)
	}

	metrics := computeMetrics(
		signal.ActiveTradies,
		signal.RecentJobs,
		signal.CompletedJobs,
		signal.RecentQuotes,
		signal.AcceptedQuotes,
	)

	return dto.AvailabilitySnapshotResponse{
		Enabled:                true,
		Location:               buildLocationLabel(normalizedSuburb, normalizedPostcode),
		Category:               resolvedCategory.Name,
		CategorySlug:           resolvedCategory.Slug,
		AvailabilityLevel:      metrics.Level,
		AvailabilityScore:      metrics.Score,
		ActiveTradies:          signal.ActiveTradies,
		RecentJobs:             signal.RecentJobs,
		RecentQuotes:           signal.RecentQuotes,
		LeadAcceptanceRate:     round1(metrics.LeadAcceptanceRate),
		JobCompletionRate:      round1(metrics.JobCompletionRate),
		AverageResponseMinutes: roundPtr1(signal.AverageResponseMinutes),
	}, nil
}

func (s *Service) isEnabled(ctx context.Context) bool {
	if s.featureFlags == nil {
		return true
	}

	enabled, err := s.featureFlags.IsEnabled(ctx, "tradie_availability_heatmap")
	if err != nil {
		// Fail-safe: hide optional availability surfaces without breaking core flows.
		return false
	}

	return enabled
}

func normalizeFilter(filter model.Filter) model.Filter {
	limit := filter.Limit
	if limit <= 0 {
		limit = 12
	}

	return model.Filter{
		Category: strings.TrimSpace(filter.Category),
		Suburb:   strings.TrimSpace(filter.Suburb),
		Postcode: strings.TrimSpace(filter.Postcode),
		Limit:    limit,
	}
}

type scoreMetrics struct {
	Score              int
	Level              string
	LeadAcceptanceRate float64
	JobCompletionRate  float64
}

func computeMetrics(
	activeTradies int,
	recentJobs int,
	completedJobs int,
	recentQuotes int,
	acceptedQuotes int,
) scoreMetrics {
	leadAcceptanceRate := percent(acceptedQuotes, recentQuotes)
	jobCompletionRate := percent(completedJobs, recentJobs)

	score := scoreTradieSupply(activeTradies) +
		scoreQuoteActivity(recentQuotes) +
		scoreAcceptance(leadAcceptanceRate, activeTradies) +
		scoreCompletion(jobCompletionRate, recentJobs, activeTradies)

	score = clamp(score, 0, 100)
	return scoreMetrics{
		Score:              score,
		Level:              toLevel(score),
		LeadAcceptanceRate: leadAcceptanceRate,
		JobCompletionRate:  jobCompletionRate,
	}
}

func scoreTradieSupply(activeTradies int) int {
	switch {
	case activeTradies >= 15:
		return 40
	case activeTradies >= 10:
		return 34
	case activeTradies >= 6:
		return 28
	case activeTradies >= 3:
		return 20
	case activeTradies >= 1:
		return 12
	default:
		return 0
	}
}

func scoreQuoteActivity(recentQuotes int) int {
	switch {
	case recentQuotes >= 20:
		return 25
	case recentQuotes >= 10:
		return 18
	case recentQuotes >= 5:
		return 12
	case recentQuotes >= 1:
		return 6
	default:
		return 0
	}
}

func scoreAcceptance(rate float64, activeTradies int) int {
	if rate <= 0 {
		if activeTradies >= 5 {
			return 8
		}
		if activeTradies > 0 {
			return 5
		}
		return 0
	}

	return clamp(int(math.Round((rate/100.0)*20.0)), 0, 20)
}

func scoreCompletion(rate float64, recentJobs int, activeTradies int) int {
	if recentJobs == 0 {
		if activeTradies >= 5 {
			return 7
		}
		if activeTradies > 0 {
			return 4
		}
		return 0
	}

	return clamp(int(math.Round((rate/100.0)*15.0)), 0, 15)
}

func toLevel(score int) string {
	switch {
	case score > 70:
		return "high"
	case score >= 40:
		return "medium"
	default:
		return "low"
	}
}

func percent(numerator int, denominator int) float64 {
	if denominator <= 0 {
		return 0
	}
	return (float64(numerator) / float64(denominator)) * 100.0
}

func clamp(value, minValue, maxValue int) int {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

func round1(value float64) float64 {
	return math.Round(value*10) / 10
}

func roundPtr1(value *float64) *float64 {
	if value == nil {
		return nil
	}
	rounded := round1(*value)
	return &rounded
}

func buildLocationLabel(suburb string, postcode string) string {
	switch {
	case suburb != "" && postcode != "":
		return fmt.Sprintf("%s %s", formatLabel(suburb), strings.TrimSpace(postcode))
	case suburb != "":
		return formatLabel(suburb)
	default:
		return strings.TrimSpace(postcode)
	}
}

func formatLabel(input string) string {
	trimmed := strings.TrimSpace(strings.ToLower(input))
	if trimmed == "" {
		return ""
	}

	parts := strings.Fields(trimmed)
	for index := range parts {
		token := parts[index]
		if len(token) == 0 {
			continue
		}
		parts[index] = strings.ToUpper(token[:1]) + token[1:]
	}

	return strings.Join(parts, " ")
}
