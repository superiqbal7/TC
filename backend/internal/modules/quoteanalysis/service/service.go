package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"tradieconnect/backend/internal/modules/quoteanalysis/dto"
	"tradieconnect/backend/internal/modules/quoteanalysis/model"
	"tradieconnect/backend/internal/modules/quoteanalysis/repository"
)

const (
	weightPrice          = 0.40
	weightRating         = 0.30
	weightResponseSpeed  = 0.15
	weightDistance       = 0.10
	weightCompletionRate = 0.05
)

// Repository defines persistence requirements for quote analysis.
type Repository interface {
	GetCustomerProfileIDByUserID(ctx context.Context, userID int64) (string, error)
	GetJobForCustomer(ctx context.Context, jobID, customerID string) (model.JobMeta, error)
	ListQuoteCandidates(ctx context.Context, jobID string) ([]model.QuoteCandidate, error)
}

// FeatureChecker resolves runtime availability of optional capabilities.
type FeatureChecker interface {
	IsEnabled(ctx context.Context, key string) (bool, error)
}

// Service computes deterministic quote comparison insights.
type Service struct {
	repo     Repository
	features FeatureChecker
}

type scoredQuote struct {
	candidate       model.QuoteCandidate
	distance        float64
	responseMinutes int
	priceScore      float64
	ratingScore     float64
	responseScore   float64
	distanceScore   float64
	completionScore float64
	overallScore    float64
	valueBlendScore float64
	insights        []string
}

func New(repo Repository, features FeatureChecker) *Service {
	return &Service{repo: repo, features: features}
}

func (s *Service) GetComparisonForCustomer(ctx context.Context, userID int64, jobID string) (dto.QuoteComparisonResponse, error) {
	if _, err := uuid.Parse(strings.TrimSpace(jobID)); err != nil {
		return dto.QuoteComparisonResponse{}, ValidationError{Items: []FieldError{{
			Field:   "job_id",
			Message: "job id must be a valid UUID",
		}}}
	}

	customerID, err := s.repo.GetCustomerProfileIDByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrCustomerProfileNotFound) {
			return dto.QuoteComparisonResponse{}, ErrCustomerProfileNotFound
		}
		return dto.QuoteComparisonResponse{}, fmt.Errorf("resolve customer profile: %w", err)
	}

	job, err := s.repo.GetJobForCustomer(ctx, jobID, customerID)
	if err != nil {
		if errors.Is(err, repository.ErrJobNotFound) {
			return dto.QuoteComparisonResponse{}, ErrJobNotFound
		}
		return dto.QuoteComparisonResponse{}, fmt.Errorf("load customer job: %w", err)
	}

	candidates, err := s.repo.ListQuoteCandidates(ctx, job.ID)
	if err != nil {
		return dto.QuoteComparisonResponse{}, fmt.Errorf("load quote candidates: %w", err)
	}

	comparisonEnabled := true
	if s.features != nil {
		enabled, featureErr := s.features.IsEnabled(ctx, "smart_quote_comparison")
		if featureErr != nil {
			return dto.QuoteComparisonResponse{}, fmt.Errorf("check feature flag: %w", featureErr)
		}
		comparisonEnabled = enabled
	}

	if !comparisonEnabled {
		return s.buildFallbackResponse(job, candidates), nil
	}

	return s.buildComparisonResponse(job, candidates), nil
}

func (s *Service) buildFallbackResponse(job model.JobMeta, candidates []model.QuoteCandidate) dto.QuoteComparisonResponse {
	items := make([]dto.QuoteComparisonItem, 0, len(candidates))
	for _, candidate := range candidates {
		items = append(items, dto.QuoteComparisonItem{
			QuoteID:             candidate.QuoteID,
			TradieID:            candidate.TradieID,
			TradieName:          candidate.TradieName,
			Price:               candidate.Amount,
			Rating:              round1(candidate.Rating),
			DistanceKM:          round1(distanceKM(job.Suburb, job.Postcode, candidate.ServiceAreas)),
			ResponseTimeMinutes: responseMinutes(job.CreatedAt, candidate.CreatedAt),
			CompletionRate:      round1(candidate.CompletionRateScore * 100),
			Status:              candidate.Status,
		})
	}

	return dto.QuoteComparisonResponse{
		Quotes:            items,
		ComparisonEnabled: false,
	}
}

