package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"tradieconnect/backend/internal/common/response"
	authmiddleware "tradieconnect/backend/internal/modules/auth/middleware"
	"tradieconnect/backend/internal/modules/reviews/dto"
	"tradieconnect/backend/internal/modules/reviews/service"
)

// Service defines review use-cases required by handlers.
type Service interface {
	CreateReview(ctx context.Context, userID int64, input dto.CreateReviewRequest) (dto.ReviewResponse, error)
	GetMyReviewForJob(ctx context.Context, userID int64, jobID string) (dto.ReviewResponse, error)
	ListTradieReviews(ctx context.Context, tradieID string, page, pageSize int) (dto.TradieReviewsResponse, error)
	GetTradieRatingSummary(ctx context.Context, tradieID string) (dto.TradieRatingSummaryResponse, error)
	ListAdminReviews(ctx context.Context, status string, page, pageSize int) (dto.AdminListReviewsResponse, error)
	HideReview(ctx context.Context, reviewID string) (dto.ReviewResponse, error)
	PublishReview(ctx context.Context, reviewID string) (dto.ReviewResponse, error)
}

// Handler binds review routes to HTTP transport.
type Handler struct {
	service Service
	logger  *slog.Logger
}

func New(service Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) RegisterRoutes(apiV1 *http.ServeMux, authMW *authmiddleware.Manager) {
	apiV1.Handle("POST /reviews", authMW.RequireRole("customer")(http.HandlerFunc(h.createReview)))
	apiV1.Handle("GET /jobs/{jobId}/reviews/me", authMW.RequireRole("customer")(http.HandlerFunc(h.getMyReviewForJob)))

	apiV1.HandleFunc("GET /tradies/{id}/reviews", h.listTradieReviews)
	apiV1.HandleFunc("GET /tradies/{id}/rating-summary", h.getTradieRatingSummary)
}

func (h *Handler) createReview(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.requireRole(w, r, "customer")
	if !ok {
		return
	}

	var payload dto.CreateReviewRequest
	if err := decodeJSON(r, &payload); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload", []response.ErrorItem{{
			Code:    "INVALID_PAYLOAD",
			Message: err.Error(),
		}})
		return
	}

	created, err := h.service.CreateReview(r.Context(), actor.UserID, payload)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusCreated, "review submitted", created)
}

func (h *Handler) getMyReviewForJob(w http.ResponseWriter, r *http.Request) {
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

	review, err := h.service.GetMyReviewForJob(r.Context(), actor.UserID, jobID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", review)
}

func (h *Handler) listTradieReviews(w http.ResponseWriter, r *http.Request) {
	tradieID := r.PathValue("id")
	if tradieID == "" {
		response.Error(w, http.StatusBadRequest, "invalid tradie id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "id is required",
		}})
		return
	}

	page := parsePositiveInt(r.URL.Query().Get("page"), 1)
	pageSize := parsePositiveInt(r.URL.Query().Get("pageSize"), 20)

	result, err := h.service.ListTradieReviews(r.Context(), tradieID, page, pageSize)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) getTradieRatingSummary(w http.ResponseWriter, r *http.Request) {
	tradieID := r.PathValue("id")
	if tradieID == "" {
		response.Error(w, http.StatusBadRequest, "invalid tradie id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "id is required",
		}})
		return
	}

	summary, err := h.service.GetTradieRatingSummary(r.Context(), tradieID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", summary)
}

func (h *Handler) listAdminReviews(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireRole(w, r, "admin"); !ok {
		return
	}

	status := r.URL.Query().Get("status")
	page := parsePositiveInt(r.URL.Query().Get("page"), 1)
	pageSize := parsePositiveInt(r.URL.Query().Get("pageSize"), 20)

	result, err := h.service.ListAdminReviews(r.Context(), status, page, pageSize)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) hideReview(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireRole(w, r, "admin"); !ok {
		return
	}

	reviewID := r.PathValue("id")
	if reviewID == "" {
		response.Error(w, http.StatusBadRequest, "invalid review id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "id is required",
		}})
		return
	}

	updated, err := h.service.HideReview(r.Context(), reviewID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "review hidden", updated)
}

func (h *Handler) publishReview(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireRole(w, r, "admin"); !ok {
		return
	}

	reviewID := r.PathValue("id")
	if reviewID == "" {
		response.Error(w, http.StatusBadRequest, "invalid review id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "id is required",
		}})
		return
	}

	updated, err := h.service.PublishReview(r.Context(), reviewID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "review published", updated)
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
	case errors.Is(err, service.ErrCustomerProfileNotFound):
		response.Error(w, http.StatusNotFound, "customer profile not found", []response.ErrorItem{{
			Code:    "CUSTOMER_PROFILE_NOT_FOUND",
			Message: "create your customer profile first",
		}})
	case errors.Is(err, service.ErrJobNotFound):
		response.Error(w, http.StatusNotFound, "job not found", []response.ErrorItem{{
			Code:    "JOB_NOT_FOUND",
			Message: "requested job does not exist",
		}})
	case errors.Is(err, service.ErrTradieNotFound):
		response.Error(w, http.StatusNotFound, "tradie not found", []response.ErrorItem{{
			Code:    "TRADIE_NOT_FOUND",
			Message: "requested tradie does not exist",
		}})
	case errors.Is(err, service.ErrReviewNotFound):
		response.Error(w, http.StatusNotFound, "review not found", []response.ErrorItem{{
			Code:    "REVIEW_NOT_FOUND",
			Message: "requested review does not exist",
		}})
	case errors.Is(err, service.ErrReviewAlreadyExists):
		response.Error(w, http.StatusConflict, "review already exists", []response.ErrorItem{{
			Code:    "REVIEW_ALREADY_EXISTS",
			Message: "a review already exists for this completed engagement",
		}})
	case errors.Is(err, service.ErrJobNotCompleted):
		response.Error(w, http.StatusConflict, "job not completed", []response.ErrorItem{{
			Code:    "JOB_NOT_COMPLETED",
			Message: "reviews are allowed only for completed jobs",
		}})
	case errors.Is(err, service.ErrReviewNotEligible):
		response.Error(w, http.StatusConflict, "review not eligible", []response.ErrorItem{{
			Code:    "REVIEW_NOT_ELIGIBLE",
			Message: "this job is not eligible for review submission",
		}})
	default:
		h.logger.Error("reviews_handler_error", "error", err)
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
