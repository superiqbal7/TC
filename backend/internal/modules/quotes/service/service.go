package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"tradieconnect/backend/internal/common/sanitize"
	"tradieconnect/backend/internal/modules/quotes/dto"
	"tradieconnect/backend/internal/modules/quotes/model"
	"tradieconnect/backend/internal/modules/quotes/repository"
)

const timestampLayout = "2006-01-02T15:04:05Z07:00"

// Repository defines persistence operations required by quote service.
type Repository interface {
	GetTradieProfileIDByUserID(ctx context.Context, userID int64) (string, error)
	GetCustomerProfileIDByUserID(ctx context.Context, userID int64) (string, error)
	GetMatchByIDAndTradieID(ctx context.Context, matchID, tradieID string) (model.MatchForQuote, error)
	Create(ctx context.Context, jobID, tradieID string, input dto.SubmitQuoteRequest) (model.Quote, error)
	GetByJobAndTradieID(ctx context.Context, jobID, tradieID string) (model.Quote, error)
	JobBelongsToCustomer(ctx context.Context, jobID, customerID string) (bool, error)
	ListByJobID(ctx context.Context, jobID string) ([]model.Quote, error)
	GetByIDAndCustomerID(ctx context.Context, quoteID, customerID string) (model.Quote, error)
	GetByIDAndTradieID(ctx context.Context, quoteID, tradieID string) (model.Quote, error)
	MarkMatchQuoted(ctx context.Context, matchID, tradieID string) error
	AcceptQuoteAndRejectCompeting(ctx context.Context, quoteID, jobID, tradieID string) error
	RejectQuoteForCustomer(ctx context.Context, quoteID, jobID, tradieID string) error
}

// Service contains quote business rules for tradies and customers.
type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) SubmitQuote(ctx context.Context, userID int64, matchID string, input dto.SubmitQuoteRequest) (dto.QuoteResponse, error) {
	if _, err := uuid.Parse(matchID); err != nil {
		return dto.QuoteResponse{}, ValidationError{Items: []FieldError{{
			Field:   "match_id",
			Message: "match id must be a valid UUID",
		}}}
	}

	normalized := normalizeSubmitInput(input)
	if err := validateSubmitRequest(normalized); err != nil {
		return dto.QuoteResponse{}, err
	}

	tradieID, err := s.repo.GetTradieProfileIDByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrTradieProfileNotFound) {
			return dto.QuoteResponse{}, ErrTradieProfileNotFound
		}
		return dto.QuoteResponse{}, fmt.Errorf("resolve tradie profile: %w", err)
	}

	match, err := s.repo.GetMatchByIDAndTradieID(ctx, matchID, tradieID)
	if err != nil {
		if errors.Is(err, repository.ErrMatchNotFound) {
			return dto.QuoteResponse{}, ErrMatchNotFound
		}
		return dto.QuoteResponse{}, fmt.Errorf("load tradie match: %w", err)
	}

	if match.JobStatus != "open" {
		return dto.QuoteResponse{}, ErrJobNotOpen
	}
	if match.MatchStatus == "rejected" {
		return dto.QuoteResponse{}, ErrQuoteDecisionNotAllowed
	}

	_, err = s.repo.GetByJobAndTradieID(ctx, match.JobID, tradieID)
	if err == nil {
		return dto.QuoteResponse{}, ErrQuoteAlreadyExists
	}
	if !errors.Is(err, repository.ErrQuoteNotFound) {
		return dto.QuoteResponse{}, fmt.Errorf("check existing quote: %w", err)
	}

	created, err := s.repo.Create(ctx, match.JobID, tradieID, normalized)
	if err != nil {
		if errors.Is(err, repository.ErrQuoteAlreadyExists) {
			return dto.QuoteResponse{}, ErrQuoteAlreadyExists
		}
		return dto.QuoteResponse{}, fmt.Errorf("create quote: %w", err)
	}

	if err := s.repo.MarkMatchQuoted(ctx, match.ID, tradieID); err != nil {
		return dto.QuoteResponse{}, fmt.Errorf("mark match quoted: %w", err)
	}

	return toQuoteResponse(created), nil
}