func (s *Service) buildComparisonResponse(job model.JobMeta, candidates []model.QuoteCandidate) dto.QuoteComparisonResponse {
	if len(candidates) == 0 {
		return dto.QuoteComparisonResponse{
			Quotes:            []dto.QuoteComparisonItem{},
			ComparisonEnabled: true,
		}
	}

	scoredItems := make([]scoredQuote, 0, len(candidates))
	prices := make([]float64, 0, len(candidates))
	responses := make([]float64, 0, len(candidates))
	distances := make([]float64, 0, len(candidates))

	for _, candidate := range candidates {
		distance := distanceKM(job.Suburb, job.Postcode, candidate.ServiceAreas)
		responseMins := responseMinutes(job.CreatedAt, candidate.CreatedAt)

		scoredItems = append(scoredItems, scoredQuote{
			candidate:       candidate,
			distance:        distance,
			responseMinutes: responseMins,
		})

		prices = append(prices, candidate.Amount)
		responses = append(responses, float64(responseMins))
		distances = append(distances, distance)
	}

	minPrice, maxPrice := minMax(prices)
	minResponse, maxResponse := minMax(responses)
	minDistance, maxDistance := minMax(distances)

	for index := range scoredItems {
		item := &scoredItems[index]
		item.priceScore = scoreLowerIsBetter(item.candidate.Amount, minPrice, maxPrice)
		item.ratingScore = clamp(item.candidate.Rating/5*100, 0, 100)
		item.responseScore = scoreLowerIsBetter(float64(item.responseMinutes), minResponse, maxResponse)
		item.distanceScore = scoreLowerIsBetter(item.distance, minDistance, maxDistance)
		item.completionScore = clamp(item.candidate.CompletionRateScore*100, 0, 100)

		item.overallScore =
			(item.priceScore * weightPrice) +
			(item.ratingScore * weightRating) +
			(item.responseScore * weightResponseSpeed) +
			(item.distanceScore * weightDistance) +
			(item.completionScore * weightCompletionRate)

		item.valueBlendScore =
			(item.priceScore * 0.45) +
			(item.ratingScore * 0.45) +
			(item.completionScore * 0.10)
	}

	recommendedIndex := bestIndex(scoredItems, func(item scoredQuote) float64 { return item.overallScore })
	if recommendedIndex >= 0 {
		scoredItems[recommendedIndex].insights = append(scoredItems[recommendedIndex].insights, "Recommended")
	}

	fastestIndex := bestIndexLower(scoredItems, func(item scoredQuote) float64 { return float64(item.responseMinutes) })
	if fastestIndex >= 0 {
		scoredItems[fastestIndex].insights = append(scoredItems[fastestIndex].insights, "Fastest Response")
	}

	topRatedIndex := bestIndex(scoredItems, func(item scoredQuote) float64 { return item.candidate.Rating })
	if topRatedIndex >= 0 {
		scoredItems[topRatedIndex].insights = append(scoredItems[topRatedIndex].insights, "Top Rated")
	}

	closestIndex := bestIndexLower(scoredItems, func(item scoredQuote) float64 { return item.distance })
	if closestIndex >= 0 {
		scoredItems[closestIndex].insights = append(scoredItems[closestIndex].insights, "Closest Tradie")
	}

	bestValueIndex := -1
	bestValueScore := -1.0
	for index, item := range scoredItems {
		if item.candidate.Rating >= 4.0 && item.priceScore >= 50 {
			if item.valueBlendScore > bestValueScore {
				bestValueIndex = index
				bestValueScore = item.valueBlendScore
			}
		}
	}
	if bestValueIndex == -1 {
		bestValueIndex = bestIndex(scoredItems, func(item scoredQuote) float64 { return item.valueBlendScore })
	}
	if bestValueIndex >= 0 {
		scoredItems[bestValueIndex].insights = append(scoredItems[bestValueIndex].insights, "Best Value")
	}

	response := dto.QuoteComparisonResponse{
		Quotes:            make([]dto.QuoteComparisonItem, 0, len(scoredItems)),
		ComparisonEnabled: true,
	}

	if recommendedIndex >= 0 {
		response.RecommendedQuoteID = scoredItems[recommendedIndex].candidate.QuoteID
	}

	for _, item := range scoredItems {
		score := round1(item.overallScore)
		response.Quotes = append(response.Quotes, dto.QuoteComparisonItem{
			QuoteID:             item.candidate.QuoteID,
			TradieID:            item.candidate.TradieID,
			TradieName:          item.candidate.TradieName,
			Price:               item.candidate.Amount,
			Rating:              round1(item.candidate.Rating),
			DistanceKM:          round1(item.distance),
			ResponseTimeMinutes: item.responseMinutes,
			CompletionRate:      round1(item.candidate.CompletionRateScore * 100),
			Status:              item.candidate.Status,
			Score:               &score,
			Insights:            item.insights,
		})
	}

	return response
}

