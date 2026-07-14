package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"tradieconnect/backend/internal/ai"
	"tradieconnect/backend/internal/common/sanitize"
	"tradieconnect/backend/internal/modules/imagediagnosis/dto"
	"tradieconnect/backend/internal/modules/imagediagnosis/model"
	"tradieconnect/backend/internal/modules/imagediagnosis/repository"
	"tradieconnect/backend/internal/platform/storage"
)

const (
	maxImageSizeBytes = 10 * 1024 * 1024
)

var (
	allowedMimeTypes = map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/webp": ".webp",
	}
)

// DiagnoseImageInput carries upload metadata from handler to service.
type DiagnoseImageInput struct {
	JobID       string
	FileName    string
	ContentType string
	Data        []byte
}

// Repository defines DB access requirements for diagnosis workflows.
type Repository interface {
	ListCategories(ctx context.Context) ([]model.CategoryOption, error)
}

// Store defines object storage requirements for image uploads.
type Store interface {
	Save(ctx context.Context, key string, data []byte, contentType string) (storage.ObjectInfo, error)
}

// FeatureChecker resolves runtime availability of optional capabilities.
type FeatureChecker interface {
	IsEnabled(ctx context.Context, key string) (bool, error)
}

// VisionClient defines AI vision analysis behavior.
type VisionClient interface {
	DiagnoseJobPhoto(ctx context.Context, imageData []byte, contentType string, categories []ai.VisionCategoryOption) (ai.VisionAnalysis, error)
}

// Service orchestrates storage + optional AI diagnosis and category recommendation mapping.
type Service struct {
	repo     Repository
	store    Store
	features FeatureChecker
	vision   VisionClient
}

func New(repo Repository, store Store, features FeatureChecker, vision VisionClient) *Service {
	return &Service{
		repo:     repo,
		store:    store,
		features: features,
		vision:   vision,
	}
}

func (s *Service) DiagnoseImage(ctx context.Context, input DiagnoseImageInput) (dto.DiagnoseImageResponse, error) {
	contentType, extension, err := validateImageInput(input)
	if err != nil {
		return dto.DiagnoseImageResponse{}, err
	}

	jobRef := normalizeJobRef(input.JobID)
	fileName := normalizeFileStem(input.FileName)
	key := fmt.Sprintf("uploads/jobs/%s/images/%d-%s%s", jobRef, time.Now().UTC().UnixNano(), fileName, extension)

	stored, err := s.store.Save(ctx, key, input.Data, contentType)
	if err != nil {
		return dto.DiagnoseImageResponse{}, fmt.Errorf("store image: %w", err)
	}

	analysisEnabled := true
	if s.features != nil {
		enabled, featureErr := s.features.IsEnabled(ctx, "job_photo_ai_diagnosis")
		if featureErr != nil {
			return dto.DiagnoseImageResponse{}, fmt.Errorf("check feature flag: %w", featureErr)
		}
		analysisEnabled = enabled
	}

	if !analysisEnabled {
		return dto.DiagnoseImageResponse{
			JobID:             jobRef,
			ImageKey:          stored.Key,
			ImageURL:          stored.URL,
			PossibleIssues:    []string{},
			RecommendedTrades: []string{},
			Confidence:        0,
			AnalysisStatus:    "skipped",
			Message:           "Image uploaded. AI diagnosis is currently disabled, so please continue with manual category selection.",
			AnalysisEnabled:   false,
			AdvisoryOnly:      true,
		}, nil
	}

	categories, err := s.repo.ListCategories(ctx)
	if err != nil {
		if errors.Is(err, repository.ErrNoCategoriesConfigured) {
			return dto.DiagnoseImageResponse{}, ErrNoCategoriesConfigured
		}
		return dto.DiagnoseImageResponse{}, fmt.Errorf("list categories: %w", err)
	}

	if s.vision == nil {
		return buildAnalysisUnavailable(jobRef, stored), nil
	}

	analysis, err := s.vision.DiagnoseJobPhoto(ctx, input.Data, contentType, toVisionCategories(categories))
	if err != nil {
		return buildAnalysisUnavailable(jobRef, stored), nil
	}

	issues := cleanSuggestions(analysis.PossibleIssues, 5)
	recommendedCategories := mapIssuesToCategories(issues, categories)
	recommendedTrades := make([]string, 0, len(recommendedCategories))
	recommendedCategoryIDs := make([]int64, 0, len(recommendedCategories))
	for _, category := range recommendedCategories {
		recommendedTrades = append(recommendedTrades, category.Name)
		recommendedCategoryIDs = append(recommendedCategoryIDs, category.ID)
	}

	confidence := math.Round(clamp(analysis.Confidence, 0, 1)*100) / 100
	if len(issues) == 0 {
		return buildAnalysisUnavailable(jobRef, stored), nil
	}

	return dto.DiagnoseImageResponse{
		JobID:                  jobRef,
		ImageKey:               stored.Key,
		ImageURL:               stored.URL,
		PossibleIssues:         issues,
		RecommendedTrades:      recommendedTrades,
		RecommendedCategoryIDs: recommendedCategoryIDs,
		Confidence:             confidence,
		AnalysisStatus:         "completed",
		Message:                "AI suggestions generated. Review and adjust before posting your job.",
		AnalysisEnabled:        true,
		AdvisoryOnly:           true,
	}, nil
}

