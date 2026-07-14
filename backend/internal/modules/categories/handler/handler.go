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
	"tradieconnect/backend/internal/modules/categories/dto"
	"tradieconnect/backend/internal/modules/categories/service"
)

// CategoryService defines category use-cases required by HTTP handlers.
type CategoryService interface {
	List(ctx context.Context, page, pageSize int) (dto.ListCategoriesResponse, error)
	GetByID(ctx context.Context, id int64) (dto.CategoryResponse, error)
	Create(ctx context.Context, input dto.CreateCategoryRequest) (dto.CategoryResponse, error)
	Update(ctx context.Context, id int64, input dto.UpdateCategoryRequest) (dto.CategoryResponse, error)
	Delete(ctx context.Context, id int64) error
}

// Handler wires category HTTP endpoints.
type Handler struct {
	service CategoryService
	logger  *slog.Logger
}

func New(service CategoryService, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) RegisterRoutes(apiV1 *http.ServeMux, authMW *authmiddleware.Manager) {
	apiV1.HandleFunc("GET /categories", h.listCategories)
	apiV1.HandleFunc("GET /categories/{id}", h.getCategoryByID)

	// Admin category routes are registered via the admin module so governance actions
	// can be audit logged in one place.
	_ = authMW
}

func (h *Handler) listCategories(w http.ResponseWriter, r *http.Request) {
	page := parsePositiveInt(r.URL.Query().Get("page"), 1)
	pageSize := parsePositiveInt(r.URL.Query().Get("pageSize"), 20)

	result, err := h.service.List(r.Context(), page, pageSize)
	if err != nil {
		h.logger.Error("list_categories_failed", "error", err)
		response.Error(w, http.StatusInternalServerError, "something went wrong", []response.ErrorItem{{
			Code:    "INTERNAL_SERVER_ERROR",
			Message: "An unexpected error occurred.",
		}})
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) getCategoryByID(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r.PathValue("id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid category id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "id must be a positive integer",
		}})
		return
	}

	result, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) createCategory(w http.ResponseWriter, r *http.Request) {
	var payload dto.CreateCategoryRequest
	if err := decodeJSON(r, &payload); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload", []response.ErrorItem{{
			Code:    "INVALID_PAYLOAD",
			Message: err.Error(),
		}})
		return
	}

	result, err := h.service.Create(r.Context(), payload)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusCreated, "category created", result)
}

func (h *Handler) updateCategory(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r.PathValue("id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid category id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "id must be a positive integer",
		}})
		return
	}

	var payload dto.UpdateCategoryRequest
	if err := decodeJSON(r, &payload); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload", []response.ErrorItem{{
			Code:    "INVALID_PAYLOAD",
			Message: err.Error(),
		}})
		return
	}

	result, err := h.service.Update(r.Context(), id, payload)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "category updated", result)
}

func (h *Handler) deleteCategory(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r.PathValue("id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid category id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "id must be a positive integer",
		}})
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "category deleted", map[string]interface{}{"id": id})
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
			Message: "requested category does not exist",
		}})
	case errors.Is(err, service.ErrCategoryConflict):
		response.Error(w, http.StatusConflict, "category already exists", []response.ErrorItem{{
			Code:    "CATEGORY_CONFLICT",
			Message: "category name or slug must be unique",
		}})
	default:
		h.logger.Error("categories_handler_error", "error", err)
		response.Error(w, http.StatusInternalServerError, "something went wrong", []response.ErrorItem{{
			Code:    "INTERNAL_SERVER_ERROR",
			Message: "An unexpected error occurred.",
		}})
	}
}

func parsePathID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid id")
	}
	return id, nil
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
