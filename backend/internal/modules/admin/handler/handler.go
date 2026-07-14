package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"tradieconnect/backend/internal/common/response"
	admindto "tradieconnect/backend/internal/modules/admin/dto"
	adminservice "tradieconnect/backend/internal/modules/admin/service"
	authmiddleware "tradieconnect/backend/internal/modules/auth/middleware"
	categoriesdto "tradieconnect/backend/internal/modules/categories/dto"
	categoriesservice "tradieconnect/backend/internal/modules/categories/service"
	reviewsdto "tradieconnect/backend/internal/modules/reviews/dto"
	reviewsservice "tradieconnect/backend/internal/modules/reviews/service"
)

// Service defines admin governance use-cases required by handlers.
type Service interface {
	GetDashboardSummary(ctx context.Context) (admindto.DashboardSummaryResponse, error)
	ListUsers(ctx context.Context, role string, page, pageSize int) (admindto.ListUsersResponse, error)
	GetUserByID(ctx context.Context, userID int64) (admindto.AdminUserResponse, error)
	ListTradies(ctx context.Context, page, pageSize int) (admindto.ListTradiesResponse, error)
	VerifyTradie(ctx context.Context, adminUserID int64, tradieID string) (admindto.AdminTradieResponse, error)
	RejectTradie(ctx context.Context, adminUserID int64, tradieID string) (admindto.AdminTradieResponse, error)
	FeatureTradie(ctx context.Context, adminUserID int64, tradieID string) (admindto.AdminTradieResponse, error)
	UnfeatureTradie(ctx context.Context, adminUserID int64, tradieID string) (admindto.AdminTradieResponse, error)
	ListJobs(ctx context.Context, page, pageSize int) (admindto.ListJobsResponse, error)
	GetJobByID(ctx context.Context, jobID string) (admindto.AdminJobResponse, error)
	ListReviews(ctx context.Context, status string, page, pageSize int) (reviewsdto.AdminListReviewsResponse, error)
	HideReview(ctx context.Context, adminUserID int64, reviewID string) (reviewsdto.ReviewResponse, error)
	PublishReview(ctx context.Context, adminUserID int64, reviewID string) (reviewsdto.ReviewResponse, error)
	ListCategories(ctx context.Context, page, pageSize int) (admindto.CategoryListResponse, error)
	CreateCategory(ctx context.Context, adminUserID int64, input categoriesdto.CreateCategoryRequest) (categoriesdto.CategoryResponse, error)
	UpdateCategory(ctx context.Context, adminUserID int64, categoryID int64, input categoriesdto.UpdateCategoryRequest) (categoriesdto.CategoryResponse, error)
	DeleteCategory(ctx context.Context, adminUserID int64, categoryID int64) error
}

// Handler binds admin governance routes to HTTP transport.
type Handler struct {
	service Service
	logger  *slog.Logger
}

