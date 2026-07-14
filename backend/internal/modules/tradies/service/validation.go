package service

import (
	"strconv"
	"strings"

	"tradieconnect/backend/internal/modules/tradies/dto"
)

var allowedTradieSorts = map[string]struct{}{
	"featured":    {},
	"rating_desc": {},
	"rating_asc":  {},
	"newest":      {},
	"name_asc":    {},
	"name_desc":   {},
}

func validateUpsertRequest(input dto.UpsertProfileRequest) error {
	items := make([]FieldError, 0, 6)

	if strings.TrimSpace(input.BusinessName) == "" {
		items = append(items, FieldError{Field: "business_name", Message: "business name is required"})
	}
	if len(strings.TrimSpace(input.BusinessName)) > 150 {
		items = append(items, FieldError{Field: "business_name", Message: "business name must be 150 characters or fewer"})
	}
	if len(strings.TrimSpace(input.Description)) > 1500 {
		items = append(items, FieldError{Field: "description", Message: "description must be 1500 characters or fewer"})
	}
	if len(strings.TrimSpace(input.Phone)) > 30 {
		items = append(items, FieldError{Field: "phone", Message: "phone must be 30 characters or fewer"})
	}
	if len(strings.TrimSpace(input.Website)) > 255 {
		items = append(items, FieldError{Field: "website", Message: "website must be 255 characters or fewer"})
	}
	if len(input.CategoryIDs) == 0 {
		items = append(items, FieldError{Field: "category_ids", Message: "at least one category is required"})
	}

	for i, categoryID := range input.CategoryIDs {
		if categoryID <= 0 {
			items = append(items, FieldError{Field: "category_ids", Message: "category id at index " + strconv.Itoa(i) + " must be positive"})
		}
	}

	if len(input.ServiceAreas) == 0 {
		items = append(items, FieldError{Field: "service_areas", Message: "at least one service area is required"})
	}

	for i, area := range input.ServiceAreas {
		if strings.TrimSpace(area.City) == "" {
			items = append(items, FieldError{Field: "service_areas", Message: "city is required at index " + strconv.Itoa(i)})
		}
		if len(strings.TrimSpace(area.City)) > 120 {
			items = append(items, FieldError{Field: "service_areas", Message: "city must be 120 characters or fewer at index " + strconv.Itoa(i)})
		}
		if strings.TrimSpace(area.Postcode) == "" {
			items = append(items, FieldError{Field: "service_areas", Message: "postcode is required at index " + strconv.Itoa(i)})
		}
		if len(strings.TrimSpace(area.Postcode)) > 12 {
			items = append(items, FieldError{Field: "service_areas", Message: "postcode must be 12 characters or fewer at index " + strconv.Itoa(i)})
		}
	}

	if len(items) > 0 {
		return ValidationError{Items: items}
	}

	return nil
}

func normalizeListQuery(input dto.ListTradiesQuery) (dto.ListTradiesQuery, error) {
	query := dto.ListTradiesQuery{
		Page:      input.Page,
		PageSize:  input.PageSize,
		Category:  strings.TrimSpace(strings.ToLower(input.Category)),
		Suburb:    strings.TrimSpace(input.Suburb),
		Postcode:  strings.TrimSpace(input.Postcode),
		Search:    strings.TrimSpace(input.Search),
		Sort:      strings.TrimSpace(strings.ToLower(input.Sort)),
		Verified:  input.Verified,
		Featured:  input.Featured,
		MinRating: input.MinRating,
	}

	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}
	if query.PageSize > 100 {
		query.PageSize = 100
	}

	items := make([]FieldError, 0, 3)
	if query.MinRating != nil {
		if *query.MinRating < 0 || *query.MinRating > 5 {
			items = append(items, FieldError{Field: "min_rating", Message: "min_rating must be between 0 and 5"})
		}
	}
	if len(query.Search) > 100 {
		items = append(items, FieldError{Field: "search", Message: "search must be 100 characters or fewer"})
	}

	if query.Sort == "" {
		query.Sort = "featured"
	}
	if _, ok := allowedTradieSorts[query.Sort]; !ok {
		items = append(items, FieldError{Field: "sort", Message: "invalid sort value"})
	}

	if len(items) > 0 {
		return dto.ListTradiesQuery{}, ValidationError{Items: items}
	}

	return query, nil
}
