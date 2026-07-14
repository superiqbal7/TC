package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"tradieconnect/backend/internal/modules/quoteanalysis/model"
	"tradieconnect/backend/internal/modules/quoteanalysis/repository"
)

type stubRepository struct {
	customerID  string
	customerErr error
	job         model.JobMeta
	jobErr      error
	candidates  []model.QuoteCandidate
	listErr     error
}

func (s *stubRepository) GetCustomerProfileIDByUserID(context.Context, int64) (string, error) {
	if s.customerErr != nil {
		return "", s.customerErr
	}
	return s.customerID, nil
}

func (s *stubRepository) GetJobForCustomer(context.Context, string, string) (model.JobMeta, error) {
	if s.jobErr != nil {
		return model.JobMeta{}, s.jobErr
	}
	return s.job, nil
}

func (s *stubRepository) ListQuoteCandidates(context.Context, string) ([]model.QuoteCandidate, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}
	return s.candidates, nil
}

type stubFeatureChecker struct {
	enabled bool
	err     error
}

func (s stubFeatureChecker) IsEnabled(context.Context, string) (bool, error) {
	if s.err != nil {
		return false, s.err
	}
	return s.enabled, nil
}

func TestGetComparisonForCustomerFeatureDisabledFallback(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 9, 10, 0, 0, 0, time.UTC)
	repo := &stubRepository{
		customerID: "customer-1",
		job: model.JobMeta{
			ID:        "5f9d25d5-21ce-45e6-b1b0-112ac5d25c13",
			Suburb:    "Sydney",
			Postcode:  "2000",
			CreatedAt: now,
		},
		candidates: []model.QuoteCandidate{{
			QuoteID:    "0f27567e-43af-4535-8f73-944e46982fbf",
			TradieID:   "c6bcf5c5-bf79-469f-88f8-77a242885971",
			TradieName: "BluePipe",
			Amount:     420,
			Rating:     4.9,
			Status:     "submitted",
			CreatedAt:  now.Add(10 * time.Minute),
			ServiceAreas: []model.ServiceArea{{
				TradieID: "c6bcf5c5-bf79-469f-88f8-77a242885971",
				City:     "Sydney",
				Postcode: "2000",
			}},
		}},
	}

	svc := New(repo, stubFeatureChecker{enabled: false})

	result, err := svc.GetComparisonForCustomer(context.Background(), 1, "5f9d25d5-21ce-45e6-b1b0-112ac5d25c13")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.ComparisonEnabled {
		t.Fatal("expected comparison to be disabled in fallback mode")
	}
	if len(result.Quotes) != 1 {
		t.Fatalf("expected 1 quote, got %d", len(result.Quotes))
	}
	if result.Quotes[0].Score != nil {
		t.Fatal("expected score to be nil in fallback mode")
	}
}

func TestGetComparisonForCustomerEnabledScoring(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 9, 10, 0, 0, 0, time.UTC)
	repo := &stubRepository{
		customerID: "customer-1",
		job: model.JobMeta{
			ID:        "8da4c793-c53d-4a0f-b370-c29a8b4f89bf",
			Suburb:    "Parramatta",
			Postcode:  "2150",
			CreatedAt: now,
		},
		candidates: []model.QuoteCandidate{
			{
				QuoteID:             "44d6d6f2-e9aa-4f22-b924-9f0d90c99910",
				TradieID:            "42b5fcba-4f66-4156-b4d3-df19a27c05ad",
				TradieName:          "Tradie A",
				Amount:              420,
				Rating:              4.9,
				Status:              "submitted",
				CreatedAt:           now.Add(10 * time.Minute),
				CompletionRateScore: 0.65,
				ServiceAreas: []model.ServiceArea{{
					TradieID: "42b5fcba-4f66-4156-b4d3-df19a27c05ad",
					City:     "Parramatta",
					Postcode: "2150",
				}},
			},
			{
				QuoteID:             "d6dfce93-c202-43f1-b2e6-7267b3986518",
				TradieID:            "67a68e85-a294-44e2-83d6-98c711be31bb",
				TradieName:          "Tradie B",
				Amount:              520,
				Rating:              5.0,
				Status:              "submitted",
				CreatedAt:           now.Add(20 * time.Minute),
				CompletionRateScore: 0.80,
				ServiceAreas: []model.ServiceArea{{
					TradieID: "67a68e85-a294-44e2-83d6-98c711be31bb",
					City:     "Parramatta",
					Postcode: "2150",
				}},
			},
		},
	}

	svc := New(repo, stubFeatureChecker{enabled: true})

	result, err := svc.GetComparisonForCustomer(context.Background(), 1, "8da4c793-c53d-4a0f-b370-c29a8b4f89bf")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !result.ComparisonEnabled {
		t.Fatal("expected comparison to be enabled")
	}
	if len(result.Quotes) != 2 {
		t.Fatalf("expected 2 quotes, got %d", len(result.Quotes))
	}
	if result.RecommendedQuoteID == "" {
		t.Fatal("expected recommended quote id to be set")
	}

	hasRecommended := false
	for _, quote := range result.Quotes {
		if quote.Score == nil {
			t.Fatal("expected score to be present in comparison mode")
		}
		for _, insight := range quote.Insights {
			if insight == "Recommended" {
				hasRecommended = true
			}
		}
	}
	if !hasRecommended {
		t.Fatal("expected one quote to include Recommended insight")
	}
}

func TestGetComparisonForCustomerInvalidJobID(t *testing.T) {
	t.Parallel()

	svc := New(&stubRepository{}, stubFeatureChecker{enabled: true})

	_, err := svc.GetComparisonForCustomer(context.Background(), 1, "invalid")
	if err == nil {
		t.Fatal("expected validation error")
	}

	var validationErr ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("expected ValidationError, got %T", err)
	}
}

func TestGetComparisonForCustomerProfileNotFound(t *testing.T) {
	t.Parallel()

	svc := New(&stubRepository{customerErr: repository.ErrCustomerProfileNotFound}, stubFeatureChecker{enabled: true})

	_, err := svc.GetComparisonForCustomer(context.Background(), 1, "8da4c793-c53d-4a0f-b370-c29a8b4f89bf")
	if !errors.Is(err, ErrCustomerProfileNotFound) {
		t.Fatalf("expected ErrCustomerProfileNotFound, got %v", err)
	}
}
