package ai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"tradieconnect/backend/internal/common/response"
)

// Planner defines the job-planner service methods needed by HTTP transport.
type Planner interface {
	PlanJob(ctx context.Context, description string) (JobPlan, error)
}

// FeatureFlagChecker provides optional runtime gating for AI endpoints.
type FeatureFlagChecker interface {
	IsEnabled(ctx context.Context, key string) (bool, error)
}

// Handler exposes the AI planner API endpoints.
type Handler struct {
	planner  Planner
	logger   *slog.Logger
	features FeatureFlagChecker
}

func NewHandler(planner Planner, logger *slog.Logger, features FeatureFlagChecker) *Handler {
	return &Handler{
		planner:  planner,
		logger:   logger,
		features: features,
	}
}

func (h *Handler) RegisterRoutes(apiV1 *http.ServeMux) {
	apiV1.HandleFunc("POST /ai/job-planner", h.planJob)
}

type planJobRequest struct {
	Description string `json:"description"`
}

func (h *Handler) planJob(w http.ResponseWriter, r *http.Request) {
	if h.features != nil {
		enabled, err := h.features.IsEnabled(r.Context(), "ai_job_planner")
		if err != nil {
			h.logger.Error("ai_feature_flag_check_failed", "error", err)
			response.Error(w, http.StatusInternalServerError, "something went wrong", []response.ErrorItem{{
				Code:    "INTERNAL_SERVER_ERROR",
				Message: "An unexpected error occurred.",
			}})
			return
		}
		if !enabled {
			response.Error(w, http.StatusForbidden, "feature is disabled", []response.ErrorItem{{
				Code:    "FEATURE_DISABLED",
				Message: "AI Job Planner is currently disabled.",
			}})
			return
		}
	}

	var payload planJobRequest
	if err := decodeJSON(r, &payload); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload", []response.ErrorItem{{
			Code:    "INVALID_PAYLOAD",
			Message: err.Error(),
		}})
		return
	}

	plan, err := h.planner.PlanJob(r.Context(), payload.Description)
	if err != nil {
		var validationErr ValidationError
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

		h.logger.Error("ai_job_planner_failed", "error", err)
		response.Error(w, http.StatusInternalServerError, "something went wrong", []response.ErrorItem{{
			Code:    "INTERNAL_SERVER_ERROR",
			Message: "An unexpected error occurred.",
		}})
		return
	}

	response.Success(w, http.StatusOK, "job plan generated", plan)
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
