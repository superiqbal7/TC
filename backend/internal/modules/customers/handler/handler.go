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
	"tradieconnect/backend/internal/modules/customers/dto"
	"tradieconnect/backend/internal/modules/customers/service"
)

// Service defines customer profile use-cases required by handlers.
type Service interface {
	CreateProfile(ctx context.Context, userID int64, input dto.UpsertProfileRequest) (dto.CustomerProfileResponse, error)
	UpdateProfile(ctx context.Context, userID int64, input dto.UpsertProfileRequest) (dto.CustomerProfileResponse, error)
	GetMyProfile(ctx context.Context, userID int64) (dto.CustomerProfileResponse, error)
}

// Handler binds customer profile use-cases to HTTP routes.
type Handler struct {
	service Service
	logger  *slog.Logger
}

func New(service Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) RegisterRoutes(apiV1 *http.ServeMux, authMW *authmiddleware.Manager) {
	apiV1.Handle("POST /customers/profile", authMW.RequireRole("customer")(http.HandlerFunc(h.createProfile)))
	apiV1.Handle("PUT /customers/profile", authMW.RequireRole("customer")(http.HandlerFunc(h.updateProfile)))
	apiV1.Handle("GET /customers/profile", authMW.RequireRole("customer")(http.HandlerFunc(h.getMyProfile)))
}

func (h *Handler) createProfile(w http.ResponseWriter, r *http.Request) {
	actor, ok := authmiddleware.ActorFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
			Code:    "UNAUTHORIZED",
			Message: "missing auth context",
		}})
		return
	}

	var payload dto.UpsertProfileRequest
	if err := decodeJSON(r, &payload); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload", []response.ErrorItem{{
			Code:    "INVALID_PAYLOAD",
			Message: err.Error(),
		}})
		return
	}

	created, err := h.service.CreateProfile(r.Context(), actor.UserID, payload)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusCreated, "customer profile created", created)
}

func (h *Handler) updateProfile(w http.ResponseWriter, r *http.Request) {
	actor, ok := authmiddleware.ActorFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
			Code:    "UNAUTHORIZED",
			Message: "missing auth context",
		}})
		return
	}

	var payload dto.UpsertProfileRequest
	if err := decodeJSON(r, &payload); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload", []response.ErrorItem{{
			Code:    "INVALID_PAYLOAD",
			Message: err.Error(),
		}})
		return
	}

	updated, err := h.service.UpdateProfile(r.Context(), actor.UserID, payload)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "customer profile updated", updated)
}

func (h *Handler) getMyProfile(w http.ResponseWriter, r *http.Request) {
	actor, ok := authmiddleware.ActorFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
			Code:    "UNAUTHORIZED",
			Message: "missing auth context",
		}})
		return
	}

	profile, err := h.service.GetMyProfile(r.Context(), actor.UserID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", profile)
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
			Message: "customer profile does not exist",
		}})
	case errors.Is(err, service.ErrCustomerProfileConflict):
		response.Error(w, http.StatusConflict, "customer profile conflict", []response.ErrorItem{{
			Code:    "CUSTOMER_PROFILE_CONFLICT",
			Message: "customer profile already exists for this user",
		}})
	default:
		h.logger.Error("customers_handler_error", "error", err)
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
