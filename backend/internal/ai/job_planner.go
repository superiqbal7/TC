package ai

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"tradieconnect/backend/internal/common/sanitize"
)

// CategoryOption is a lightweight category reference used for AI category mapping.
type CategoryOption struct {
	ID   int64
	Name string
	Slug string
}

// ModelPlan captures the normalized model output before category ID mapping.
type ModelPlan struct {
	Category           string   `json:"category"`
	Subcategories      []string `json:"subcategories"`
	Urgency            string   `json:"urgency"`
	EstimatedDuration  string   `json:"estimated_duration"`
	PossibleCauses     []string `json:"possible_causes"`
	SuggestedQuestions []string `json:"suggested_questions"`
}

// JobPlan is the API-facing structured recommendation payload.
type JobPlan struct {
	Category           string   `json:"category"`
	CategoryID         *int64   `json:"category_id,omitempty"`
	Subcategories      []string `json:"subcategories"`
	Urgency            string   `json:"urgency"`
	EstimatedDuration  string   `json:"estimated_duration"`
	PossibleCauses     []string `json:"possible_causes"`
	SuggestedQuestions []string `json:"suggested_questions"`
	AdvisoryOnly       bool     `json:"advisory_only"`
	Source             string   `json:"source"`
}

// FieldError represents structured validation details.
type FieldError struct {
	Field   string
	Message string
}

// ValidationError groups field-level planner validation issues.
type ValidationError struct {
	Items []FieldError
}

func (e ValidationError) Error() string {
	return "validation failed"
}

// JobPlannerService converts free-text customer descriptions into advisory job plans.
type JobPlannerService struct {
	db     *sql.DB
	client AIClient
}

func NewJobPlannerService(db *sql.DB, client AIClient) *JobPlannerService {
	return &JobPlannerService{
		db:     db,
		client: client,
	}
}

func (s *JobPlannerService) PlanJob(ctx context.Context, description string) (JobPlan, error) {
	normalizedDescription := sanitize.PlainText(description)
	if err := validateDescription(normalizedDescription); err != nil {
		return JobPlan{}, err
	}

	categories, err := s.listCategories(ctx)
	if err != nil {
		return JobPlan{}, fmt.Errorf("list categories: %w", err)
	}

	modelPlan := fallbackPlanFromDescription(normalizedDescription)
	source := "fallback"

	if s.client != nil {
		llmPlan, clientErr := s.client.PlanJob(ctx, normalizedDescription, categories)
		if clientErr == nil {
			modelPlan = llmPlan
			source = "llm"
		}
	}

	mappedCategory := mapCategory(modelPlan.Category, categories)
	if mappedCategory == nil {
		mappedCategory = mapCategoryByDescription(normalizedDescription, categories)
	}

	categoryName := strings.TrimSpace(modelPlan.Category)
	var categoryID *int64
	if mappedCategory != nil {
		categoryName = mappedCategory.Name
		categoryID = &mappedCategory.ID
	}
	if categoryName == "" {
		categoryName = "General maintenance"
	}

	urgency := normalizeUrgency(modelPlan.Urgency, normalizedDescription)
	estimatedDuration := normalizeDuration(modelPlan.EstimatedDuration, urgency)

	subcategories := cleanSuggestionList(modelPlan.Subcategories, 5)
	if len(subcategories) == 0 {
		subcategories = fallbackSubcategories(categoryName)
	}

	possibleCauses := cleanSuggestionList(modelPlan.PossibleCauses, 5)
	if len(possibleCauses) == 0 {
		possibleCauses = fallbackPossibleCauses(categoryName)
	}

	suggestedQuestions := cleanSuggestionList(modelPlan.SuggestedQuestions, 5)
	if len(suggestedQuestions) == 0 {
		suggestedQuestions = fallbackQuestions(categoryName)
	}

	return JobPlan{
		Category:           categoryName,
		CategoryID:         categoryID,
		Subcategories:      subcategories,
		Urgency:            urgency,
		EstimatedDuration:  estimatedDuration,
		PossibleCauses:     possibleCauses,
		SuggestedQuestions: suggestedQuestions,
		AdvisoryOnly:       true,
		Source:             source,
	}, nil
}

func validateDescription(description string) error {
	trimmed := strings.TrimSpace(description)
	items := make([]FieldError, 0, 2)

	if trimmed == "" {
		items = append(items, FieldError{
			Field:   "description",
			Message: "description is required",
		})
	}
	if len(trimmed) < 8 {
		items = append(items, FieldError{
			Field:   "description",
			Message: "description must be at least 8 characters",
		})
	}
	if len(trimmed) > 2000 {
		items = append(items, FieldError{
			Field:   "description",
			Message: "description must be 2000 characters or fewer",
		})
	}

	if len(items) > 0 {
		return ValidationError{Items: items}
	}

	return nil
}

