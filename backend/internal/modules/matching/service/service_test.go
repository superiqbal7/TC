package service_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"tradieconnect/backend/internal/modules/matching/model"
	"tradieconnect/backend/internal/modules/matching/repository"
	"tradieconnect/backend/internal/modules/matching/service"
)

type mockRepo struct {
	getJobForMatchingFn            func(ctx context.Context, jobID string) (model.JobForMatching, error)
	findCandidateTradiesFn         func(ctx context.Context, categoryID int64, suburb, postcode string) ([]model.CandidateTradie, error)
	insertMatchesFn                func(ctx context.Context, matches []model.NewJobMatch) error
	getCustomerProfileIDByUserIDFn func(ctx context.Context, userID int64) (string, error)
	jobBelongsToCustomerFn         func(ctx context.Context, jobID, customerID string) (bool, error)
	listByJobIDFn                  func(ctx context.Context, jobID string) ([]model.CustomerJobMatch, error)
	listByJobIDForAdminFn          func(ctx context.Context, jobID string) ([]model.CustomerJobMatch, error)
	getTradieProfileIDByUserIDFn   func(ctx context.Context, userID int64) (string, error)
	listByTradieIDFn               func(ctx context.Context, tradieID string, page, pageSize int) ([]model.TradieJobMatch, int, error)
	markViewedFn                   func(ctx context.Context, matchID, tradieID string) error
	getByIDAndTradieIDFn           func(ctx context.Context, matchID, tradieID string) (model.TradieJobMatch, error)
}

type mockFeatureFlags struct {
	isEnabledFn func(ctx context.Context, key string) (bool, error)
}

func (m mockFeatureFlags) IsEnabled(ctx context.Context, key string) (bool, error) {
	if m.isEnabledFn == nil {
		return false, nil
	}
	return m.isEnabledFn(ctx, key)
}

func (m mockRepo) GetJobForMatching(ctx context.Context, jobID string) (model.JobForMatching, error) {
	return m.getJobForMatchingFn(ctx, jobID)
}

func (m mockRepo) FindCandidateTradies(ctx context.Context, categoryID int64, suburb, postcode string) ([]model.CandidateTradie, error) {
	return m.findCandidateTradiesFn(ctx, categoryID, suburb, postcode)
}

func (m mockRepo) InsertMatches(ctx context.Context, matches []model.NewJobMatch) error {
	return m.insertMatchesFn(ctx, matches)
}

func (m mockRepo) GetCustomerProfileIDByUserID(ctx context.Context, userID int64) (string, error) {
	return m.getCustomerProfileIDByUserIDFn(ctx, userID)
}

func (m mockRepo) JobBelongsToCustomer(ctx context.Context, jobID, customerID string) (bool, error) {
	return m.jobBelongsToCustomerFn(ctx, jobID, customerID)
}

func (m mockRepo) ListByJobID(ctx context.Context, jobID string) ([]model.CustomerJobMatch, error) {
	return m.listByJobIDFn(ctx, jobID)
}

func (m mockRepo) ListByJobIDForAdmin(ctx context.Context, jobID string) ([]model.CustomerJobMatch, error) {
	if m.listByJobIDForAdminFn != nil {
		return m.listByJobIDForAdminFn(ctx, jobID)
	}
	return m.listByJobIDFn(ctx, jobID)
}

func (m mockRepo) GetTradieProfileIDByUserID(ctx context.Context, userID int64) (string, error) {
	return m.getTradieProfileIDByUserIDFn(ctx, userID)
}

func (m mockRepo) ListByTradieID(ctx context.Context, tradieID string, page, pageSize int) ([]model.TradieJobMatch, int, error) {
	return m.listByTradieIDFn(ctx, tradieID, page, pageSize)
}

func (m mockRepo) MarkViewed(ctx context.Context, matchID, tradieID string) error {
	return m.markViewedFn(ctx, matchID, tradieID)
}

func (m mockRepo) GetByIDAndTradieID(ctx context.Context, matchID, tradieID string) (model.TradieJobMatch, error) {
	return m.getByIDAndTradieIDFn(ctx, matchID, tradieID)
}

