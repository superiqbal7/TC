package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"tradieconnect/backend/internal/common/response"
	authmiddleware "tradieconnect/backend/internal/modules/auth/middleware"
	"tradieconnect/backend/internal/modules/maintenance/dto"
	"tradieconnect/backend/internal/modules/maintenance/service"
)

// Service defines maintenance planner use-cases required by handlers.
type Service interface {
	CreateProperty(ctx context.Context, userID int64, input dto.CreatePropertyRequest) (dto.PropertyResponse, error)
	ListProperties(ctx context.Context, userID int64) (dto.PropertyListResponse, error)
	GetProperty(ctx context.Context, userID int64, propertyID string) (dto.PropertyResponse, error)
	GeneratePlan(ctx context.Context, userID int64, propertyID string) (dto.GenerateMaintenancePlanResponse, error)
	ListTasks(ctx context.Context, userID int64, propertyID string) (dto.MaintenanceTaskListResponse, error)
	CompleteTask(ctx context.Context, userID int64, taskID string, completedAt *time.Time) (dto.CompleteMaintenanceTaskResponse, error)
}

// Handler binds maintenance endpoints to HTTP transport.
type Handler struct {
	service Service
	logger  *slog.Logger
}

func New(service Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) RegisterRoutes(apiV1 *http.ServeMux, authMW *authmiddleware.Manager) {
	apiV1.Handle("POST /properties", authMW.RequireRole("customer")(http.HandlerFunc(h.createProperty)))
	apiV1.Handle("GET /properties", authMW.RequireRole("customer")(http.HandlerFunc(h.listProperties)))
	apiV1.Handle("GET /properties/{id}", authMW.RequireRole("customer")(http.HandlerFunc(h.getProperty)))
	apiV1.Handle("POST /properties/{id}/generate-maintenance-plan", authMW.RequireRole("customer")(http.HandlerFunc(h.generatePlan)))
	apiV1.Handle("GET /properties/{id}/maintenance-tasks", authMW.RequireRole("customer")(http.HandlerFunc(h.listTasks)))
	apiV1.Handle("POST /maintenance/{taskId}/complete", authMW.RequireRole("customer")(http.HandlerFunc(h.completeTask)))
}

func (h *Handler) createProperty(w http.ResponseWriter, r *http.Request) {
	actor, ok := authmiddleware.ActorFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
			Code:    "UNAUTHORIZED",
			Message: "missing auth context",
		}})
		return
	}

	var payload dto.CreatePropertyRequest
	if err := decodeJSON(r, &payload); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload", []response.ErrorItem{{
			Code:    "INVALID_PAYLOAD",
			Message: err.Error(),
		}})
		return
	}

	created, err := h.service.CreateProperty(r.Context(), actor.UserID, payload)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusCreated, "property profile created", created)
}

func (h *Handler) listProperties(w http.ResponseWriter, r *http.Request) {
	actor, ok := authmiddleware.ActorFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
			Code:    "UNAUTHORIZED",
			Message: "missing auth context",
		}})
		return
	}

	result, err := h.service.ListProperties(r.Context(), actor.UserID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) getProperty(w http.ResponseWriter, r *http.Request) {
	actor, ok := authmiddleware.ActorFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
			Code:    "UNAUTHORIZED",
			Message: "missing auth context",
		}})
		return
	}

	propertyID := strings.TrimSpace(r.PathValue("id"))
	result, err := h.service.GetProperty(r.Context(), actor.UserID, propertyID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) generatePlan(w http.ResponseWriter, r *http.Request) {
	actor, ok := authmiddleware.ActorFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
			Code:    "UNAUTHORIZED",
			Message: "missing auth context",
		}})
		return
	}

	propertyID := strings.TrimSpace(r.PathValue("id"))
	result, err := h.service.GeneratePlan(r.Context(), actor.UserID, propertyID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "maintenance plan generated", result)
}

func (h *Handler) listTasks(w http.ResponseWriter, r *http.Request) {
	actor, ok := authmiddleware.ActorFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
			Code:    "UNAUTHORIZED",
			Message: "missing auth context",
		}})
		return
	}

	propertyID := strings.TrimSpace(r.PathValue("id"))
	result, err := h.service.ListTasks(r.Context(), actor.UserID, propertyID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) completeTask(w http.ResponseWriter, r *http.Request) {
	actor, ok := authmiddleware.ActorFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
			Code:    "UNAUTHORIZED",
			Message: "missing auth context",
		}})
		return
	}

	var payload dto.CompleteMaintenanceTaskRequest
	if err := decodeJSONAllowEmpty(r, &payload); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload", []response.ErrorItem{{
			Code:    "INVALID_PAYLOAD",
			Message: err.Error(),
		}})
		return
	}

	var completedAt *time.Time
	if strings.TrimSpace(payload.CompletedAt) != "" {
		parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(payload.CompletedAt))
		if err != nil {
			response.Error(w, http.StatusBadRequest, "validation failed", []response.ErrorItem{{
				Field:   "completed_at",
				Code:    "VALIDATION_ERROR",
				Message: "completed_at must be RFC3339 timestamp",
			}})
			return
		}
		value := parsed.UTC()
		completedAt = &value
	}

	taskID := strings.TrimSpace(r.PathValue("taskId"))
	result, err := h.service.CompleteTask(r.Context(), actor.UserID, taskID, completedAt)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "maintenance task completed", result)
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
	case errors.Is(err, service.ErrPlannerDisabled):
		response.Error(w, http.StatusForbidden, "maintenance planner disabled", []response.ErrorItem{{
			Code:    "FEATURE_DISABLED",
			Message: "maintenance planner is disabled by admin",
		}})
	case errors.Is(err, service.ErrPropertyNotFound):
		response.Error(w, http.StatusNotFound, "property profile not found", []response.ErrorItem{{
			Code:    "PROPERTY_NOT_FOUND",
			Message: "property profile does not exist",
		}})
	case errors.Is(err, service.ErrTaskNotFound):
		response.Error(w, http.StatusNotFound, "maintenance task not found", []response.ErrorItem{{
			Code:    "TASK_NOT_FOUND",
			Message: "maintenance task does not exist",
		}})
	default:
		h.logger.Error("maintenance_handler_error", "error", err)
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

func decodeJSONAllowEmpty(r *http.Request, dst interface{}) error {
	defer r.Body.Close()
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(body))) == 0 {
		return nil
	}

	if err := json.Unmarshal(body, dst); err != nil {
		return err
	}
	return nil
}