func (s *Service) GetTradieQuoteForMatch(ctx context.Context, userID int64, matchID string) (dto.QuoteResponse, error) {
	if _, err := uuid.Parse(matchID); err != nil {
		return dto.QuoteResponse{}, ValidationError{Items: []FieldError{{
			Field:   "match_id",
			Message: "match id must be a valid UUID",
		}}}
	}

	tradieID, err := s.repo.GetTradieProfileIDByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrTradieProfileNotFound) {
			return dto.QuoteResponse{}, ErrTradieProfileNotFound
		}
		return dto.QuoteResponse{}, fmt.Errorf("resolve tradie profile: %w", err)
	}

	match, err := s.repo.GetMatchByIDAndTradieID(ctx, matchID, tradieID)
	if err != nil {
		if errors.Is(err, repository.ErrMatchNotFound) {
			return dto.QuoteResponse{}, ErrMatchNotFound
		}
		return dto.QuoteResponse{}, fmt.Errorf("load tradie match: %w", err)
	}

	quote, err := s.repo.GetByJobAndTradieID(ctx, match.JobID, tradieID)
	if err != nil {
		if errors.Is(err, repository.ErrQuoteNotFound) {
			return dto.QuoteResponse{}, ErrQuoteNotFound
		}
		return dto.QuoteResponse{}, fmt.Errorf("get quote for tradie match: %w", err)
	}

	return toQuoteResponse(quote), nil
}

func (s *Service) ListJobQuotesForCustomer(ctx context.Context, userID int64, jobID string) (dto.ListJobQuotesResponse, error) {
	if _, err := uuid.Parse(jobID); err != nil {
		return dto.ListJobQuotesResponse{}, ValidationError{Items: []FieldError{{
			Field:   "job_id",
			Message: "job id must be a valid UUID",
		}}}
	}

	customerID, err := s.repo.GetCustomerProfileIDByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrCustomerProfileNotFound) {
			return dto.ListJobQuotesResponse{}, ErrCustomerProfileNotFound
		}
		return dto.ListJobQuotesResponse{}, fmt.Errorf("resolve customer profile: %w", err)
	}

	belongs, err := s.repo.JobBelongsToCustomer(ctx, jobID, customerID)
	if err != nil {
		return dto.ListJobQuotesResponse{}, fmt.Errorf("check job ownership: %w", err)
	}
	if !belongs {
		return dto.ListJobQuotesResponse{}, ErrJobNotFound
	}

	items, err := s.repo.ListByJobID(ctx, jobID)
	if err != nil {
		return dto.ListJobQuotesResponse{}, fmt.Errorf("list quotes by job id: %w", err)
	}

	mapped := make([]dto.QuoteResponse, 0, len(items))
	for _, item := range items {
		mapped = append(mapped, toQuoteResponse(item))
	}

	return dto.ListJobQuotesResponse{Items: mapped}, nil
}

func (s *Service) GetQuoteByIDForCustomer(ctx context.Context, userID int64, quoteID string) (dto.QuoteResponse, error) {
	if _, err := uuid.Parse(quoteID); err != nil {
		return dto.QuoteResponse{}, ValidationError{Items: []FieldError{{
			Field:   "id",
			Message: "id must be a valid UUID",
		}}}
	}

	customerID, err := s.repo.GetCustomerProfileIDByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrCustomerProfileNotFound) {
			return dto.QuoteResponse{}, ErrCustomerProfileNotFound
		}
		return dto.QuoteResponse{}, fmt.Errorf("resolve customer profile: %w", err)
	}

	quote, err := s.repo.GetByIDAndCustomerID(ctx, quoteID, customerID)
	if err != nil {
		if errors.Is(err, repository.ErrQuoteNotFound) {
			return dto.QuoteResponse{}, ErrQuoteNotFound
		}
		return dto.QuoteResponse{}, fmt.Errorf("get quote by id for customer: %w", err)
	}

	return toQuoteResponse(quote), nil
}

func (s *Service) GetQuoteByIDForTradie(ctx context.Context, userID int64, quoteID string) (dto.QuoteResponse, error) {
	if _, err := uuid.Parse(quoteID); err != nil {
		return dto.QuoteResponse{}, ValidationError{Items: []FieldError{{
			Field:   "id",
			Message: "id must be a valid UUID",
		}}}
	}

	tradieID, err := s.repo.GetTradieProfileIDByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrTradieProfileNotFound) {
			return dto.QuoteResponse{}, ErrTradieProfileNotFound
		}
		return dto.QuoteResponse{}, fmt.Errorf("resolve tradie profile: %w", err)
	}

	quote, err := s.repo.GetByIDAndTradieID(ctx, quoteID, tradieID)
	if err != nil {
		if errors.Is(err, repository.ErrQuoteNotFound) {
			return dto.QuoteResponse{}, ErrQuoteNotFound
		}
		return dto.QuoteResponse{}, fmt.Errorf("get quote by id for tradie: %w", err)
	}

	return toQuoteResponse(quote), nil
}