func TestGenerateForJobCreatesSortedMatches(t *testing.T) {
	t.Parallel()

	var captured []model.NewJobMatch
	svc := service.New(mockRepo{
		getJobForMatchingFn: func(_ context.Context, _ string) (model.JobForMatching, error) {
			return model.JobForMatching{
				ID:         "9c72603f-22d6-4a84-9f73-5fef16875bcf",
				CategoryID: 1,
				Suburb:     "Parramatta",
				Postcode:   "2150",
				Status:     "open",
			}, nil
		},
		findCandidateTradiesFn: func(_ context.Context, _ int64, _, _ string) ([]model.CandidateTradie, error) {
			return []model.CandidateTradie{
				{ID: "tradie-1", Rating: 4.8, PostcodeMatch: true, SuburbMatch: true},
				{ID: "tradie-2", Rating: 4.0, PostcodeMatch: false, SuburbMatch: true},
			}, nil
		},
		insertMatchesFn: func(_ context.Context, matches []model.NewJobMatch) error {
			captured = matches
			return nil
		},
		getCustomerProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "", errors.New("unused")
		},
		jobBelongsToCustomerFn: func(_ context.Context, _, _ string) (bool, error) {
			return false, errors.New("unused")
		},
		listByJobIDFn: func(_ context.Context, _ string) ([]model.CustomerJobMatch, error) {
			return nil, errors.New("unused")
		},
		getTradieProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "", errors.New("unused")
		},
		listByTradieIDFn: func(_ context.Context, _ string, _, _ int) ([]model.TradieJobMatch, int, error) {
			return nil, 0, errors.New("unused")
		},
		markViewedFn: func(_ context.Context, _, _ string) error { return errors.New("unused") },
		getByIDAndTradieIDFn: func(_ context.Context, _, _ string) (model.TradieJobMatch, error) {
			return model.TradieJobMatch{}, errors.New("unused")
		},
	})

	if err := svc.GenerateForJob(context.Background(), "9c72603f-22d6-4a84-9f73-5fef16875bcf"); err != nil {
		t.Fatalf("generate for job returned error: %v", err)
	}

	if len(captured) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(captured))
	}
	if captured[0].TradieID != "tradie-1" {
		t.Fatalf("expected highest score tradie first, got %s", captured[0].TradieID)
	}
}

func TestGenerateForJobIgnoresNonOpenJob(t *testing.T) {
	t.Parallel()

	insertCalled := false
	svc := service.New(mockRepo{
		getJobForMatchingFn: func(_ context.Context, _ string) (model.JobForMatching, error) {
			return model.JobForMatching{ID: "9c72603f-22d6-4a84-9f73-5fef16875bcf", Status: "completed"}, nil
		},
		findCandidateTradiesFn: func(_ context.Context, _ int64, _, _ string) ([]model.CandidateTradie, error) {
			return nil, nil
		},
		insertMatchesFn: func(_ context.Context, _ []model.NewJobMatch) error {
			insertCalled = true
			return nil
		},
		getCustomerProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "", errors.New("unused")
		},
		jobBelongsToCustomerFn: func(_ context.Context, _, _ string) (bool, error) {
			return false, errors.New("unused")
		},
		listByJobIDFn: func(_ context.Context, _ string) ([]model.CustomerJobMatch, error) {
			return nil, errors.New("unused")
		},
		getTradieProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "", errors.New("unused")
		},
		listByTradieIDFn: func(_ context.Context, _ string, _, _ int) ([]model.TradieJobMatch, int, error) {
			return nil, 0, errors.New("unused")
		},
		markViewedFn: func(_ context.Context, _, _ string) error { return errors.New("unused") },
		getByIDAndTradieIDFn: func(_ context.Context, _, _ string) (model.TradieJobMatch, error) {
			return model.TradieJobMatch{}, errors.New("unused")
		},
	})

	if err := svc.GenerateForJob(context.Background(), "9c72603f-22d6-4a84-9f73-5fef16875bcf"); err != nil {
		t.Fatalf("generate for job returned error: %v", err)
	}
	if insertCalled {
		t.Fatal("expected no match inserts for non-open job")
	}
}

