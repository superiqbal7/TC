package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"tradieconnect/backend/internal/common/response"
	authmiddleware "tradieconnect/backend/internal/modules/auth/middleware"
	"tradieconnect/backend/internal/modules/quoteanalysis/dto"
	"tradieconnect/backend/internal/modules/quoteanalysis/service"
)

// Service defines quote analysis use-cases required by handlers.
type Service interface {
	GetComparisonForCustomer(ctx context.Context, userID int64, jobID string) (dto.QuoteComparisonResponse, error)
}

// Handler binds quote analysis routes to HTTP transport.
type Handler struct {
	service Service
	logger  *slog.Logger
}

func New(service Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) RegisterRoutes(apiV1 *http.ServeMux, authMW *authmiddleware.Manager) {
	apiV1.Handle("GET /jobs/{jobId}/quote-comparison", authMW.RequireRole("customer")(http.HandlerFunc(h.getComparisonForCustomer)))
}

func (h *Handler) getComparisonForCustomer(w http.ResponseWriter, r *http.Request) {
	actor, ok := authmiddleware.ActorFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
			Code:    "UNAUTHORIZED",
			Message: "missing auth context",
		}})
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

	result, err := h.service.GetComparisonForCustomer(r.Context(), actor.UserID, jobID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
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
	case errors.Is(err, service.ErrCustomerProfileNotFound):
		response.Error(w, http.StatusNotFound, "customer profile not found", []response.ErrorItem{{
			Code:    "CUSTOMER_PROFILE_NOT_FOUND",
			Message: "create your customer profile before comparing quotes",
		}})
	case errors.Is(err, service.ErrJobNotFound):
		response.Error(w, http.StatusNotFound, "job not found", []response.ErrorItem{{
			Code:    "JOB_NOT_FOUND",
			Message: "requested job does not exist",
		}})
	default:
		h.logger.Error("quote_analysis_handler_error", "error", err)
		response.Error(w, http.StatusInternalServerError, "something went wrong", []response.ErrorItem{{
			Code:    "INTERNAL_SERVER_ERROR",
			Message: "An unexpected error occurred.",
		}})
	}
}