func scoreLowerIsBetter(value, minValue, maxValue float64) float64 {
	if maxValue <= minValue {
		return 100
	}
	return clamp(((maxValue-value)/(maxValue-minValue))*100, 0, 100)
}

func minMax(values []float64) (float64, float64) {
	if len(values) == 0 {
		return 0, 0
	}

	minValue := values[0]
	maxValue := values[0]
	for _, value := range values[1:] {
		if value < minValue {
			minValue = value
		}
		if value > maxValue {
			maxValue = value
		}
	}

	return minValue, maxValue
}

func bestIndex(items []scoredQuote, valueFn func(item scoredQuote) float64) int {
	if len(items) == 0 {
		return -1
	}
	best := 0
	bestValue := valueFn(items[0])
	for index := 1; index < len(items); index++ {
		current := valueFn(items[index])
		if current > bestValue {
			best = index
			bestValue = current
		}
	}
	return best
}

func bestIndexLower(items []scoredQuote, valueFn func(item scoredQuote) float64) int {
	if len(items) == 0 {
		return -1
	}
	best := 0
	bestValue := valueFn(items[0])
	for index := 1; index < len(items); index++ {
		current := valueFn(items[index])
		if current < bestValue {
			best = index
			bestValue = current
		}
	}
	return best
}

func distanceKM(jobSuburb, jobPostcode string, areas []model.ServiceArea) float64 {
	if len(areas) == 0 {
		return 50
	}

	jobSuburbNormalized := strings.TrimSpace(strings.ToLower(jobSuburb))
	jobPostcodeNormalized := strings.TrimSpace(jobPostcode)
	jobPostcodeInt := parsePostcode(jobPostcodeNormalized)

	best := 50.0
	for _, area := range areas {
		city := strings.TrimSpace(strings.ToLower(area.City))
		postcode := strings.TrimSpace(area.Postcode)

		current := 50.0
		switch {
		case postcode != "" && postcode == jobPostcodeNormalized:
			current = 1.2
		case city != "" && city == jobSuburbNormalized:
			current = 3.0
		default:
			areaPostcodeInt := parsePostcode(postcode)
			if areaPostcodeInt > 0 && jobPostcodeInt > 0 {
				delta := math.Abs(float64(areaPostcodeInt-jobPostcodeInt))
				current = 5 + (delta / 100)
			}
		}

		if current < best {
			best = current
		}
	}

	return clamp(best, 1, 50)
}

func parsePostcode(raw string) int {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0
	}
	value, err := strconv.Atoi(trimmed)
	if err != nil {
		return 0
	}
	if value < 0 {
		return 0
	}
	return value
}

func responseMinutes(jobCreatedAt, quoteCreatedAt time.Time) int {
	if quoteCreatedAt.Before(jobCreatedAt) {
		return 1
	}
	minutes := int(math.Round(quoteCreatedAt.Sub(jobCreatedAt).Minutes()))
	if minutes < 1 {
		return 1
	}
	return minutes
}

func round1(value float64) float64 {
	return math.Round(value*10) / 10
}

func clamp(value, minValue, maxValue float64) float64 {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}
