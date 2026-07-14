package ai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// VisionCategoryOption is used to guide category-aware diagnosis hints.
type VisionCategoryOption struct {
	Name string
	Slug string
}

// VisionAnalysis represents normalized image-diagnosis output.
type VisionAnalysis struct {
	PossibleIssues []string `json:"possible_issues"`
	Confidence     float64  `json:"confidence"`
}

// VisionClient defines AI-vision behavior used by image diagnosis services.
type VisionClient interface {
	DiagnoseJobPhoto(ctx context.Context, imageData []byte, contentType string, categories []VisionCategoryOption) (VisionAnalysis, error)
}

// OpenAIVisionClientConfig contains runtime config for OpenAI-compatible vision calls.
type OpenAIVisionClientConfig struct {
	Enabled bool
	BaseURL string
	APIKey  string
	Model   string
	Timeout time.Duration
}

// OpenAIVisionClient calls OpenAI-compatible chat completion vision endpoints.
type OpenAIVisionClient struct {
	enabled    bool
	baseURL    string
	apiKey     string
	model      string
	httpClient *http.Client
}

func NewOpenAIVisionClient(cfg OpenAIVisionClientConfig) *OpenAIVisionClient {
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 15 * time.Second
	}

	baseURL := strings.TrimSpace(cfg.BaseURL)
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	model := strings.TrimSpace(cfg.Model)
	if model == "" {
		model = "gpt-4o-mini"
	}

	return &OpenAIVisionClient{
		enabled: cfg.Enabled,
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  strings.TrimSpace(cfg.APIKey),
		model:   model,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *OpenAIVisionClient) DiagnoseJobPhoto(
	ctx context.Context,
	imageData []byte,
	contentType string,
	categories []VisionCategoryOption,
) (VisionAnalysis, error) {
	if !c.enabled || c.apiKey == "" {
		return VisionAnalysis{}, ErrAIClientDisabled
	}
	if len(imageData) == 0 {
		return VisionAnalysis{}, errors.New("image payload is empty")
	}

	userPrompt := buildVisionDiagnosisPrompt(categories)
	dataURI := fmt.Sprintf(
		"data:%s;base64,%s",
		contentType,
		base64.StdEncoding.EncodeToString(imageData),
	)

	reqBody := map[string]interface{}{
		"model": c.model,
		"messages": []map[string]interface{}{
			{
				"role": "system",
				"content": "You are a home-repair issue classifier for an Australian tradie marketplace. " +
					"Return strict JSON only. Do not include markdown or explanatory text outside JSON.",
			},
			{
				"role": "user",
				"content": []map[string]interface{}{
					{
						"type": "text",
						"text": userPrompt,
					},
					{
						"type": "image_url",
						"image_url": map[string]interface{}{
							"url": dataURI,
						},
					},
				},
			},
		},
		"temperature":     0.1,
		"response_format": responseFormat{Type: "json_object"},
	}

	payload, err := json.Marshal(reqBody)
	if err != nil {
		return VisionAnalysis{}, fmt.Errorf("marshal vision request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/chat/completions",
		bytes.NewReader(payload),
	)
	if err != nil {
		return VisionAnalysis{}, fmt.Errorf("build vision request: %w", err)
	}

	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return VisionAnalysis{}, fmt.Errorf("vision request failed: %w", err)
	}
	defer httpResp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(httpResp.Body, 1<<20))
	if err != nil {
		return VisionAnalysis{}, fmt.Errorf("read vision response: %w", err)
	}

	var resp chatCompletionsResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return VisionAnalysis{}, fmt.Errorf("decode vision response: %w", err)
	}

	if httpResp.StatusCode >= http.StatusBadRequest {
		if resp.Error != nil && strings.TrimSpace(resp.Error.Message) != "" {
			return VisionAnalysis{}, fmt.Errorf("vision provider error: %s", resp.Error.Message)
		}
		return VisionAnalysis{}, fmt.Errorf("vision provider status: %d", httpResp.StatusCode)
	}

	if len(resp.Choices) == 0 {
		return VisionAnalysis{}, errors.New("vision provider returned no choices")
	}

	content := strings.TrimSpace(resp.Choices[0].Message.Content)
	if content == "" {
		return VisionAnalysis{}, errors.New("vision provider returned empty content")
	}

	parsedContent, err := extractJSONObject(content)
	if err != nil {
		return VisionAnalysis{}, err
	}

	var analysis VisionAnalysis
	if err := json.Unmarshal([]byte(parsedContent), &analysis); err != nil {
		return VisionAnalysis{}, fmt.Errorf("decode vision diagnosis payload: %w", err)
	}

	return analysis, nil
}

func buildVisionDiagnosisPrompt(categories []VisionCategoryOption) string {
	var categoriesBuilder strings.Builder
	for _, category := range categories {
		categoriesBuilder.WriteString(fmt.Sprintf("- %s (slug: %s)\n", category.Name, category.Slug))
	}

	return fmt.Sprintf(
		"Analyze this uploaded job photo and infer likely home-service issues.\n"+
			"Available tradie categories:\n%s\n"+
			"Output strict JSON with keys exactly:\n"+
			"{\n"+
			"  \"possible_issues\": string[],\n"+
			"  \"confidence\": number\n"+
			"}\n"+
			"Rules:\n"+
			"- possible_issues should be concise and practical (2-5 items)\n"+
			"- confidence must be between 0 and 1\n"+
			"- do not claim certainty\n"+
			"- keep diagnosis advisory only\n",
		categoriesBuilder.String(),
	)
}
