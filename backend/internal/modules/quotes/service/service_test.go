package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"tradieconnect/backend/internal/modules/quotes/dto"
	"tradieconnect/backend/internal/modules/quotes/model"
	"tradieconnect/backend/internal/modules/quotes/repository"
	"tradieconnect/backend/internal/modules/quotes/service"
)

type mockRepo struct {
	getTradieProfileIDByUserIDFn    func(ctx context.Context, userID int64) (string, error)
	getCustomerProfileIDByUserIDFn  func(ctx context.Context, userID int64) (string, error)
	getMatchByIDAndTradieIDFn       func(ctx context.Context, matchID, tradieID string) (model.MatchForQuote, error)
	createFn                        func(ctx context.Context, jobID, tradieID string, input dto.SubmitQuoteRequest) (model.Quote, error)
	getByJobAndTradieIDFn           func(ctx context.Context, jobID, tradieID string) (model.Quote, error)
	jobBelongsToCustomerFn          func(ctx context.Context, jobID, customerID string) (bool, error)
	listByJobIDFn                   func(ctx context.Context, jobID string) ([]model.Quote, error)
	getByIDAndCustomerIDFn          func(ctx context.Context, quoteID, customerID string) (model.Quote, error)
	getByIDAndTradieIDFn            func(ctx context.Context, quoteID, tradieID string) (model.Quote, error)
	markMatchQuotedFn               func(ctx context.Context, matchID, tradieID string) error
	acceptQuoteAndRejectCompetingFn func(ctx context.Context, quoteID, jobID, tradieID string) error
	rejectQuoteForCustomerFn        func(ctx context.Context, quoteID, jobID, tradieID string) error
}

func (m mockRepo) GetTradieProfileIDByUserID(ctx context.Context, userID int64) (string, error) {
	return m.getTradieProfileIDByUserIDFn(ctx, userID)
}

func (m mockRepo) GetCustomerProfileIDByUserID(ctx context.Context, userID int64) (string, error) {
	return m.getCustomerProfileIDByUserIDFn(ctx, userID)
}

func (m mockRepo) GetMatchByIDAndTradieID(ctx context.Context, matchID, tradieID string) (model.MatchForQuote, error) {
	return m.getMatchByIDAndTradieIDFn(ctx, matchID, tradieID)
}

func (m mockRepo) Create(ctx context.Context, jobID, tradieID string, input dto.SubmitQuoteRequest) (model.Quote, error) {
	return m.createFn(ctx, jobID, tradieID, input)
}

func (m mockRepo) GetByJobAndTradieID(ctx context.Context, jobID, tradieID string) (model.Quote, error) {
	return m.getByJobAndTradieIDFn(ctx, jobID, tradieID)
}

func (m mockRepo) JobBelongsToCustomer(ctx context.Context, jobID, customerID string) (bool, error) {
	return m.jobBelongsToCustomerFn(ctx, jobID, customerID)
}

func (m mockRepo) ListByJobID(ctx context.Context, jobID string) ([]model.Quote, error) {
	return m.listByJobIDFn(ctx, jobID)
}

func (m mockRepo) GetByIDAndCustomerID(ctx context.Context, quoteID, customerID string) (model.Quote, error) {
	return m.getByIDAndCustomerIDFn(ctx, quoteID, customerID)
}

func (m mockRepo) GetByIDAndTradieID(ctx context.Context, quoteID, tradieID string) (model.Quote, error) {
	return m.getByIDAndTradieIDFn(ctx, quoteID, tradieID)
}

func (m mockRepo) MarkMatchQuoted(ctx context.Context, matchID, tradieID string) error {
	return m.markMatchQuotedFn(ctx, matchID, tradieID)
}

func (m mockRepo) AcceptQuoteAndRejectCompeting(ctx context.Context, quoteID, jobID, tradieID string) error {
	return m.acceptQuoteAndRejectCompetingFn(ctx, quoteID, jobID, tradieID)
}

func (m mockRepo) RejectQuoteForCustomer(ctx context.Context, quoteID, jobID, tradieID string) error {
	return m.rejectQuoteForCustomerFn(ctx, quoteID, jobID, tradieID)
}

