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
	"tradieconnect/backend/internal/modules/auth/dto"
	authmiddleware "tradieconnect/backend/internal/modules/auth/middleware"
	"tradieconnect/backend/internal/modules/auth/service"
)

// AuthService defines use-cases required by auth handlers.
type AuthService interface {
	Register(ctx context.Context, input dto.RegisterRequest) (dto.AuthResponse, error)
	Login(ctx context.Context, input dto.LoginRequest) (dto.AuthResponse, error)
	Me(ctx context.Context, userID int64) (dto.MeResponse, error)
}

// Handler binds auth routes to HTTP transport.
type Handler struct {
	service AuthService
	logger  *slog.Logger
}

func New(service AuthService, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux, authMW *authmiddleware.Manager) {
	mux.HandleFunc("POST /auth/register", h.register)
	mux.HandleFunc("POST /auth/login", h.login)
	mux.Handle("GET /auth/me", authMW.RequireAuth(http.HandlerFunc(h.me)))
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var payload dto.RegisterRequest
	if err := decodeJSON(r, &payload); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload", []response.ErrorItem{{
			Code:    "INVALID_PAYLOAD",
			Message: err.Error(),
		}})
		return
	}

	result, err := h.service.Register(r.Context(), payload)
	if err != nil {
		h.logger.Warn("auth_register_failed", "email", maskedEmail(payload.Email), "error", err)
		h.writeAuthError(w, err)
		return
	}

	h.logger.Info("auth_register_success", "user_id", result.User.ID, "role", result.User.Role)
	response.Success(w, http.StatusCreated, "registration successful", result)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var payload dto.LoginRequest
	if err := decodeJSON(r, &payload); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload", []response.ErrorItem{{
			Code:    "INVALID_PAYLOAD",
			Message: err.Error(),
		}})
		return
	}

	result, err := h.service.Login(r.Context(), payload)
	if err != nil {
		h.logger.Warn("auth_login_failed", "email", maskedEmail(payload.Email), "error", err)
		h.writeAuthError(w, err)
		return
	}

	h.logger.Info("auth_login_success", "user_id", result.User.ID, "role", result.User.Role)
	response.Success(w, http.StatusOK, "login successful", result)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	actor, ok := authmiddleware.ActorFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
			Code:    "UNAUTHORIZED",
			Message: "missing auth context",
		}})
		return
	}

	result, err := h.service.Me(r.Context(), actor.UserID)
	if err != nil {
		h.writeAuthError(w, err)
		return
	}

	h.logger.Debug("auth_me_success", "user_id", actor.UserID, "role", actor.Role)
	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) writeAuthError(w http.ResponseWriter, err error) {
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
	case errors.Is(err, service.ErrInvalidCredentials):
		response.Error(w, http.StatusUnauthorized, "invalid credentials", []response.ErrorItem{{
			Code:    "INVALID_CREDENTIALS",
			Message: "email or password is incorrect",
		}})
	case errors.Is(err, service.ErrUserNotFound):
		response.Error(w, http.StatusNotFound, "user not found", []response.ErrorItem{{
			Code:    "USER_NOT_FOUND",
			Message: "user account does not exist",
		}})
	default:
		h.logger.Error("auth_handler_error", "error", err)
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

func maskedEmail(email string) string {
	trimmed := strings.TrimSpace(strings.ToLower(email))
	if trimmed == "" {
		return ""
	}

	local, domain, ok := strings.Cut(trimmed, "@")
	if !ok || local == "" || domain == "" {
		return "***"
	}

	return local[:1] + "***@" + domain
}