func New(service Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) RegisterRoutes(apiV1 *http.ServeMux, authMW *authmiddleware.Manager) {
	apiV1.Handle("GET /admin/dashboard/summary", authMW.RequireRole("admin")(http.HandlerFunc(h.getDashboardSummary)))

	apiV1.Handle("GET /admin/users", authMW.RequireRole("admin")(http.HandlerFunc(h.listUsers)))
	apiV1.Handle("GET /admin/users/{id}", authMW.RequireRole("admin")(http.HandlerFunc(h.getUserByID)))

	apiV1.Handle("GET /admin/tradies", authMW.RequireRole("admin")(http.HandlerFunc(h.listTradies)))
	apiV1.Handle("POST /admin/tradies/{id}/verify", authMW.RequireRole("admin")(http.HandlerFunc(h.verifyTradie)))
	apiV1.Handle("POST /admin/tradies/{id}/reject", authMW.RequireRole("admin")(http.HandlerFunc(h.rejectTradie)))
	apiV1.Handle("POST /admin/tradies/{id}/feature", authMW.RequireRole("admin")(http.HandlerFunc(h.featureTradie)))
	apiV1.Handle("POST /admin/tradies/{id}/unfeature", authMW.RequireRole("admin")(http.HandlerFunc(h.unfeatureTradie)))

	apiV1.Handle("GET /admin/jobs", authMW.RequireRole("admin")(http.HandlerFunc(h.listJobs)))
	apiV1.Handle("GET /admin/jobs/{id}", authMW.RequireRole("admin")(http.HandlerFunc(h.getJobByID)))

	apiV1.Handle("GET /admin/reviews", authMW.RequireRole("admin")(http.HandlerFunc(h.listReviews)))
	apiV1.Handle("POST /admin/reviews/{id}/hide", authMW.RequireRole("admin")(http.HandlerFunc(h.hideReview)))
	apiV1.Handle("POST /admin/reviews/{id}/publish", authMW.RequireRole("admin")(http.HandlerFunc(h.publishReview)))

	apiV1.Handle("GET /admin/categories", authMW.RequireRole("admin")(http.HandlerFunc(h.listCategories)))
	apiV1.Handle("POST /admin/categories", authMW.RequireRole("admin")(http.HandlerFunc(h.createCategory)))
	apiV1.Handle("PUT /admin/categories/{id}", authMW.RequireRole("admin")(http.HandlerFunc(h.updateCategory)))
	apiV1.Handle("DELETE /admin/categories/{id}", authMW.RequireRole("admin")(http.HandlerFunc(h.deleteCategory)))
}

func (h *Handler) getDashboardSummary(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAdminActor(w, r); !ok {
		return
	}

	result, err := h.service.GetDashboardSummary(r.Context())
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) listUsers(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAdminActor(w, r); !ok {
		return
	}

	role := r.URL.Query().Get("role")
	page := parsePositiveInt(r.URL.Query().Get("page"), 1)
	pageSize := parsePositiveInt(r.URL.Query().Get("pageSize"), 20)

	result, err := h.service.ListUsers(r.Context(), role, page, pageSize)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) getUserByID(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAdminActor(w, r); !ok {
		return
	}

	userID, err := parseInt64ID(r.PathValue("id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid user id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "id must be a positive integer",
		}})
		return
	}

	result, err := h.service.GetUserByID(r.Context(), userID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) listTradies(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAdminActor(w, r); !ok {
		return
	}

	page := parsePositiveInt(r.URL.Query().Get("page"), 1)
	pageSize := parsePositiveInt(r.URL.Query().Get("pageSize"), 20)

	result, err := h.service.ListTradies(r.Context(), page, pageSize)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) verifyTradie(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.requireAdminActor(w, r)
	if !ok {
		return
	}

	result, err := h.service.VerifyTradie(r.Context(), actor.UserID, r.PathValue("id"))
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	h.logger.Info("admin_action", "admin_user_id", actor.UserID, "action", "tradie.verify", "target_id", result.ID)
	response.Success(w, http.StatusOK, "tradie verified", result)
}

func (h *Handler) rejectTradie(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.requireAdminActor(w, r)
	if !ok {
		return
	}

	result, err := h.service.RejectTradie(r.Context(), actor.UserID, r.PathValue("id"))
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	h.logger.Info("admin_action", "admin_user_id", actor.UserID, "action", "tradie.reject", "target_id", result.ID)
	response.Success(w, http.StatusOK, "tradie rejected", result)
}

func (h *Handler) featureTradie(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.requireAdminActor(w, r)
	if !ok {
		return
	}

	result, err := h.service.FeatureTradie(r.Context(), actor.UserID, r.PathValue("id"))
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	h.logger.Info("admin_action", "admin_user_id", actor.UserID, "action", "tradie.feature", "target_id", result.ID)
	response.Success(w, http.StatusOK, "tradie featured", result)
}

func (h *Handler) unfeatureTradie(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.requireAdminActor(w, r)
	if !ok {
		return
	}

	result, err := h.service.UnfeatureTradie(r.Context(), actor.UserID, r.PathValue("id"))
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	h.logger.Info("admin_action", "admin_user_id", actor.UserID, "action", "tradie.unfeature", "target_id", result.ID)
	response.Success(w, http.StatusOK, "tradie unfeatured", result)
}

