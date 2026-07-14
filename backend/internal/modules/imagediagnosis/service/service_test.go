package service

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"

	"tradieconnect/backend/internal/ai"
	"tradieconnect/backend/internal/modules/imagediagnosis/model"
	"tradieconnect/backend/internal/platform/storage"
)

type stubRepo struct {
	categories []model.CategoryOption
	err        error
}

func (s stubRepo) ListCategories(context.Context) ([]model.CategoryOption, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.categories, nil
}

type stubStore struct{}

func (s stubStore) Save(_ context.Context, key string, data []byte, contentType string) (storage.ObjectInfo, error) {
	return storage.ObjectInfo{
		Key:         key,
		URL:         "https://example.local/" + key,
		ContentType: contentType,
		SizeBytes:   int64(len(data)),
	}, nil
}

type stubFeatures struct {
	enabled bool
	err     error
}

func (s stubFeatures) IsEnabled(context.Context, string) (bool, error) {
	if s.err != nil {
		return false, s.err
	}
	return s.enabled, nil
}

type stubVision struct {
	result ai.VisionAnalysis
	err    error
}

func (s stubVision) DiagnoseJobPhoto(context.Context, []byte, string, []ai.VisionCategoryOption) (ai.VisionAnalysis, error) {
	if s.err != nil {
		return ai.VisionAnalysis{}, s.err
	}
	return s.result, nil
}

func TestDiagnoseImageSkippedWhenFeatureDisabled(t *testing.T) {
	t.Parallel()

	svc := New(
		stubRepo{
			categories: []model.CategoryOption{{ID: 1, Name: "Plumbing", Slug: "plumbing"}},
		},
		stubStore{},
		stubFeatures{enabled: false},
		stubVision{
			result: ai.VisionAnalysis{
				PossibleIssues: []string{"pipe leak"},
				Confidence:     0.8,
			},
		},
	)

	result, err := svc.DiagnoseImage(context.Background(), DiagnoseImageInput{
		JobID:       "job-1",
		FileName:    "leak.png",
		ContentType: "image/png",
		Data:        mustPNG(t),
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.AnalysisStatus != "skipped" {
		t.Fatalf("expected skipped status, got %s", result.AnalysisStatus)
	}
	if len(result.PossibleIssues) != 0 {
		t.Fatalf("expected no issues in skipped mode, got %d", len(result.PossibleIssues))
	}
}

func TestDiagnoseImageMapsIssuesToTrades(t *testing.T) {
	t.Parallel()

	svc := New(
		stubRepo{
			categories: []model.CategoryOption{
				{ID: 1, Name: "Plumbing", Slug: "plumbing"},
				{ID: 2, Name: "Electrical", Slug: "electrical"},
				{ID: 3, Name: "Cleaning", Slug: "cleaning"},
			},
		},
		stubStore{},
		stubFeatures{enabled: true},
		stubVision{
			result: ai.VisionAnalysis{
				PossibleIssues: []string{"pipe leak", "loose connection"},
				Confidence:     0.84,
			},
		},
	)

	result, err := svc.DiagnoseImage(context.Background(), DiagnoseImageInput{
		JobID:       "job-2",
		FileName:    "issue.png",
		ContentType: "image/png",
		Data:        mustPNG(t),
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.AnalysisStatus != "completed" {
		t.Fatalf("expected completed status, got %s", result.AnalysisStatus)
	}
	if len(result.PossibleIssues) == 0 {
		t.Fatal("expected issues from AI analysis")
	}
	if len(result.RecommendedTrades) == 0 {
		t.Fatal("expected mapped recommended trades")
	}
}

func TestDiagnoseImageRejectsInvalidPayload(t *testing.T) {
	t.Parallel()

	svc := New(
		stubRepo{},
		stubStore{},
		stubFeatures{enabled: true},
		stubVision{},
	)

	_, err := svc.DiagnoseImage(context.Background(), DiagnoseImageInput{
		JobID:       "job-3",
		FileName:    "script.js",
		ContentType: "application/javascript",
		Data:        []byte("<script>alert(1)</script>"),
	})
	if err == nil {
		t.Fatal("expected validation error")
	}

	var validationErr ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("expected ValidationError, got %T", err)
	}
}

func mustPNG(t *testing.T) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 25, G: 50, B: 100, A: 255})

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}
