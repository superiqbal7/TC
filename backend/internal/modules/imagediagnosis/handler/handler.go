package handler

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"tradieconnect/backend/internal/common/response"
	"tradieconnect/backend/internal/modules/imagediagnosis/dto"
	"tradieconnect/backend/internal/modules/imagediagnosis/service"
)

const maxUploadBytes = 10 * 1024 * 1024

// Service defines image diagnosis use-cases required by handlers.
type Service interface {
	DiagnoseImage(ctx context.Context, input service.DiagnoseImageInput) (dto.DiagnoseImageResponse, error)
}

// Handler binds image diagnosis routes to HTTP transport.
type Handler struct {
	service Service
	logger  *slog.Logger
}

func New(service Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) RegisterRoutes(apiV1 *http.ServeMux) {
	apiV1.HandleFunc("POST /jobs/image-diagnosis", h.diagnoseImage)
}

func (h *Handler) diagnoseImage(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes+1024)
	if err := r.ParseMultipartForm(maxUploadBytes + 1024); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid multipart payload", []response.ErrorItem{{
			Code:    "INVALID_MULTIPART",
			Message: "image upload payload is invalid or too large",
		}})
		return
	}

	file, fileHeader, err := r.FormFile("image")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "image is required", []response.ErrorItem{{
			Field:   "image",
			Code:    "VALIDATION_ERROR",
			Message: "image file is required",
		}})
		return
	}
	defer file.Close()

	imageBytes, err := io.ReadAll(io.LimitReader(file, maxUploadBytes+1))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "unable to read image", []response.ErrorItem{{
			Field:   "image",
			Code:    "VALIDATION_ERROR",
			Message: "could not read image data",
		}})
		return
	}
	if len(imageBytes) > maxUploadBytes {
		response.Error(w, http.StatusBadRequest, "image too large", []response.ErrorItem{{
			Field:   "image",
			Code:    "VALIDATION_ERROR",
			Message: "image must be 10MB or smaller",
		}})
		return
	}

	jobID := strings.TrimSpace(r.FormValue("job_id"))
	if jobID == "" {
		jobID = strings.TrimSpace(r.FormValue("draft_job_id"))
	}

	result, err := h.service.DiagnoseImage(r.Context(), service.DiagnoseImageInput{
		JobID:       jobID,
		FileName:    fileHeader.Filename,
		ContentType: fileHeader.Header.Get("Content-Type"),
		Data:        imageBytes,
	})
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "image processed", result)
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
	case errors.Is(err, service.ErrNoCategoriesConfigured):
		response.Error(w, http.StatusConflict, "categories unavailable", []response.ErrorItem{{
			Code:    "CATEGORIES_UNAVAILABLE",
			Message: "categories are required before diagnosis can run",
		}})
	default:
		h.logger.Error("image_diagnosis_handler_error", "error", err)
		response.Error(w, http.StatusInternalServerError, "something went wrong", []response.ErrorItem{{
			Code:    "INTERNAL_SERVER_ERROR",
			Message: "An unexpected error occurred.",
		}})
	}
}