func (s *Service) AcceptQuote(ctx context.Context, userID int64, quoteID string) (dto.QuoteResponse, error) {
	if _, err := uuid.Parse(quoteID); err != nil {
		return dto.QuoteResponse{}, ValidationError{Items: []FieldError{{
			Field:   "id",
			Message: "id must be a valid UUID",
		}}}
	}

	customerID, err := s.repo.GetCustomerProfileIDByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrCustomerProfileNotFound) {
			return dto.QuoteResponse{}, ErrCustomerProfileNotFound
		}
		return dto.QuoteResponse{}, fmt.Errorf("resolve customer profile: %w", err)
	}

	quote, err := s.repo.GetByIDAndCustomerID(ctx, quoteID, customerID)
	if err != nil {
		if errors.Is(err, repository.ErrQuoteNotFound) {
			return dto.QuoteResponse{}, ErrQuoteNotFound
		}
		return dto.QuoteResponse{}, fmt.Errorf("load quote for accept: %w", err)
	}

	if quote.Status != string(dto.QuoteStatusSubmitted) {
		return dto.QuoteResponse{}, ErrQuoteDecisionNotAllowed
	}

	if err := s.repo.AcceptQuoteAndRejectCompeting(ctx, quote.ID, quote.JobID, quote.TradieID); err != nil {
		if errors.Is(err, repository.ErrQuoteStatusConflict) {
			return dto.QuoteResponse{}, ErrQuoteDecisionNotAllowed
		}
		return dto.QuoteResponse{}, fmt.Errorf("accept quote decision: %w", err)
	}

	updated, err := s.repo.GetByIDAndCustomerID(ctx, quoteID, customerID)
	if err != nil {
		if errors.Is(err, repository.ErrQuoteNotFound) {
			return dto.QuoteResponse{}, ErrQuoteNotFound
		}
		return dto.QuoteResponse{}, fmt.Errorf("reload accepted quote: %w", err)
	}

	return toQuoteResponse(updated), nil
}

func (s *Service) RejectQuote(ctx context.Context, userID int64, quoteID string) (dto.QuoteResponse, error) {
	if _, err := uuid.Parse(quoteID); err != nil {
		return dto.QuoteResponse{}, ValidationError{Items: []FieldError{{
			Field:   "id",
			Message: "id must be a valid UUID",
		}}}
	}

	customerID, err := s.repo.GetCustomerProfileIDByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrCustomerProfileNotFound) {
			return dto.QuoteResponse{}, ErrCustomerProfileNotFound
		}
		return dto.QuoteResponse{}, fmt.Errorf("resolve customer profile: %w", err)
	}

	quote, err := s.repo.GetByIDAndCustomerID(ctx, quoteID, customerID)
	if err != nil {
		if errors.Is(err, repository.ErrQuoteNotFound) {
			return dto.QuoteResponse{}, ErrQuoteNotFound
		}
		return dto.QuoteResponse{}, fmt.Errorf("load quote for reject: %w", err)
	}

	if quote.Status != string(dto.QuoteStatusSubmitted) {
		return dto.QuoteResponse{}, ErrQuoteDecisionNotAllowed
	}

	if err := s.repo.RejectQuoteForCustomer(ctx, quote.ID, quote.JobID, quote.TradieID); err != nil {
		if errors.Is(err, repository.ErrQuoteStatusConflict) {
			return dto.QuoteResponse{}, ErrQuoteDecisionNotAllowed
		}
		return dto.QuoteResponse{}, fmt.Errorf("reject quote decision: %w", err)
	}

	updated, err := s.repo.GetByIDAndCustomerID(ctx, quoteID, customerID)
	if err != nil {
		if errors.Is(err, repository.ErrQuoteNotFound) {
			return dto.QuoteResponse{}, ErrQuoteNotFound
		}
		return dto.QuoteResponse{}, fmt.Errorf("reload rejected quote: %w", err)
	}

	return toQuoteResponse(updated), nil
}

func normalizeSubmitInput(input dto.SubmitQuoteRequest) dto.SubmitQuoteRequest {
	return dto.SubmitQuoteRequest{
		Amount:            input.Amount,
		Message:           sanitize.PlainText(input.Message),
		EstimatedTimeline: sanitize.PlainText(input.EstimatedTimeline),
	}
}

func toQuoteResponse(item model.Quote) dto.QuoteResponse {
	status := dto.QuoteStatusSubmitted
	if isQuoteStatus(item.Status) {
		status = dto.QuoteStatus(item.Status)
	}

	return dto.QuoteResponse{
		ID:                 item.ID,
		JobID:              item.JobID,
		TradieID:           item.TradieID,
		Amount:             item.Amount,
		Message:            item.Message,
		EstimatedTimeline:  item.EstimatedTimeline,
		Status:             status,
		CreatedAt:          item.CreatedAt.UTC().Format(timestampLayout),
		UpdatedAt:          item.UpdatedAt.UTC().Format(timestampLayout),
		TradieBusinessName: item.TradieBusinessName,
		TradieRating:       item.TradieRating,
	}
}