func TestSubmitQuoteMarksMatchQuoted(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	marked := false
	svc := service.New(mockRepo{
		getTradieProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "c2e2f1a6-9ad6-4fab-b803-f98f36bf2f7c", nil
		},
		getCustomerProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "", errors.New("unused")
		},
		getMatchByIDAndTradieIDFn: func(_ context.Context, _, _ string) (model.MatchForQuote, error) {
			return model.MatchForQuote{
				ID:          "f64fd75b-f0af-4f17-b3e5-a5cb5b9124dc",
				JobID:       "eec7513f-8f37-4746-9969-a7490f16d7b6",
				TradieID:    "c2e2f1a6-9ad6-4fab-b803-f98f36bf2f7c",
				MatchStatus: "viewed",
				JobStatus:   "open",
			}, nil
		},
		createFn: func(_ context.Context, _, _ string, _ dto.SubmitQuoteRequest) (model.Quote, error) {
			return model.Quote{
				ID:                 "adc8b370-ddf5-49d5-8261-7f34a58c294d",
				JobID:              "eec7513f-8f37-4746-9969-a7490f16d7b6",
				TradieID:           "c2e2f1a6-9ad6-4fab-b803-f98f36bf2f7c",
				Amount:             320,
				Message:            "Can start tomorrow",
				EstimatedTimeline:  "2 days",
				Status:             "submitted",
				CreatedAt:          now,
				UpdatedAt:          now,
				TradieBusinessName: "Fast Fix Plumbing",
				TradieRating:       4.7,
			}, nil
		},
		getByJobAndTradieIDFn: func(_ context.Context, _, _ string) (model.Quote, error) {
			return model.Quote{}, repository.ErrQuoteNotFound
		},
		jobBelongsToCustomerFn: func(_ context.Context, _, _ string) (bool, error) {
			return false, errors.New("unused")
		},
		listByJobIDFn: func(_ context.Context, _ string) ([]model.Quote, error) {
			return nil, errors.New("unused")
		},
		getByIDAndCustomerIDFn: func(_ context.Context, _, _ string) (model.Quote, error) {
			return model.Quote{}, errors.New("unused")
		},
		getByIDAndTradieIDFn: func(_ context.Context, _, _ string) (model.Quote, error) {
			return model.Quote{}, errors.New("unused")
		},
		markMatchQuotedFn: func(_ context.Context, matchID, tradieID string) error {
			if matchID == "" || tradieID == "" {
				t.Fatal("expected matchID and tradieID")
			}
			marked = true
			return nil
		},
		acceptQuoteAndRejectCompetingFn: func(_ context.Context, _, _, _ string) error {
			return errors.New("unused")
		},
		rejectQuoteForCustomerFn: func(_ context.Context, _, _, _ string) error {
			return errors.New("unused")
		},
	})

	quote, err := svc.SubmitQuote(context.Background(), 7, "f64fd75b-f0af-4f17-b3e5-a5cb5b9124dc", dto.SubmitQuoteRequest{
		Amount:            320,
		Message:           "Can start tomorrow",
		EstimatedTimeline: "2 days",
	})
	if err != nil {
		t.Fatalf("submit quote returned error: %v", err)
	}
	if !marked {
		t.Fatal("expected match status to be marked quoted")
	}
	if quote.Status != dto.QuoteStatusSubmitted {
		t.Fatalf("expected submitted status, got %s", quote.Status)
	}
}

func TestSubmitQuoteRejectsDuplicateQuote(t *testing.T) {
	t.Parallel()

	svc := service.New(mockRepo{
		getTradieProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "c2e2f1a6-9ad6-4fab-b803-f98f36bf2f7c", nil
		},
		getCustomerProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "", errors.New("unused")
		},
		getMatchByIDAndTradieIDFn: func(_ context.Context, _, _ string) (model.MatchForQuote, error) {
			return model.MatchForQuote{JobID: "eec7513f-8f37-4746-9969-a7490f16d7b6", JobStatus: "open"}, nil
		},
		createFn: func(_ context.Context, _, _ string, _ dto.SubmitQuoteRequest) (model.Quote, error) {
			return model.Quote{}, errors.New("unused")
		},
		getByJobAndTradieIDFn: func(_ context.Context, _, _ string) (model.Quote, error) {
			return model.Quote{ID: "adc8b370-ddf5-49d5-8261-7f34a58c294d"}, nil
		},
		jobBelongsToCustomerFn: func(_ context.Context, _, _ string) (bool, error) {
			return false, errors.New("unused")
		},
		listByJobIDFn: func(_ context.Context, _ string) ([]model.Quote, error) {
			return nil, errors.New("unused")
		},
		getByIDAndCustomerIDFn: func(_ context.Context, _, _ string) (model.Quote, error) {
			return model.Quote{}, errors.New("unused")
		},
		getByIDAndTradieIDFn: func(_ context.Context, _, _ string) (model.Quote, error) {
			return model.Quote{}, errors.New("unused")
		},
		markMatchQuotedFn: func(_ context.Context, _, _ string) error {
			return errors.New("unused")
		},
		acceptQuoteAndRejectCompetingFn: func(_ context.Context, _, _, _ string) error {
			return errors.New("unused")
		},
		rejectQuoteForCustomerFn: func(_ context.Context, _, _, _ string) error {
			return errors.New("unused")
		},
	})

	_, err := svc.SubmitQuote(context.Background(), 7, "f64fd75b-f0af-4f17-b3e5-a5cb5b9124dc", dto.SubmitQuoteRequest{
		Amount:            500,
		EstimatedTimeline: "3 days",
	})
	if !errors.Is(err, service.ErrQuoteAlreadyExists) {
		t.Fatalf("expected ErrQuoteAlreadyExists, got %v", err)
	}
}

