package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"tradieconnect/backend/internal/common/response"
	authmiddleware "tradieconnect/backend/internal/modules/auth/middleware"
	"tradieconnect/backend/internal/modules/featureflags/dto"
	"tradieconnect/backend/internal/modules/featureflags/service"
)

// FeatureFlagService defines feature-flag use-cases required by HTTP handlers.
type FeatureFlagService interface {
	List(ctx context.Context) (dto.ListFeatureFlagsResponse, error)
	UpdateByKey(ctx context.Context, adminUserID int64, key string, input dto.UpdateFeatureFlagRequest) (dto.FeatureFlagResponse, error)
	IsEnabled(ctx context.Context, key string) (bool, error)
}

// Handler wires feature-flag routes.
type Handler struct {
	service FeatureFlagService
	logger  *slog.Logger
}

func New(service FeatureFlagService, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) RegisterRoutes(apiV1 *http.ServeMux, authMW *authmiddleware.Manager) {
	apiV1.HandleFunc("GET /feature-flags", h.listPublic)

	apiV1.Handle("GET /admin/feature-flags", authMW.RequireRole("admin")(http.HandlerFunc(h.listAdmin)))
	apiV1.Handle("PUT /admin/feature-flags/{key}", authMW.RequireRole("admin")(http.HandlerFunc(h.updateFlag)))
}

func (h *Handler) listPublic(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.List(r.Context())
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) listAdmin(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAdminActor(w, r); !ok {
		return
	}

	result, err := h.service.List(r.Context())
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) updateFlag(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.requireAdminActor(w, r)
	if !ok {
		return
	}

	key := strings.TrimSpace(r.PathValue("key"))
	if key == "" {
		response.Error(w, http.StatusBadRequest, "invalid feature flag key", []response.ErrorItem{{
			Field:   "key",
			Code:    "VALIDATION_ERROR",
			Message: "feature flag key is required",
		}})
		return
	}

	var payload dto.UpdateFeatureFlagRequest
	if err := decodeJSON(r, &payload); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload", []response.ErrorItem{{
			Code:    "INVALID_PAYLOAD",
			Message: err.Error(),
		}})
		return
	}

	result, err := h.service.UpdateByKey(r.Context(), actor.UserID, key, payload)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	h.logger.Info(
		"admin_action",
		"admin_user_id", actor.UserID,
		"action", "feature_flag.update",
		"target_id", result.Key,
		"is_enabled", result.IsEnabled,
	)
	response.Success(w, http.StatusOK, "feature flag updated", result)
}

func (h *Handler) requireAdminActor(w http.ResponseWriter, r *http.Request) (authmiddleware.Context, bool) {
	actor, ok := authmiddleware.ActorFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
			Code:    "UNAUTHORIZED",
			Message: "missing auth context",
		}})
		return authmiddleware.Context{}, false
	}

	if actor.Role != "admin" {
		response.Error(w, http.StatusForbidden, "forbidden", []response.ErrorItem{{
			Code:    "FORBIDDEN",
			Message: "admin access is required",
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
	case errors.Is(err, service.ErrFeatureFlagNotFound):
		response.Error(w, http.StatusNotFound, "feature flag not found", []response.ErrorItem{{
			Code:    "FEATURE_FLAG_NOT_FOUND",
			Message: "requested feature flag does not exist",
		}})
	default:
		h.logger.Error("feature_flags_handler_error", "error", err)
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
