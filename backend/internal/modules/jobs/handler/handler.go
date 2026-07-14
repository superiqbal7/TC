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
	"tradieconnect/backend/internal/modules/jobs/dto"
	"tradieconnect/backend/internal/modules/jobs/service"
)

// Service defines job posting use-cases required by handlers.
type Service interface {
	CreateJob(ctx context.Context, userID int64, input dto.CreateJobRequest) (dto.JobResponse, error)
	ListJobs(ctx context.Context, userID int64, page, pageSize int) (dto.ListJobsResponse, error)
	GetJobByID(ctx context.Context, userID int64, jobID string) (dto.JobResponse, error)
	UpdateJob(ctx context.Context, userID int64, jobID string, input dto.UpdateJobRequest) (dto.JobResponse, error)
}

// Handler binds job posting routes to HTTP transport.
type Handler struct {
	service Service
	logger  *slog.Logger
}

func New(service Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) RegisterRoutes(apiV1 *http.ServeMux, authMW *authmiddleware.Manager) {
	apiV1.Handle("POST /jobs", authMW.RequireRole("customer")(http.HandlerFunc(h.createJob)))
	apiV1.Handle("GET /jobs", authMW.RequireRole("customer")(http.HandlerFunc(h.listJobs)))
	apiV1.Handle("GET /jobs/{id}", authMW.RequireRole("customer")(http.HandlerFunc(h.getJobByID)))
	apiV1.Handle("PUT /jobs/{id}", authMW.RequireRole("customer")(http.HandlerFunc(h.updateJob)))
}

func (h *Handler) createJob(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.requireCustomerActor(w, r)
	if !ok {
		return
	}

	var payload dto.CreateJobRequest
	if err := decodeJSON(r, &payload); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload", []response.ErrorItem{{
			Code:    "INVALID_PAYLOAD",
			Message: err.Error(),
		}})
		return
	}

	created, err := h.service.CreateJob(r.Context(), actor.UserID, payload)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusCreated, "job created", created)
}

func (h *Handler) listJobs(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.requireCustomerActor(w, r)
	if !ok {
		return
	}

	page := parsePositiveInt(r.URL.Query().Get("page"), 1)
	pageSize := parsePositiveInt(r.URL.Query().Get("pageSize"), 20)

	result, err := h.service.ListJobs(r.Context(), actor.UserID, page, pageSize)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) getJobByID(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.requireCustomerActor(w, r)
	if !ok {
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

	job, err := h.service.GetJobByID(r.Context(), actor.UserID, jobID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", job)
}

func (h *Handler) updateJob(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.requireCustomerActor(w, r)
	if !ok {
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

	var payload dto.UpdateJobRequest
	if err := decodeJSON(r, &payload); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload", []response.ErrorItem{{
			Code:    "INVALID_PAYLOAD",
			Message: err.Error(),
		}})
		return
	}

	updated, err := h.service.UpdateJob(r.Context(), actor.UserID, jobID, payload)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "job updated", updated)
}

func (h *Handler) requireCustomerActor(w http.ResponseWriter, r *http.Request) (authmiddleware.Context, bool) {
	actor, ok := authmiddleware.ActorFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
			Code:    "UNAUTHORIZED",
			Message: "missing auth context",
		}})
		return authmiddleware.Context{}, false
	}

	if actor.Role != "customer" {
		response.Error(w, http.StatusForbidden, "forbidden", []response.ErrorItem{{
			Code:    "FORBIDDEN",
			Message: "customer access is required",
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
			Message: "create your customer profile before posting jobs",
		}})
	case errors.Is(err, service.ErrJobNotFound):
		response.Error(w, http.StatusNotFound, "job not found", []response.ErrorItem{{
			Code:    "JOB_NOT_FOUND",
			Message: "requested job does not exist",
		}})
	case errors.Is(err, service.ErrJobNotEditable):
		response.Error(w, http.StatusConflict, "job not editable", []response.ErrorItem{{
			Code:    "JOB_NOT_EDITABLE",
			Message: "only open jobs can be edited",
		}})
	default:
		h.logger.Error("jobs_handler_error", "error", err)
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