func TestGetTradieMatchByIDMarksViewed(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	marked := false
	svc := service.New(mockRepo{
		getJobForMatchingFn: func(_ context.Context, _ string) (model.JobForMatching, error) {
			return model.JobForMatching{}, errors.New("unused")
		},
		findCandidateTradiesFn: func(_ context.Context, _ int64, _, _ string) ([]model.CandidateTradie, error) {
			return nil, errors.New("unused")
		},
		insertMatchesFn: func(_ context.Context, _ []model.NewJobMatch) error { return errors.New("unused") },
		getCustomerProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "", errors.New("unused")
		},
		jobBelongsToCustomerFn: func(_ context.Context, _, _ string) (bool, error) {
			return false, errors.New("unused")
		},
		listByJobIDFn: func(_ context.Context, _ string) ([]model.CustomerJobMatch, error) {
			return nil, errors.New("unused")
		},
		getTradieProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "5c63ca2f-35de-4383-9fcb-70403bc8f0d3", nil
		},
		listByTradieIDFn: func(_ context.Context, _ string, _, _ int) ([]model.TradieJobMatch, int, error) {
			return nil, 0, errors.New("unused")
		},
		markViewedFn: func(_ context.Context, matchID, tradieID string) error {
			if matchID == "" || tradieID == "" {
				t.Fatal("expected match id and tradie id")
			}
			marked = true
			return nil
		},
		getByIDAndTradieIDFn: func(_ context.Context, _, _ string) (model.TradieJobMatch, error) {
			return model.TradieJobMatch{
				ID:           "0c2e011c-224d-4f45-bde8-b2e56f02a9c8",
				JobID:        "ab56656f-d8ed-4a6e-9e57-f2f1d84908b6",
				TradieID:     "5c63ca2f-35de-4383-9fcb-70403bc8f0d3",
				MatchScore:   85,
				MatchReason:  "exact postcode match",
				Status:       "viewed",
				CreatedAt:    now,
				UpdatedAt:    now,
				Title:        "Tap repair",
				CategoryID:   1,
				Urgency:      "urgent",
				Suburb:       "Parramatta",
				Postcode:     "2150",
				PropertyType: "house",
				JobStatus:    "open",
				BudgetMin:    sql.NullFloat64{Valid: false},
				BudgetMax:    sql.NullFloat64{Valid: false},
			}, nil
		},
	})

	_, err := svc.GetTradieMatchByID(context.Background(), 22, "0c2e011c-224d-4f45-bde8-b2e56f02a9c8")
	if err != nil {
		t.Fatalf("get tradie match by id returned error: %v", err)
	}
	if !marked {
		t.Fatal("expected match to be marked viewed")
	}
}

func TestGetJobMatchesForCustomerOwnershipNotFound(t *testing.T) {
	t.Parallel()

	svc := service.New(mockRepo{
		getJobForMatchingFn: func(_ context.Context, _ string) (model.JobForMatching, error) {
			return model.JobForMatching{}, errors.New("unused")
		},
		findCandidateTradiesFn: func(_ context.Context, _ int64, _, _ string) ([]model.CandidateTradie, error) {
			return nil, errors.New("unused")
		},
		insertMatchesFn: func(_ context.Context, _ []model.NewJobMatch) error { return errors.New("unused") },
		getCustomerProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "23f8f7bb-06c9-434a-a6b2-a6c1718eec25", nil
		},
		jobBelongsToCustomerFn: func(_ context.Context, _, _ string) (bool, error) {
			return false, nil
		},
		listByJobIDFn: func(_ context.Context, _ string) ([]model.CustomerJobMatch, error) {
			return nil, errors.New("unused")
		},
		getTradieProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "", errors.New("unused")
		},
		listByTradieIDFn: func(_ context.Context, _ string, _, _ int) ([]model.TradieJobMatch, int, error) {
			return nil, 0, errors.New("unused")
		},
		markViewedFn: func(_ context.Context, _, _ string) error { return errors.New("unused") },
		getByIDAndTradieIDFn: func(_ context.Context, _, _ string) (model.TradieJobMatch, error) {
			return model.TradieJobMatch{}, errors.New("unused")
		},
	})

	_, err := svc.GetJobMatchesForCustomer(context.Background(), 12, "9c72603f-22d6-4a84-9f73-5fef16875bcf")
	if !errors.Is(err, service.ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound, got %v", err)
	}
}

