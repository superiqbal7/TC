package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"tradieconnect/backend/internal/common/response"
	authmiddleware "tradieconnect/backend/internal/modules/auth/middleware"
	"tradieconnect/backend/internal/modules/quotes/dto"
	"tradieconnect/backend/internal/modules/quotes/service"
)

// Service defines quote use-cases required by handlers.
type Service interface {
	SubmitQuote(ctx context.Context, userID int64, matchID string, input dto.SubmitQuoteRequest) (dto.QuoteResponse, error)
	GetTradieQuoteForMatch(ctx context.Context, userID int64, matchID string) (dto.QuoteResponse, error)
	ListJobQuotesForCustomer(ctx context.Context, userID int64, jobID string) (dto.ListJobQuotesResponse, error)
	GetQuoteByIDForCustomer(ctx context.Context, userID int64, quoteID string) (dto.QuoteResponse, error)
	GetQuoteByIDForTradie(ctx context.Context, userID int64, quoteID string) (dto.QuoteResponse, error)
	AcceptQuote(ctx context.Context, userID int64, quoteID string) (dto.QuoteResponse, error)
	RejectQuote(ctx context.Context, userID int64, quoteID string) (dto.QuoteResponse, error)
}

// Handler binds quote routes to HTTP transport.
type Handler struct {
	service Service
	logger  *slog.Logger
}

func New(service Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) RegisterRoutes(apiV1 *http.ServeMux, authMW *authmiddleware.Manager) {
	// Backward-compatible route set from Step 11.
	apiV1.Handle("POST /tradie/matches/{matchId}/quotes", authMW.RequireRole("tradie")(http.HandlerFunc(h.submitQuote)))
	apiV1.Handle("GET /tradie/matches/{matchId}/quotes", authMW.RequireRole("tradie")(http.HandlerFunc(h.getTradieQuoteForMatch)))

	// Step 21 lead-focused aliases.
	apiV1.Handle("POST /tradie/leads/{matchId}/quotes", authMW.RequireRole("tradie")(http.HandlerFunc(h.submitQuote)))
	apiV1.Handle("GET /tradie/leads/{matchId}/quotes", authMW.RequireRole("tradie")(http.HandlerFunc(h.getTradieQuoteForMatch)))

	apiV1.Handle("GET /jobs/{jobId}/quotes", authMW.RequireRole("customer")(http.HandlerFunc(h.listJobQuotes)))
	apiV1.Handle("GET /quotes/{id}", authMW.RequireAuth(http.HandlerFunc(h.getQuoteByID)))
	apiV1.Handle("POST /quotes/{id}/accept", authMW.RequireRole("customer")(http.HandlerFunc(h.acceptQuote)))
	apiV1.Handle("POST /quotes/{id}/reject", authMW.RequireRole("customer")(http.HandlerFunc(h.rejectQuote)))
}

func (h *Handler) submitQuote(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.requireRole(w, r, "tradie")
	if !ok {
		return
	}

	matchID := r.PathValue("matchId")
	if matchID == "" {
		response.Error(w, http.StatusBadRequest, "invalid match id", []response.ErrorItem{{
			Field:   "matchId",
			Code:    "VALIDATION_ERROR",
			Message: "matchId is required",
		}})
		return
	}

	var payload dto.SubmitQuoteRequest
	if err := decodeJSON(r, &payload); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload", []response.ErrorItem{{
			Code:    "INVALID_PAYLOAD",
			Message: err.Error(),
		}})
		return
	}

	created, err := h.service.SubmitQuote(r.Context(), actor.UserID, matchID, payload)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	h.logger.Info("quote_submitted", "quote_id", created.ID, "job_id", created.JobID, "tradie_id", created.TradieID)
	response.Success(w, http.StatusCreated, "quote submitted", created)
}

func (h *Handler) getTradieQuoteForMatch(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.requireRole(w, r, "tradie")
	if !ok {
		return
	}

	matchID := r.PathValue("matchId")
	if matchID == "" {
		response.Error(w, http.StatusBadRequest, "invalid match id", []response.ErrorItem{{
			Field:   "matchId",
			Code:    "VALIDATION_ERROR",
			Message: "matchId is required",
		}})
		return
	}

	quote, err := h.service.GetTradieQuoteForMatch(r.Context(), actor.UserID, matchID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", quote)
}

func (h *Handler) listJobQuotes(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.requireRole(w, r, "customer")
	if !ok {
		return
	}

	jobID := r.PathValue("jobId")
	if jobID == "" {
		response.Error(w, http.StatusBadRequest, "invalid job id", []response.ErrorItem{{
			Field:   "jobId",
			Code:    "VALIDATION_ERROR",
			Message: "jobId is required",
		}})
		return
	}

	result, err := h.service.ListJobQuotesForCustomer(r.Context(), actor.UserID, jobID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) getQuoteByID(w http.ResponseWriter, r *http.Request) {
	actor, ok := authmiddleware.ActorFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
			Code:    "UNAUTHORIZED",
			Message: "missing auth context",
		}})
		return
	}

	quoteID := r.PathValue("id")
	if quoteID == "" {
		response.Error(w, http.StatusBadRequest, "invalid quote id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "id is required",
		}})
		return
	}

	var (
		quote dto.QuoteResponse
		err   error
	)

	switch actor.Role {
	case "customer":
		quote, err = h.service.GetQuoteByIDForCustomer(r.Context(), actor.UserID, quoteID)
	case "tradie":
		quote, err = h.service.GetQuoteByIDForTradie(r.Context(), actor.UserID, quoteID)
	default:
		response.Error(w, http.StatusForbidden, "forbidden", []response.ErrorItem{{
			Code:    "FORBIDDEN",
			Message: "customer or tradie access is required",
		}})
		return
	}

	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", quote)
}

