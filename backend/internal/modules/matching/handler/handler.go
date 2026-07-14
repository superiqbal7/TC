package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"tradieconnect/backend/internal/common/response"
	authmiddleware "tradieconnect/backend/internal/modules/auth/middleware"
	"tradieconnect/backend/internal/modules/matching/dto"
	"tradieconnect/backend/internal/modules/matching/service"
)

// Service defines match retrieval use-cases required by handlers.
type Service interface {
	GetJobMatchesForCustomer(ctx context.Context, userID int64, jobID string) (dto.CustomerJobMatchesResponse, error)
	GetJobMatchesForAdmin(ctx context.Context, jobID string) (dto.CustomerJobMatchesResponse, error)
	ListTradieMatches(ctx context.Context, userID int64, page, pageSize int) (dto.TradieMatchesResponse, error)
	GetTradieMatchByID(ctx context.Context, userID int64, matchID string) (dto.TradieJobMatchResponse, error)
}

// Handler binds matching endpoints to HTTP transport.
type Handler struct {
	service Service
	logger  *slog.Logger
}

func New(service Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) RegisterRoutes(apiV1 *http.ServeMux, authMW *authmiddleware.Manager) {
	// Backward-compatible endpoints from Step 10.
	apiV1.Handle("GET /jobs/{id}/matches", authMW.RequireRole("customer")(http.HandlerFunc(h.getCustomerJobMatches)))
	apiV1.Handle("GET /tradie/matches", authMW.RequireRole("tradie")(http.HandlerFunc(h.listTradieMatches)))
	apiV1.Handle("GET /tradie/matches/{id}", authMW.RequireRole("tradie")(http.HandlerFunc(h.getTradieMatchByID)))

	// Step 21 lead-matching aliases and admin inspection endpoint.
	apiV1.Handle("GET /jobs/{id}/lead-matches", authMW.RequireRole("customer")(http.HandlerFunc(h.getCustomerJobMatches)))
	apiV1.Handle("GET /tradie/leads", authMW.RequireRole("tradie")(http.HandlerFunc(h.listTradieMatches)))
	apiV1.Handle("GET /tradie/leads/{id}", authMW.RequireRole("tradie")(http.HandlerFunc(h.getTradieMatchByID)))
	apiV1.Handle("GET /admin/jobs/{id}/lead-matches", authMW.RequireRole("admin")(http.HandlerFunc(h.getAdminJobMatches)))
}

func (h *Handler) getCustomerJobMatches(w http.ResponseWriter, r *http.Request) {
	actor, ok := authmiddleware.ActorFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
			Code:    "UNAUTHORIZED",
			Message: "missing auth context",
		}})
		return
	}
	if actor.Role != "customer" {
		response.Error(w, http.StatusForbidden, "forbidden", []response.ErrorItem{{
			Code:    "FORBIDDEN",
			Message: "customer access is required",
		}})
		return
	}

	jobID := r.PathValue("id")
	if jobID == "" {
		response.Error(w, http.StatusBadRequest, "invalid job id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "id is required",
		}})
		return
	}

	result, err := h.service.GetJobMatchesForCustomer(r.Context(), actor.UserID, jobID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) listTradieMatches(w http.ResponseWriter, r *http.Request) {
	actor, ok := authmiddleware.ActorFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
			Code:    "UNAUTHORIZED",
			Message: "missing auth context",
		}})
		return
	}
	if actor.Role != "tradie" {
		response.Error(w, http.StatusForbidden, "forbidden", []response.ErrorItem{{
			Code:    "FORBIDDEN",
			Message: "tradie access is required",
		}})
		return
	}

	page := parsePositiveInt(r.URL.Query().Get("page"), 1)
	pageSize := parsePositiveInt(r.URL.Query().Get("pageSize"), 20)

	result, err := h.service.ListTradieMatches(r.Context(), actor.UserID, page, pageSize)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) getTradieMatchByID(w http.ResponseWriter, r *http.Request) {
	actor, ok := authmiddleware.ActorFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
			Code:    "UNAUTHORIZED",
			Message: "missing auth context",
		}})
		return
	}
	if actor.Role != "tradie" {
		response.Error(w, http.StatusForbidden, "forbidden", []response.ErrorItem{{
			Code:    "FORBIDDEN",
			Message: "tradie access is required",
		}})
		return
	}

	matchID := r.PathValue("id")
	if matchID == "" {
		response.Error(w, http.StatusBadRequest, "invalid match id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "id is required",
		}})
		return
	}

	result, err := h.service.GetTradieMatchByID(r.Context(), actor.UserID, matchID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) getAdminJobMatches(w http.ResponseWriter, r *http.Request) {
	actor, ok := authmiddleware.ActorFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
			Code:    "UNAUTHORIZED",
			Message: "missing auth context",
		}})
		return
	}
	if actor.Role != "admin" {
		response.Error(w, http.StatusForbidden, "forbidden", []response.ErrorItem{{
			Code:    "FORBIDDEN",
			Message: "admin access is required",
		}})
		return
	}

	jobID := r.PathValue("id")
	if jobID == "" {
		response.Error(w, http.StatusBadRequest, "invalid job id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "id is required",
		}})
		return
	}

	result, err := h.service.GetJobMatchesForAdmin(r.Context(), jobID)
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
			Message: "customer profile is required",
		}})
	case errors.Is(err, service.ErrTradieProfileNotFound):
		response.Error(w, http.StatusNotFound, "tradie profile not found", []response.ErrorItem{{
			Code:    "TRADIE_PROFILE_NOT_FOUND",
			Message: "tradie profile is required",
		}})
	case errors.Is(err, service.ErrJobNotFound):
		response.Error(w, http.StatusNotFound, "job not found", []response.ErrorItem{{
			Code:    "JOB_NOT_FOUND",
			Message: "requested job does not exist",
		}})
	case errors.Is(err, service.ErrMatchNotFound):
		response.Error(w, http.StatusNotFound, "match not found", []response.ErrorItem{{
			Code:    "MATCH_NOT_FOUND",
			Message: "requested match does not exist",
		}})
	default:
		h.logger.Error("matching_handler_error", "error", err)
		response.Error(w, http.StatusInternalServerError, "something went wrong", []response.ErrorItem{{
			Code:    "INTERNAL_SERVER_ERROR",
			Message: "An unexpected error occurred.",
		}})
	}
}

func parsePositiveInt(value string, fallback int) int {
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}

	return parsed
}