func (h *Handler) listJobs(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAdminActor(w, r); !ok {
		return
	}

	page := parsePositiveInt(r.URL.Query().Get("page"), 1)
	pageSize := parsePositiveInt(r.URL.Query().Get("pageSize"), 20)

	result, err := h.service.ListJobs(r.Context(), page, pageSize)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) getJobByID(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAdminActor(w, r); !ok {
		return
	}

	jobID := r.PathValue("id")
	if stringsTrimmed(jobID) == "" {
		response.Error(w, http.StatusBadRequest, "invalid job id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "id is required",
		}})
		return
	}

	result, err := h.service.GetJobByID(r.Context(), jobID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) listReviews(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAdminActor(w, r); !ok {
		return
	}

	status := r.URL.Query().Get("status")
	page := parsePositiveInt(r.URL.Query().Get("page"), 1)
	pageSize := parsePositiveInt(r.URL.Query().Get("pageSize"), 20)

	result, err := h.service.ListReviews(r.Context(), status, page, pageSize)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) hideReview(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.requireAdminActor(w, r)
	if !ok {
		return
	}

	reviewID := r.PathValue("id")
	if stringsTrimmed(reviewID) == "" {
		response.Error(w, http.StatusBadRequest, "invalid review id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "id is required",
		}})
		return
	}

	result, err := h.service.HideReview(r.Context(), actor.UserID, reviewID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	h.logger.Info("admin_action", "admin_user_id", actor.UserID, "action", "review.hide", "target_id", reviewID)
	response.Success(w, http.StatusOK, "review hidden", result)
}

func (h *Handler) publishReview(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.requireAdminActor(w, r)
	if !ok {
		return
	}

	reviewID := r.PathValue("id")
	if stringsTrimmed(reviewID) == "" {
		response.Error(w, http.StatusBadRequest, "invalid review id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "id is required",
		}})
		return
	}

	result, err := h.service.PublishReview(r.Context(), actor.UserID, reviewID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	h.logger.Info("admin_action", "admin_user_id", actor.UserID, "action", "review.publish", "target_id", reviewID)
	response.Success(w, http.StatusOK, "review published", result)
}

func (h *Handler) listCategories(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAdminActor(w, r); !ok {
		return
	}

	page := parsePositiveInt(r.URL.Query().Get("page"), 1)
	pageSize := parsePositiveInt(r.URL.Query().Get("pageSize"), 100)

	result, err := h.service.ListCategories(r.Context(), page, pageSize)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "ok", result)
}

func (h *Handler) createCategory(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.requireAdminActor(w, r)
	if !ok {
		return
	}

	var payload categoriesdto.CreateCategoryRequest
	if err := decodeJSON(r, &payload); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload", []response.ErrorItem{{
			Code:    "INVALID_PAYLOAD",
			Message: err.Error(),
		}})
		return
	}

	result, err := h.service.CreateCategory(r.Context(), actor.UserID, payload)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	h.logger.Info("admin_action", "admin_user_id", actor.UserID, "action", "category.create", "target_id", result.ID)
	response.Success(w, http.StatusCreated, "category created", result)
}

func (h *Handler) updateCategory(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.requireAdminActor(w, r)
	if !ok {
		return
	}

	categoryID, err := parseInt64ID(r.PathValue("id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid category id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "id must be a positive integer",
		}})
		return
	}

	var payload categoriesdto.UpdateCategoryRequest
	if err := decodeJSON(r, &payload); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload", []response.ErrorItem{{
			Code:    "INVALID_PAYLOAD",
			Message: err.Error(),
		}})
		return
	}

	result, err := h.service.UpdateCategory(r.Context(), actor.UserID, categoryID, payload)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	h.logger.Info("admin_action", "admin_user_id", actor.UserID, "action", "category.update", "target_id", result.ID)
	response.Success(w, http.StatusOK, "category updated", result)
}

