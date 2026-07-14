package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

var (
	// ErrAIClientDisabled indicates external AI calls are disabled by configuration.
	ErrAIClientDisabled = errors.New("ai client disabled")
)

// OpenAIClientConfig contains runtime config for OpenAI-compatible Chat Completions calls.
type OpenAIClientConfig struct {
	Enabled bool
	BaseURL string
	APIKey  string
	Model   string
	Timeout time.Duration
}

// AIClient defines the behavior required by JobPlannerService for LLM classification.
type AIClient interface {
	PlanJob(ctx context.Context, description string, categories []CategoryOption) (ModelPlan, error)
}

// OpenAIClient is a minimal OpenAI-compatible JSON mode client.
type OpenAIClient struct {
	enabled    bool
	baseURL    string
	apiKey     string
	model      string
	httpClient *http.Client
}

func NewOpenAIClient(cfg OpenAIClientConfig) *OpenAIClient {
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 12 * time.Second
	}

	baseURL := strings.TrimSpace(cfg.BaseURL)
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	model := strings.TrimSpace(cfg.Model)
	if model == "" {
		model = "gpt-4o-mini"
	}

	return &OpenAIClient{
		enabled: cfg.Enabled,
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  strings.TrimSpace(cfg.APIKey),
		model:   model,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

type chatCompletionsRequest struct {
	Model          string                   `json:"model"`
	Messages       []chatCompletionsMessage `json:"messages"`
	Temperature    float64                  `json:"temperature"`
	ResponseFormat responseFormat           `json:"response_format"`
}

type responseFormat struct {
	Type string `json:"type"`
}

type chatCompletionsMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatCompletionsResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (c *OpenAIClient) PlanJob(ctx context.Context, description string, categories []CategoryOption) (ModelPlan, error) {
	if !c.enabled || c.apiKey == "" {
		return ModelPlan{}, ErrAIClientDisabled
	}

	userPrompt := buildPlannerUserPrompt(description, categories)
	reqBody := chatCompletionsRequest{
		Model: c.model,
		Messages: []chatCompletionsMessage{
			{
				Role: "system",
				Content: "You are a trade job classifier for an Australian marketplace. " +
					"Return only strict JSON. Do not include markdown, commentary, or extra keys.",
			},
			{
				Role:    "user",
				Content: userPrompt,
			},
		},
		Temperature:    0.1,
		ResponseFormat: responseFormat{Type: "json_object"},
	}

	payload, err := json.Marshal(reqBody)
	if err != nil {
		return ModelPlan{}, fmt.Errorf("marshal ai request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/chat/completions",
		bytes.NewReader(payload),
	)
	if err != nil {
		return ModelPlan{}, fmt.Errorf("build ai request: %w", err)
	}

	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return ModelPlan{}, fmt.Errorf("ai request failed: %w", err)
	}
	defer httpResp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(httpResp.Body, 1<<20))
	if err != nil {
		return ModelPlan{}, fmt.Errorf("read ai response: %w", err)
	}

	var resp chatCompletionsResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return ModelPlan{}, fmt.Errorf("decode ai response: %w", err)
	}

	if httpResp.StatusCode >= http.StatusBadRequest {
		if resp.Error != nil && strings.TrimSpace(resp.Error.Message) != "" {
			return ModelPlan{}, fmt.Errorf("ai provider error: %s", resp.Error.Message)
		}
		return ModelPlan{}, fmt.Errorf("ai provider status: %d", httpResp.StatusCode)
	}

	if len(resp.Choices) == 0 {
		return ModelPlan{}, errors.New("ai provider returned no choices")
	}

	content := strings.TrimSpace(resp.Choices[0].Message.Content)
	if content == "" {
		return ModelPlan{}, errors.New("ai provider returned empty content")
	}

	parsedContent, err := extractJSONObject(content)
	if err != nil {
		return ModelPlan{}, err
	}

	var plan ModelPlan
	if err := json.Unmarshal([]byte(parsedContent), &plan); err != nil {
		return ModelPlan{}, fmt.Errorf("decode ai planner payload: %w", err)
	}

	return plan, nil
}

func buildPlannerUserPrompt(description string, categories []CategoryOption) string {
	var categoriesBuilder strings.Builder
	for _, category := range categories {
		categoriesBuilder.WriteString(fmt.Sprintf("- %s (slug: %s)\n", category.Name, category.Slug))
	}

	return fmt.Sprintf(
		"Classify this customer job description into a tradie category and planning hints.\n"+
			"Job description: %q\n\n"+
			"Available categories:\n%s\n"+
			"Output JSON with keys exactly:\n"+
			"{\n"+
			"  \"category\": string,\n"+
			"  \"subcategories\": string[],\n"+
			"  \"urgency\": \"low\" | \"medium\" | \"high\",\n"+
			"  \"estimated_duration\": string,\n"+
			"  \"possible_causes\": string[],\n"+
			"  \"suggested_questions\": string[]\n"+
			"}\n"+
			"Constraints:\n"+
			"- category should closely match one available category\n"+
			"- suggested_questions must be practical discovery questions for a tradie quote\n"+
			"- keep arrays concise (2-5 items each)\n",
		description,
		categoriesBuilder.String(),
	)
}

// extractJSONObject lets the service recover when providers wrap JSON in stray text.
func extractJSONObject(content string) (string, error) {
	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")
	if start == -1 || end == -1 || end <= start {
		return "", errors.New("ai response does not contain valid json object")
	}

	return content[start : end+1], nil
}
