package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"tradieconnect/backend/internal/common/response"
	"tradieconnect/backend/internal/modules/availability/dto"
	"tradieconnect/backend/internal/modules/availability/model"
	"tradieconnect/backend/internal/modules/availability/service"
)

// Service defines availability use-cases required by handlers.
type Service interface {
	ListCategories(ctx context.Context, filter model.Filter) (dto.CategoryAvailabilityResponse, error)
	ListSuburbs(ctx context.Context, filter model.Filter) (dto.SuburbAvailabilityResponse, error)
	GetSnapshot(ctx context.Context, category string, suburb string, postcode string) (dto.AvailabilitySnapshotResponse, error)
}

// Handler binds availability endpoints to HTTP transport.
type Handler struct {
	service Service
	logger  *slog.Logger
}

func New(service Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) RegisterRoutes(apiV1 *http.ServeMux) {
	apiV1.HandleFunc("GET /availability/categories", h.listCategories)
	apiV1.HandleFunc("GET /availability/suburbs", h.listSuburbs)
	apiV1.HandleFunc("GET /availability", h.getSnapshot)
}

func (h *Handler) listCategories(w http.ResponseWriter, r *http.Request) {
	filter := model.Filter{
		Suburb:   strings.TrimSpace(r.URL.Query().Get("suburb")),
		Postcode: strings.TrimSpace(r.URL.Query().Get("postcode")),
		Limit:    parsePositiveInt(r.URL.Query().Get("limit"), 12),
	}

	result, err := h.service.ListCategories(r.Context(), filter)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) listSuburbs(w http.ResponseWriter, r *http.Request) {
	filter := model.Filter{
		Category: strings.TrimSpace(r.URL.Query().Get("category")),
		Limit:    parsePositiveInt(r.URL.Query().Get("limit"), 20),
	}

	result, err := h.service.ListSuburbs(r.Context(), filter)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) getSnapshot(w http.ResponseWriter, r *http.Request) {
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	suburb := strings.TrimSpace(r.URL.Query().Get("suburb"))
	postcode := strings.TrimSpace(r.URL.Query().Get("postcode"))

	result, err := h.service.GetSnapshot(r.Context(), category, suburb, postcode)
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
	case errors.Is(err, service.ErrCategoryNotFound):
		response.Error(w, http.StatusNotFound, "category not found", []response.ErrorItem{{
			Code:    "CATEGORY_NOT_FOUND",
			Message: "category does not exist",
		}})
	default:
		h.logger.Error("availability_handler_error", "error", err)
		response.Error(w, http.StatusInternalServerError, "something went wrong", []response.ErrorItem{{
			Code:    "INTERNAL_SERVER_ERROR",
			Message: "An unexpected error occurred.",
		}})
	}
}

func parsePositiveInt(raw string, fallback int) int {
	value := strings.TrimSpace(raw)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}