func (h *Handler) deleteCategory(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.requireAdminActor(w, r)
	if !ok {
		return
	}

	categoryID, err := parseInt64ID(r.PathValue("id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid category id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "id must be a positive integer",
		}})
		return
	}

	if err := h.service.DeleteCategory(r.Context(), actor.UserID, categoryID); err != nil {
		h.writeServiceError(w, err)
		return
	}

	h.logger.Info("admin_action", "admin_user_id", actor.UserID, "action", "category.delete", "target_id", categoryID)
	response.Success(w, http.StatusOK, "category deleted", map[string]interface{}{"id": categoryID})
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
	var validationErr adminservice.ValidationError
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

	var categoriesValidationErr categoriesservice.ValidationError
	if errors.As(err, &categoriesValidationErr) {
		items := make([]response.ErrorItem, 0, len(categoriesValidationErr.Items))
		for _, item := range categoriesValidationErr.Items {
			items = append(items, response.ErrorItem{
				Field:   item.Field,
				Code:    "VALIDATION_ERROR",
				Message: item.Message,
			})
		}
		response.Error(w, http.StatusBadRequest, "validation failed", items)
		return
	}

	var reviewsValidationErr reviewsservice.ValidationError
	if errors.As(err, &reviewsValidationErr) {
		items := make([]response.ErrorItem, 0, len(reviewsValidationErr.Items))
		for _, item := range reviewsValidationErr.Items {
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
	case errors.Is(err, adminservice.ErrUserNotFound):
		response.Error(w, http.StatusNotFound, "user not found", []response.ErrorItem{{
			Code:    "USER_NOT_FOUND",
			Message: "requested user does not exist",
		}})
	case errors.Is(err, adminservice.ErrTradieNotFound):
		response.Error(w, http.StatusNotFound, "tradie not found", []response.ErrorItem{{
			Code:    "TRADIE_NOT_FOUND",
			Message: "requested tradie does not exist",
		}})
	case errors.Is(err, adminservice.ErrJobNotFound):
		response.Error(w, http.StatusNotFound, "job not found", []response.ErrorItem{{
			Code:    "JOB_NOT_FOUND",
			Message: "requested job does not exist",
		}})
	case errors.Is(err, adminservice.ErrInvalidRole):
		response.Error(w, http.StatusBadRequest, "invalid role filter", []response.ErrorItem{{
			Field:   "role",
			Code:    "VALIDATION_ERROR",
			Message: "role must be one of: customer, tradie, admin",
		}})
	case errors.Is(err, adminservice.ErrInvalidTradieID):
		response.Error(w, http.StatusBadRequest, "invalid tradie id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "tradie id must be a valid UUID",
		}})
	case errors.Is(err, adminservice.ErrInvalidJobID):
		response.Error(w, http.StatusBadRequest, "invalid job id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "job id must be a valid UUID",
		}})
	case errors.Is(err, adminservice.ErrInvalidCategoryID):
		response.Error(w, http.StatusBadRequest, "invalid category id", []response.ErrorItem{{
			Field:   "id",
			Code:    "VALIDATION_ERROR",
			Message: "category id must be a positive integer",
		}})
	case errors.Is(err, categoriesservice.ErrCategoryNotFound):
		response.Error(w, http.StatusNotFound, "category not found", []response.ErrorItem{{
			Code:    "CATEGORY_NOT_FOUND",
			Message: "requested category does not exist",
		}})
	case errors.Is(err, categoriesservice.ErrCategoryConflict):
		response.Error(w, http.StatusConflict, "category already exists", []response.ErrorItem{{
			Code:    "CATEGORY_CONFLICT",
			Message: "category name or slug must be unique",
		}})
	case errors.Is(err, reviewsservice.ErrReviewNotFound):
		response.Error(w, http.StatusNotFound, "review not found", []response.ErrorItem{{
			Code:    "REVIEW_NOT_FOUND",
			Message: "requested review does not exist",
		}})
	default:
		h.logger.Error("admin_handler_error", "error", err)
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

func parseInt64ID(value string) (int64, error) {
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed <= 0 {
		return 0, errors.New("invalid id")
	}
	return parsed, nil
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

func stringsTrimmed(value string) string {
	return strings.TrimSpace(value)
}