func TestGetTradieMatchByIDNotFound(t *testing.T) {
	t.Parallel()

	svc := service.New(mockRepo{
		getJobForMatchingFn: func(_ context.Context, _ string) (model.JobForMatching, error) {
			return model.JobForMatching{}, errors.New("unused")
		},
		findCandidateTradiesFn: func(_ context.Context, _ int64, _, _ string) ([]model.CandidateTradie, error) {
			return nil, errors.New("unused")
		},
		insertMatchesFn: func(_ context.Context, _ []model.NewJobMatch) error { return errors.New("unused") },
		getCustomerProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "", errors.New("unused")
		},
		jobBelongsToCustomerFn: func(_ context.Context, _, _ string) (bool, error) {
			return false, errors.New("unused")
		},
		listByJobIDFn: func(_ context.Context, _ string) ([]model.CustomerJobMatch, error) {
			return nil, errors.New("unused")
		},
		getTradieProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
			return "5c63ca2f-35de-4383-9fcb-70403bc8f0d3", nil
		},
		listByTradieIDFn: func(_ context.Context, _ string, _, _ int) ([]model.TradieJobMatch, int, error) {
			return nil, 0, errors.New("unused")
		},
		markViewedFn: func(_ context.Context, _, _ string) error { return nil },
		getByIDAndTradieIDFn: func(_ context.Context, _, _ string) (model.TradieJobMatch, error) {
			return model.TradieJobMatch{}, repository.ErrMatchNotFound
		},
	})

	_, err := svc.GetTradieMatchByID(context.Background(), 22, "0c2e011c-224d-4f45-bde8-b2e56f02a9c8")
	if !errors.Is(err, service.ErrMatchNotFound) {
		t.Fatalf("expected ErrMatchNotFound, got %v", err)
	}
}

func TestGenerateForJobUsesSmartScoringWhenFlagEnabled(t *testing.T) {
	t.Parallel()

	var captured []model.NewJobMatch
	svc := service.New(
		mockRepo{
			getJobForMatchingFn: func(_ context.Context, _ string) (model.JobForMatching, error) {
				return model.JobForMatching{
					ID:         "9c72603f-22d6-4a84-9f73-5fef16875bcf",
					CategoryID: 1,
					Suburb:     "Parramatta",
					Postcode:   "2150",
					Status:     "open",
				}, nil
			},
			findCandidateTradiesFn: func(_ context.Context, _ int64, _, _ string) ([]model.CandidateTradie, error) {
				return []model.CandidateTradie{{
					ID:                 "tradie-1",
					Rating:             4.9,
					PostcodeMatch:      true,
					SuburbMatch:        true,
					VerificationStatus: "verified",
					AverageResponseMins: sql.NullFloat64{
						Valid:   true,
						Float64: 15,
					},
					ActiveLeadCount: 1,
				}}, nil
			},
			insertMatchesFn: func(_ context.Context, matches []model.NewJobMatch) error {
				captured = matches
				return nil
			},
			getCustomerProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
				return "", errors.New("unused")
			},
			jobBelongsToCustomerFn: func(_ context.Context, _, _ string) (bool, error) {
				return false, errors.New("unused")
			},
			listByJobIDFn: func(_ context.Context, _ string) ([]model.CustomerJobMatch, error) {
				return nil, errors.New("unused")
			},
			getTradieProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
				return "", errors.New("unused")
			},
			listByTradieIDFn: func(_ context.Context, _ string, _, _ int) ([]model.TradieJobMatch, int, error) {
				return nil, 0, errors.New("unused")
			},
			markViewedFn: func(_ context.Context, _, _ string) error { return errors.New("unused") },
			getByIDAndTradieIDFn: func(_ context.Context, _, _ string) (model.TradieJobMatch, error) {
				return model.TradieJobMatch{}, errors.New("unused")
			},
		},
		mockFeatureFlags{
			isEnabledFn: func(_ context.Context, key string) (bool, error) {
				return key == "smart_lead_matching", nil
			},
		},
	)

	if err := svc.GenerateForJob(context.Background(), "9c72603f-22d6-4a84-9f73-5fef16875bcf"); err != nil {
		t.Fatalf("generate for job returned error: %v", err)
	}

	if len(captured) != 1 {
		t.Fatalf("expected 1 match, got %d", len(captured))
	}

	if !strings.Contains(captured[0].LeadReason, "fast responder") {
		t.Fatalf("expected smart scoring reasons, got %q", captured[0].LeadReason)
	}
	if !strings.Contains(captured[0].LeadReason, "verified tradie") {
		t.Fatalf("expected verified tradie reason, got %q", captured[0].LeadReason)
	}
}