func TestAcceptQuoteRejectsCompetingQuotes(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	accepted := false
	svc := service.New(mockRepo{
		getTradieProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "", errors.New("unused")
		},
		getCustomerProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "4db863ff-1eba-4fdb-b8fa-9fa4e706f6c9", nil
		},
		getMatchByIDAndTradieIDFn: func(_ context.Context, _, _ string) (model.MatchForQuote, error) {
			return model.MatchForQuote{}, errors.New("unused")
		},
		createFn: func(_ context.Context, _, _ string, _ dto.SubmitQuoteRequest) (model.Quote, error) {
			return model.Quote{}, errors.New("unused")
		},
		getByJobAndTradieIDFn: func(_ context.Context, _, _ string) (model.Quote, error) {
			return model.Quote{}, errors.New("unused")
		},
		jobBelongsToCustomerFn: func(_ context.Context, _, _ string) (bool, error) {
			return false, errors.New("unused")
		},
		listByJobIDFn: func(_ context.Context, _ string) ([]model.Quote, error) {
			return nil, errors.New("unused")
		},
		getByIDAndCustomerIDFn: func(_ context.Context, quoteID, _ string) (model.Quote, error) {
			if quoteID != "adc8b370-ddf5-49d5-8261-7f34a58c294d" {
				return model.Quote{}, repository.ErrQuoteNotFound
			}
			status := "submitted"
			if accepted {
				status = "accepted"
			}
			return model.Quote{
				ID:                 quoteID,
				JobID:              "eec7513f-8f37-4746-9969-a7490f16d7b6",
				TradieID:           "c2e2f1a6-9ad6-4fab-b803-f98f36bf2f7c",
				Amount:             420,
				Message:            "Ready this week",
				EstimatedTimeline:  "3 days",
				Status:             status,
				CreatedAt:          now,
				UpdatedAt:          now,
				TradieBusinessName: "Fast Fix Plumbing",
				TradieRating:       4.7,
			}, nil
		},
		getByIDAndTradieIDFn: func(_ context.Context, _, _ string) (model.Quote, error) {
			return model.Quote{}, errors.New("unused")
		},
		markMatchQuotedFn: func(_ context.Context, _, _ string) error {
			return errors.New("unused")
		},
		acceptQuoteAndRejectCompetingFn: func(_ context.Context, quoteID, jobID, tradieID string) error {
			if quoteID == "" || jobID == "" || tradieID == "" {
				t.Fatal("expected quote, job, and tradie ids")
			}
			accepted = true
			return nil
		},
		rejectQuoteForCustomerFn: func(_ context.Context, _, _, _ string) error {
			return errors.New("unused")
		},
	})

	quote, err := svc.AcceptQuote(context.Background(), 99, "adc8b370-ddf5-49d5-8261-7f34a58c294d")
	if err != nil {
		t.Fatalf("accept quote returned error: %v", err)
	}
	if quote.Status != dto.QuoteStatusAccepted {
		t.Fatalf("expected accepted quote status, got %s", quote.Status)
	}
}

func TestListJobQuotesForCustomerEnforcesOwnership(t *testing.T) {
	t.Parallel()

	svc := service.New(mockRepo{
		getTradieProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "", errors.New("unused")
		},
		getCustomerProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "4db863ff-1eba-4fdb-b8fa-9fa4e706f6c9", nil
		},
		getMatchByIDAndTradieIDFn: func(_ context.Context, _, _ string) (model.MatchForQuote, error) {
			return model.MatchForQuote{}, errors.New("unused")
		},
		createFn: func(_ context.Context, _, _ string, _ dto.SubmitQuoteRequest) (model.Quote, error) {
			return model.Quote{}, errors.New("unused")
		},
		getByJobAndTradieIDFn: func(_ context.Context, _, _ string) (model.Quote, error) {
			return model.Quote{}, errors.New("unused")
		},
		jobBelongsToCustomerFn: func(_ context.Context, _, _ string) (bool, error) {
			return false, nil
		},
		listByJobIDFn: func(_ context.Context, _ string) ([]model.Quote, error) {
			return nil, errors.New("unused")
		},
		getByIDAndCustomerIDFn: func(_ context.Context, _, _ string) (model.Quote, error) {
			return model.Quote{}, errors.New("unused")
		},
		getByIDAndTradieIDFn: func(_ context.Context, _, _ string) (model.Quote, error) {
			return model.Quote{}, errors.New("unused")
		},
		markMatchQuotedFn: func(_ context.Context, _, _ string) error {
			return errors.New("unused")
		},
		acceptQuoteAndRejectCompetingFn: func(_ context.Context, _, _, _ string) error {
			return errors.New("unused")
		},
		rejectQuoteForCustomerFn: func(_ context.Context, _, _, _ string) error {
			return errors.New("unused")
		},
	})

	_, err := svc.ListJobQuotesForCustomer(context.Background(), 5, "eec7513f-8f37-4746-9969-a7490f16d7b6")
	if !errors.Is(err, service.ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound, got %v", err)
	}
}