func (h *Handler) acceptQuote(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.requireRole(w, r, "customer")
	if !ok {
		return
	}

	quoteID := r.PathValue("id")
	if quoteID == "" {
		response.Error(w, http.StatusBadRequest, "invalid quote id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "id is required",
		}})
		return
	}

	updated, err := h.service.AcceptQuote(r.Context(), actor.UserID, quoteID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	h.logger.Info("quote_accepted", "quote_id", updated.ID, "job_id", updated.JobID, "customer_user_id", actor.UserID)
	response.Success(w, http.StatusOK, "quote accepted", updated)
}

func (h *Handler) rejectQuote(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.requireRole(w, r, "customer")
	if !ok {
		return
	}

	quoteID := r.PathValue("id")
	if quoteID == "" {
		response.Error(w, http.StatusBadRequest, "invalid quote id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "id is required",
		}})
		return
	}

	updated, err := h.service.RejectQuote(r.Context(), actor.UserID, quoteID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	h.logger.Info("quote_rejected", "quote_id", updated.ID, "job_id", updated.JobID, "customer_user_id", actor.UserID)
	response.Success(w, http.StatusOK, "quote rejected", updated)
}

func (h *Handler) requireRole(w http.ResponseWriter, r *http.Request, role string) (authmiddleware.Context, bool) {
	actor, ok := authmiddleware.ActorFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
			Code:    "UNAUTHORIZED",
			Message: "missing auth context",
		}})
		return authmiddleware.Context{}, false
	}

	if actor.Role != role {
		response.Error(w, http.StatusForbidden, "forbidden", []response.ErrorItem{{
			Code:    "FORBIDDEN",
			Message: role + " access is required",
		}})
		return authmiddleware.Context{}, false
	}

	return actor, true
}

func (h *Handler) writeServiceError(w http.ResponseWriter, err error) {
	var validationErr service.ValidationError
	if errors.As(err, &validationErr) {
		items := make([]response.ErrorItem, 0, len(validationErr.Items))
		for _, item := range validationErr.Items {
			items = append(items, response.ErrorItem{
				Field:   item.Field,
				Code:    "VALIDATION_ERROR",
				Message: item.Message,
			})
		}
		response.Error(w, http.StatusBadRequest, "validation failed", items)
		return
	}

	switch {
	case errors.Is(err, service.ErrTradieProfileNotFound):
		response.Error(w, http.StatusNotFound, "tradie profile not found", []response.ErrorItem{{
			Code:    "TRADIE_PROFILE_NOT_FOUND",
			Message: "create your tradie profile before sending quotes",
		}})
	case errors.Is(err, service.ErrCustomerProfileNotFound):
		response.Error(w, http.StatusNotFound, "customer profile not found", []response.ErrorItem{{
			Code:    "CUSTOMER_PROFILE_NOT_FOUND",
			Message: "create your customer profile before managing quotes",
		}})
	case errors.Is(err, service.ErrMatchNotFound):
		response.Error(w, http.StatusNotFound, "match not found", []response.ErrorItem{{
			Code:    "MATCH_NOT_FOUND",
			Message: "requested match does not exist",
		}})
	case errors.Is(err, service.ErrJobNotFound):
		response.Error(w, http.StatusNotFound, "job not found", []response.ErrorItem{{
			Code:    "JOB_NOT_FOUND",
			Message: "requested job does not exist",
		}})
	case errors.Is(err, service.ErrQuoteNotFound):
		response.Error(w, http.StatusNotFound, "quote not found", []response.ErrorItem{{
			Code:    "QUOTE_NOT_FOUND",
			Message: "requested quote does not exist",
		}})
	case errors.Is(err, service.ErrQuoteAlreadyExists):
		response.Error(w, http.StatusConflict, "quote already exists", []response.ErrorItem{{
			Code:    "QUOTE_ALREADY_EXISTS",
			Message: "you have already submitted a quote for this job",
		}})
	case errors.Is(err, service.ErrQuoteDecisionNotAllowed):
		response.Error(w, http.StatusConflict, "quote decision not allowed", []response.ErrorItem{{
			Code:    "QUOTE_DECISION_NOT_ALLOWED",
			Message: "this quote cannot be changed in its current state",
		}})
	case errors.Is(err, service.ErrJobNotOpen):
		response.Error(w, http.StatusConflict, "job is not open", []response.ErrorItem{{
			Code:    "JOB_NOT_OPEN",
			Message: "quotes can only be submitted for open jobs",
		}})
	default:
		h.logger.Error("quotes_handler_error", "error", err)
		response.Error(w, http.StatusInternalServerError, "something went wrong", []response.ErrorItem{{
			Code:    "INTERNAL_SERVER_ERROR",
			Message: "An unexpected error occurred.",
		}})
	}
}

func decodeJSON(r *http.Request, dst interface{}) error {
	defer r.Body.Close()

	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}

	var trailing json.RawMessage
	if err := decoder.Decode(&trailing); err != io.EOF {
		return errors.New("request body must contain a single JSON object")
	}

	return nil
}