func (s *JobPlannerService) listCategories(ctx context.Context) ([]CategoryOption, error) {
	rows, err := s.db.QueryContext(
		ctx,
		`SELECT id, name, slug
		 FROM app.categories
		 ORDER BY name ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("query categories: %w", err)
	}
	defer rows.Close()

	items := make([]CategoryOption, 0, 64)
	for rows.Next() {
		var item CategoryOption
		if err := rows.Scan(&item.ID, &item.Name, &item.Slug); err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate category rows: %w", err)
	}

	if len(items) == 0 {
		return nil, errors.New("no categories configured")
	}

	return items, nil
}

func mapCategory(raw string, categories []CategoryOption) *CategoryOption {
	normalized := normalizeText(raw)
	if normalized == "" {
		return nil
	}
	alias := strings.TrimSuffix(normalized, "er")
	if alias == "" {
		alias = normalized
	}

	for index := range categories {
		if normalizeText(categories[index].Name) == normalized || normalizeText(categories[index].Slug) == normalized {
			return &categories[index]
		}
	}

	for index := range categories {
		name := normalizeText(categories[index].Name)
		slug := normalizeText(categories[index].Slug)
		if strings.Contains(name, normalized) || strings.Contains(slug, normalized) ||
			strings.Contains(normalized, name) || strings.Contains(normalized, slug) ||
			strings.Contains(name, alias) || strings.Contains(slug, alias) {
			return &categories[index]
		}
	}

	return nil
}

func mapCategoryByDescription(description string, categories []CategoryOption) *CategoryOption {
	lower := strings.ToLower(description)

	switch {
	case containsAny(lower, "leak", "pipe", "tap", "drain", "toilet", "hot water"):
		return mapCategory("plumbing", categories)
	case containsAny(lower, "electrical", "power", "switch", "lighting", "circuit"):
		return mapCategory("electrical", categories)
	case containsAny(lower, "paint", "ceiling", "wall"):
		return mapCategory("painting", categories)
	case containsAny(lower, "garden", "lawn", "hedge", "landscap"):
		return mapCategory("gardening", categories)
	case containsAny(lower, "pest", "termite", "cockroach", "rodent"):
		return mapCategory("pest control", categories)
	case containsAny(lower, "appliance", "fridge", "washing machine", "oven"):
		return mapCategory("appliance repair", categories)
	case containsAny(lower, "roof", "gutter", "tile"):
		return mapCategory("roof repair", categories)
	default:
		return mapCategory("handyman", categories)
	}
}

func fallbackPlanFromDescription(description string) ModelPlan {
	category := "Handyman"
	if containsAny(strings.ToLower(description), "leak", "pipe", "drain", "tap", "bathroom") {
		category = "Plumbing"
	}

	return ModelPlan{
		Category:           category,
		Subcategories:      fallbackSubcategories(category),
		Urgency:            normalizeUrgency("", description),
		EstimatedDuration:  "1-3 hours",
		PossibleCauses:     fallbackPossibleCauses(category),
		SuggestedQuestions: fallbackQuestions(category),
	}
}

func normalizeUrgency(raw, description string) string {
	value := normalizeText(raw)
	switch value {
	case "low", "medium", "high":
		return value
	case "urgent":
		return "high"
	}

	lower := strings.ToLower(description)
	if containsAny(lower, "urgent", "asap", "immediately", "flood", "danger", "sparking") {
		return "high"
	}
	if containsAny(lower, "soon", "this week", "leak") {
		return "medium"
	}
	return "low"
}

func normalizeDuration(raw, urgency string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed != "" {
		return trimmed
	}

	switch urgency {
	case "high":
		return "1-3 hours"
	case "medium":
		return "2-6 hours"
	default:
		return "Half day to 1 day"
	}
}

func fallbackSubcategories(category string) []string {
	switch strings.ToLower(category) {
	case "plumbing":
		return []string{"leak repair", "pipe inspection", "waterproofing check"}
	case "electrical":
		return []string{"fault diagnosis", "switchboard check", "safety inspection"}
	case "roof repair":
		return []string{"leak tracing", "tile replacement", "gutter repair"}
	default:
		return []string{"inspection", "repair", "maintenance"}
	}
}

func fallbackPossibleCauses(category string) []string {
	switch strings.ToLower(category) {
	case "plumbing":
		return []string{"broken pipe", "grout damage", "waterproofing failure"}
	case "electrical":
		return []string{"worn wiring", "overloaded circuit", "faulty fitting"}
	default:
		return []string{"wear and tear", "installation issue", "hidden damage"}
	}
}

func fallbackQuestions(category string) []string {
	switch strings.ToLower(category) {
	case "plumbing":
		return []string{
			"Where is the leak coming from?",
			"Is the leak constant or occasional?",
			"Do you see visible pipe damage?",
		}
	case "electrical":
		return []string{
			"When did the electrical issue start?",
			"Is one room affected or the whole property?",
			"Have any breakers tripped recently?",
		}
	default:
		return []string{
			"When did the problem first appear?",
			"Has this issue happened before?",
			"Do you have any photos of the issue?",
		}
	}
}

func cleanSuggestionList(values []string, max int) []string {
	if max <= 0 {
		return nil
	}

	result := make([]string, 0, min(max, len(values)))
	for _, item := range values {
		trimmed := sanitize.PlainText(item)
		if trimmed == "" {
			continue
		}
		if slices.Contains(result, trimmed) {
			continue
		}
		result = append(result, trimmed)
		if len(result) >= max {
			break
		}
	}

	return result
}

func containsAny(value string, tokens ...string) bool {
	for _, token := range tokens {
		if strings.Contains(value, token) {
			return true
		}
	}
	return false
}

func normalizeText(value string) string {
	trimmed := strings.TrimSpace(strings.ToLower(value))
	trimmed = strings.ReplaceAll(trimmed, "_", " ")
	trimmed = strings.ReplaceAll(trimmed, "-", " ")
	return strings.Join(strings.Fields(trimmed), " ")
}
