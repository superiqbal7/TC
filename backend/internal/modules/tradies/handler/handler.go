package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"tradieconnect/backend/internal/common/response"
	authmiddleware "tradieconnect/backend/internal/modules/auth/middleware"
	"tradieconnect/backend/internal/modules/tradies/dto"
	"tradieconnect/backend/internal/modules/tradies/service"
)

// Service defines tradie onboarding use-cases required by handlers.
type Service interface {
	CreateProfile(ctx context.Context, userID int64, input dto.UpsertProfileRequest) (dto.TradieProfileResponse, error)
	UpdateProfile(ctx context.Context, userID int64, input dto.UpsertProfileRequest) (dto.TradieProfileResponse, error)
	GetMyProfile(ctx context.Context, userID int64) (dto.TradieProfileResponse, error)
	GetByID(ctx context.Context, profileID string) (dto.TradieProfileResponse, error)
	List(ctx context.Context, query dto.ListTradiesQuery) (dto.ListTradiesResponse, error)
}

// Handler binds tradie module use-cases to HTTP routes.
type Handler struct {
	service Service
	logger  *slog.Logger
}

func New(service Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) RegisterRoutes(apiV1 *http.ServeMux, authMW *authmiddleware.Manager) {
	apiV1.Handle("POST /tradies/profile", authMW.RequireRole("tradie")(http.HandlerFunc(h.createProfile)))
	apiV1.Handle("PUT /tradies/profile", authMW.RequireRole("tradie")(http.HandlerFunc(h.updateProfile)))
	apiV1.Handle("GET /tradies/profile", authMW.RequireRole("tradie")(http.HandlerFunc(h.getMyProfile)))

	apiV1.HandleFunc("GET /tradies", h.listTradies)
	apiV1.HandleFunc("GET /tradies/{id}", h.getTradieByID)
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

	response.Success(w, http.StatusCreated, "tradie profile created", created)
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

	response.Success(w, http.StatusOK, "tradie profile updated", updated)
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

func (h *Handler) listTradies(w http.ResponseWriter, r *http.Request) {
	query, err := parseListTradiesQuery(r.URL.Query())
	if err != nil {
		response.Error(w, http.StatusBadRequest, "validation failed", []response.ErrorItem{{
			Code:    "VALIDATION_ERROR",
			Message: err.Error(),
		}})
		return
	}

	result, err := h.service.List(r.Context(), query)
	if err != nil {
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

		h.logger.Error("list_tradies_failed", "error", err)
		response.Error(w, http.StatusInternalServerError, "something went wrong", []response.ErrorItem{{
			Code:    "INTERNAL_SERVER_ERROR",
			Message: "An unexpected error occurred.",
		}})
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) getTradieByID(w http.ResponseWriter, r *http.Request) {
	profileID := r.PathValue("id")
	if profileID == "" {
		response.Error(w, http.StatusBadRequest, "invalid tradie id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "id is required",
		}})
		return
	}

	profile, err := h.service.GetByID(r.Context(), profileID)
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
	case errors.Is(err, service.ErrTradieProfileNotFound):
		response.Error(w, http.StatusNotFound, "tradie profile not found", []response.ErrorItem{{
			Code:    "TRADIE_PROFILE_NOT_FOUND",
			Message: "requested tradie profile does not exist",
		}})
	case errors.Is(err, service.ErrTradieProfileConflict):
		response.Error(w, http.StatusConflict, "tradie profile conflict", []response.ErrorItem{{
			Code:    "TRADIE_PROFILE_CONFLICT",
			Message: "tradie profile already exists for this user",
		}})
	default:
		h.logger.Error("tradies_handler_error", "error", err)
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

func parseListTradiesQuery(values url.Values) (dto.ListTradiesQuery, error) {
	pageSizeRaw := firstNonEmpty(values.Get("page_size"), values.Get("pageSize"), values.Get("limit"))
	query := dto.ListTradiesQuery{
		Page:     parsePositiveInt(values.Get("page"), 1),
		PageSize: parsePositiveInt(pageSizeRaw, 20),
		Category: values.Get("category"),
		Suburb:   values.Get("suburb"),
		Postcode: values.Get("postcode"),
		Search:   values.Get("search"),
		Sort:     values.Get("sort"),
	}

	if values.Has("verified") {
		verified, err := strconv.ParseBool(strings.TrimSpace(values.Get("verified")))
		if err != nil {
			return dto.ListTradiesQuery{}, errors.New("verified must be true or false")
		}
		query.Verified = &verified
	}

	if values.Has("featured") {
		featured, err := strconv.ParseBool(strings.TrimSpace(values.Get("featured")))
		if err != nil {
			return dto.ListTradiesQuery{}, errors.New("featured must be true or false")
		}
		query.Featured = &featured
	}

	if values.Has("min_rating") {
		minRating, err := strconv.ParseFloat(strings.TrimSpace(values.Get("min_rating")), 64)
		if err != nil {
			return dto.ListTradiesQuery{}, errors.New("min_rating must be a number")
		}
		query.MinRating = &minRating
	}

	return query, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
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