func buildAnalysisUnavailable(jobRef string, stored storage.ObjectInfo) dto.DiagnoseImageResponse {
	return dto.DiagnoseImageResponse{
		JobID:             jobRef,
		ImageKey:          stored.Key,
		ImageURL:          stored.URL,
		PossibleIssues:    []string{},
		RecommendedTrades: []string{},
		Confidence:        0,
		AnalysisStatus:    "unavailable",
		Message:           "Image analysis unavailable. Please describe the problem and choose a category manually.",
		AnalysisEnabled:   true,
		AdvisoryOnly:      true,
	}
}

func validateImageInput(input DiagnoseImageInput) (string, string, error) {
	items := make([]FieldError, 0, 4)
	if len(input.Data) == 0 {
		items = append(items, FieldError{Field: "image", Message: "image file is required"})
	}
	if len(input.Data) > maxImageSizeBytes {
		items = append(items, FieldError{Field: "image", Message: "image must be 10MB or smaller"})
	}
	if hasMaliciousSignature(input.Data) {
		items = append(items, FieldError{Field: "image", Message: "image payload appears unsafe"})
	}
	if len(items) > 0 {
		return "", "", ValidationError{Items: items}
	}

	declaredMime := normalizeContentType(input.ContentType)
	detectedMime := normalizeContentType(http.DetectContentType(input.Data))
	if detectedMime == "application/octet-stream" {
		detectedMime = declaredMime
	}

	extension := strings.ToLower(strings.TrimSpace(filepath.Ext(input.FileName)))
	allowedFromMime, mimeAllowed := allowedMimeTypes[detectedMime]
	if !mimeAllowed {
		return "", "", ValidationError{Items: []FieldError{{
			Field:   "image",
			Message: "unsupported image format. Allowed: jpg, png, webp",
		}}}
	}
	if declaredMime != "" {
		if _, declaredAllowed := allowedMimeTypes[declaredMime]; !declaredAllowed {
			return "", "", ValidationError{Items: []FieldError{{
				Field:   "image",
				Message: "unsupported content type",
			}}}
		}
	}

	if extension == "" {
		extension = allowedFromMime
	}
	if extension != "" && !slices.Contains([]string{".jpg", ".jpeg", ".png", ".webp"}, extension) {
		return "", "", ValidationError{Items: []FieldError{{
			Field:   "image",
			Message: "unsupported file extension",
		}}}
	}

	if detectedMime == "image/webp" {
		if !isWebP(input.Data) {
			return "", "", ValidationError{Items: []FieldError{{
				Field:   "image",
				Message: "invalid WEBP payload",
			}}}
		}
	} else {
		if _, _, err := image.DecodeConfig(bytes.NewReader(input.Data)); err != nil {
			return "", "", ValidationError{Items: []FieldError{{
				Field:   "image",
				Message: "invalid image payload",
			}}}
		}
	}

	if extension == ".jpeg" {
		extension = ".jpg"
	}
	return detectedMime, extension, nil
}

func hasMaliciousSignature(data []byte) bool {
	if len(data) == 0 {
		return false
	}

	// Quick executable/signature checks to reject obvious non-image payloads.
	if bytes.HasPrefix(data, []byte("MZ")) || bytes.HasPrefix(data, []byte{0x7f, 'E', 'L', 'F'}) {
		return true
	}
	snippet := strings.ToLower(string(data[:minInt(len(data), 512)]))
	return strings.Contains(snippet, "<script") || strings.Contains(snippet, "<?php")
}

func isWebP(data []byte) bool {
	return len(data) >= 12 &&
		string(data[:4]) == "RIFF" &&
		string(data[8:12]) == "WEBP"
}

func toVisionCategories(categories []model.CategoryOption) []ai.VisionCategoryOption {
	items := make([]ai.VisionCategoryOption, 0, len(categories))
	for _, category := range categories {
		items = append(items, ai.VisionCategoryOption{
			Name: category.Name,
			Slug: category.Slug,
		})
	}
	return items
}