func TestGenerateForJobFallsBackToBaselineWhenFlagDisabled(t *testing.T) {
	t.Parallel()

	var captured []model.NewJobMatch
	svc := service.New(
		mockRepo{
			getJobForMatchingFn: func(_ context.Context, _ string) (model.JobForMatching, error) {
				return model.JobForMatching{
					ID:         "9c72603f-22d6-4a84-9f73-5fef16875bcf",
					CategoryID: 1,
					Suburb:     "Parramatta",
					Postcode:   "2150",
					Status:     "open",
				}, nil
			},
			findCandidateTradiesFn: func(_ context.Context, _ int64, _, _ string) ([]model.CandidateTradie, error) {
				return []model.CandidateTradie{{
					ID:                 "tradie-1",
					Rating:             4.9,
					PostcodeMatch:      true,
					SuburbMatch:        true,
					VerificationStatus: "verified",
					AverageResponseMins: sql.NullFloat64{
						Valid:   true,
						Float64: 15,
					},
					ActiveLeadCount: 1,
				}}, nil
			},
			insertMatchesFn: func(_ context.Context, matches []model.NewJobMatch) error {
				captured = matches
				return nil
			},
			getCustomerProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
				return "", errors.New("unused")
			},
			jobBelongsToCustomerFn: func(_ context.Context, _, _ string) (bool, error) {
				return false, errors.New("unused")
			},
			listByJobIDFn: func(_ context.Context, _ string) ([]model.CustomerJobMatch, error) {
				return nil, errors.New("unused")
			},
			getTradieProfileIDByUserIDFn: func(_ context.Context, _ int64) (string, error) {
				return "", errors.New("unused")
			},
			listByTradieIDFn: func(_ context.Context, _ string, _, _ int) ([]model.TradieJobMatch, int, error) {
				return nil, 0, errors.New("unused")
			},
			markViewedFn: func(_ context.Context, _, _ string) error { return errors.New("unused") },
			getByIDAndTradieIDFn: func(_ context.Context, _, _ string) (model.TradieJobMatch, error) {
				return model.TradieJobMatch{}, errors.New("unused")
			},
		},
		mockFeatureFlags{
			isEnabledFn: func(_ context.Context, _ string) (bool, error) {
				return false, nil
			},
		},
	)

	if err := svc.GenerateForJob(context.Background(), "9c72603f-22d6-4a84-9f73-5fef16875bcf"); err != nil {
		t.Fatalf("generate for job returned error: %v", err)
	}

	if len(captured) != 1 {
		t.Fatalf("expected 1 match, got %d", len(captured))
	}

	var breakdown map[string]int
	if err := json.Unmarshal(captured[0].ScoreBreakdown, &breakdown); err != nil {
		t.Fatalf("expected json score breakdown, got error: %v", err)
	}

	// Baseline scoring uses neutral defaults for these components.
	if breakdown["response_fit"] != 5 {
		t.Fatalf("expected baseline response_fit=5, got %d", breakdown["response_fit"])
	}
	if breakdown["availability_fit"] != 5 {
		t.Fatalf("expected baseline availability_fit=5, got %d", breakdown["availability_fit"])
	}
}
