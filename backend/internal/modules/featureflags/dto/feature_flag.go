package dto

import "encoding/json"

// FeatureFlagResponse is the API-facing representation for a feature flag.
type FeatureFlagResponse struct {
	Key         string          `json:"key"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	IsEnabled   bool            `json:"is_enabled"`
	Scope       string          `json:"scope"`
	ConfigJSON  json.RawMessage `json:"config_json"`
	CreatedAt   string          `json:"created_at"`
	UpdatedAt   string          `json:"updated_at"`
}

// ListFeatureFlagsResponse contains all feature flags for admin/public consumers.
type ListFeatureFlagsResponse struct {
	Items []FeatureFlagResponse `json:"items"`
}

// UpdateFeatureFlagRequest toggles flag state and optional runtime config payload.
type UpdateFeatureFlagRequest struct {
	IsEnabled  bool             `json:"is_enabled"`
	ConfigJSON *json.RawMessage `json:"config_json,omitempty"`
}