func mapIssuesToCategories(issues []string, categories []model.CategoryOption) []model.CategoryOption {
	issueHints := map[string][]string{
		"pipe":         {"plumb"},
		"leak":         {"plumb", "roof", "waterproof"},
		"drain":        {"plumb"},
		"tap":          {"plumb"},
		"toilet":       {"plumb"},
		"switch":       {"elect"},
		"circuit":      {"elect"},
		"wiring":       {"elect"},
		"tile":         {"roof", "waterproof", "handy"},
		"roof":         {"roof"},
		"paint":        {"paint"},
		"wall":         {"paint", "handy"},
		"pest":         {"pest"},
		"termite":      {"pest"},
		"garden":       {"garden"},
		"grass":        {"garden"},
		"appliance":    {"appliance"},
		"fridge":       {"appliance"},
		"washer":       {"appliance"},
		"wood":         {"carp"},
		"deck":         {"carp"},
		"fence":        {"carp"},
		"corrosion":    {"plumb"},
		"waterproof":   {"roof", "handy"},
		"connection":   {"plumb", "elect"},
		"cleaning":     {"clean"},
		"mould":        {"clean", "roof"},
		"water damage": {"plumb", "roof"},
	}

	byID := make(map[int64]model.CategoryOption)
	for _, issue := range issues {
		normalized := strings.ToLower(issue)
		for keyword, hints := range issueHints {
			if !strings.Contains(normalized, keyword) {
				continue
			}
			for _, hint := range hints {
				if category := findCategoryByHint(categories, hint); category != nil {
					byID[category.ID] = *category
				}
			}
		}
	}

	out := make([]model.CategoryOption, 0, len(byID))
	for _, item := range byID {
		out = append(out, item)
	}
	slices.SortFunc(out, func(a, b model.CategoryOption) int {
		return strings.Compare(a.Name, b.Name)
	})
	return out
}

func findCategoryByHint(categories []model.CategoryOption, hint string) *model.CategoryOption {
	hint = strings.ToLower(strings.TrimSpace(hint))
	if hint == "" {
		return nil
	}
	for index := range categories {
		slug := strings.ToLower(categories[index].Slug)
		name := strings.ToLower(categories[index].Name)
		if strings.Contains(slug, hint) || strings.Contains(name, hint) {
			return &categories[index]
		}
	}
	return nil
}

func cleanSuggestions(values []string, limit int) []string {
	if limit <= 0 {
		return []string{}
	}
	seen := make(map[string]struct{}, limit)
	out := make([]string, 0, limit)
	for _, value := range values {
		cleaned := strings.TrimSpace(sanitize.PlainText(value))
		if cleaned == "" {
			continue
		}
		key := strings.ToLower(cleaned)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, cleaned)
		if len(out) >= limit {
			break
		}
	}
	return out
}

func normalizeJobRef(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return uuid.NewString()
	}
	builder := strings.Builder{}
	builder.Grow(len(trimmed))
	for _, r := range trimmed {
		switch {
		case r >= 'a' && r <= 'z':
			builder.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			builder.WriteRune(r + 32)
		case r >= '0' && r <= '9':
			builder.WriteRune(r)
		case r == '-' || r == '_':
			builder.WriteRune(r)
		default:
			builder.WriteRune('-')
		}
	}
	normalized := strings.Trim(builder.String(), "-_")
	if normalized == "" {
		return uuid.NewString()
	}
	if len(normalized) > 80 {
		normalized = normalized[:80]
	}
	return normalized
}

func normalizeFileStem(raw string) string {
	stem := strings.TrimSuffix(strings.TrimSpace(raw), filepath.Ext(raw))
	if stem == "" {
		return "upload"
	}
	cleaned := sanitize.PlainText(stem)
	builder := strings.Builder{}
	for _, r := range strings.ToLower(cleaned) {
		switch {
		case r >= 'a' && r <= 'z':
			builder.WriteRune(r)
		case r >= '0' && r <= '9':
			builder.WriteRune(r)
		case r == '-' || r == '_':
			builder.WriteRune(r)
		case r == ' ':
			builder.WriteRune('-')
		}
	}
	out := strings.Trim(builder.String(), "-_")
	if out == "" {
		return "upload"
	}
	if len(out) > 40 {
		out = out[:40]
	}
	return out
}

func normalizeContentType(value string) string {
	trimmed := strings.ToLower(strings.TrimSpace(value))
	if trimmed == "" {
		return ""
	}
	if index := strings.Index(trimmed, ";"); index > 0 {
		return strings.TrimSpace(trimmed[:index])
	}
	return trimmed
}

func clamp(value, minValue, maxValue float64) float64 {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
