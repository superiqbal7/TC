package service

import (
	"strings"
	"time"

	"tradieconnect/backend/internal/common/sanitize"
	"tradieconnect/backend/internal/modules/maintenance/dto"
)

var allowedPropertyTypes = map[string]struct{}{
	"house":      {},
	"apartment":  {},
	"townhouse":  {},
	"commercial": {},
	"other":      {},
}

func normalizeCreatePropertyRequest(input dto.CreatePropertyRequest) dto.CreatePropertyRequest {
	normalized := dto.CreatePropertyRequest{
		PropertyType: sanitize.PlainText(strings.ToLower(strings.TrimSpace(input.PropertyType))),
		Bedrooms:     input.Bedrooms,
		Bathrooms:    input.Bathrooms,
		Location:     sanitize.PlainText(input.Location),
	}
	if input.YearBuilt != nil {
		value := *input.YearBuilt
		normalized.YearBuilt = &value
	}
	return normalized
}

func validateCreatePropertyRequest(input dto.CreatePropertyRequest) error {
	items := make([]FieldError, 0)
	if input.PropertyType == "" {
		items = append(items, FieldError{Field: "property_type", Message: "property_type is required"})
	} else {
		if _, ok := allowedPropertyTypes[input.PropertyType]; !ok {
			items = append(items, FieldError{Field: "property_type", Message: "property_type must be house, apartment, townhouse, commercial, or other"})
		}
	}

	if input.Bedrooms < 0 || input.Bedrooms > 20 {
		items = append(items, FieldError{Field: "bedrooms", Message: "bedrooms must be between 0 and 20"})
	}
	if input.Bathrooms < 0 || input.Bathrooms > 20 {
		items = append(items, FieldError{Field: "bathrooms", Message: "bathrooms must be between 0 and 20"})
	}
	if input.YearBuilt != nil {
		year := *input.YearBuilt
		current := time.Now().UTC().Year() + 1
		if year < 1800 || year > current {
			items = append(items, FieldError{Field: "year_built", Message: "year_built is out of valid range"})
		}
	}

	location := strings.TrimSpace(input.Location)
	if location == "" {
		items = append(items, FieldError{Field: "location", Message: "location is required"})
	} else if len(location) < 2 || len(location) > 160 {
		items = append(items, FieldError{Field: "location", Message: "location must be between 2 and 160 characters"})
	}

	if len(items) > 0 {
		return ValidationError{Items: items}
	}
	return nil
}
