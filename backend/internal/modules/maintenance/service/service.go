package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"tradieconnect/backend/internal/modules/maintenance/dto"
	"tradieconnect/backend/internal/modules/maintenance/model"
	"tradieconnect/backend/internal/modules/maintenance/repository"
)

const timestampLayout = "2006-01-02T15:04:05Z07:00"

// Repository defines persistence requirements for maintenance workflows.
type Repository interface {
	CreateProperty(ctx context.Context, userID int64, input dto.CreatePropertyRequest) (model.PropertyProfile, error)
	ListPropertiesByUser(ctx context.Context, userID int64) ([]model.PropertyProfile, error)
	GetPropertyByIDForUser(ctx context.Context, propertyID string, userID int64) (model.PropertyProfile, error)
	ListTasksByProperty(ctx context.Context, propertyID string) ([]model.MaintenanceTask, error)
	UpsertTask(ctx context.Context, input model.UpsertMaintenanceTask) (model.MaintenanceTask, error)
	GetTaskByIDForUser(ctx context.Context, taskID string, userID int64) (model.MaintenanceTask, error)
	CompleteTask(ctx context.Context, taskID string, lastCompletedAt, nextDueAt time.Time) (model.MaintenanceTask, error)
}

// FeatureFlagChecker centralizes optional capability checks.
type FeatureFlagChecker interface {
	IsEnabled(ctx context.Context, key string) (bool, error)
}

// Service owns maintenance planner business logic.
type Service struct {
	repo         Repository
	featureFlags FeatureFlagChecker
}

func New(repo Repository, featureFlags FeatureFlagChecker) *Service {
	return &Service{
		repo:         repo,
		featureFlags: featureFlags,
	}
}

func (s *Service) CreateProperty(
	ctx context.Context,
	userID int64,
	input dto.CreatePropertyRequest,
) (dto.PropertyResponse, error) {
	if err := s.ensureEnabled(ctx); err != nil {
		return dto.PropertyResponse{}, err
	}

	normalized := normalizeCreatePropertyRequest(input)
	if err := validateCreatePropertyRequest(normalized); err != nil {
		return dto.PropertyResponse{}, err
	}

	property, err := s.repo.CreateProperty(ctx, userID, normalized)
	if err != nil {
		return dto.PropertyResponse{}, fmt.Errorf("create property: %w", err)
	}

	return toPropertyResponse(property), nil
}

func (s *Service) ListProperties(ctx context.Context, userID int64) (dto.PropertyListResponse, error) {
	if err := s.ensureEnabled(ctx); err != nil {
		return dto.PropertyListResponse{}, err
	}

	properties, err := s.repo.ListPropertiesByUser(ctx, userID)
	if err != nil {
		return dto.PropertyListResponse{}, fmt.Errorf("list properties: %w", err)
	}

	items := make([]dto.PropertyResponse, 0, len(properties))
	for _, property := range properties {
		items = append(items, toPropertyResponse(property))
	}

	return dto.PropertyListResponse{Items: items}, nil
}

func (s *Service) GetProperty(ctx context.Context, userID int64, propertyID string) (dto.PropertyResponse, error) {
	if err := s.ensureEnabled(ctx); err != nil {
		return dto.PropertyResponse{}, err
	}

	if _, err := uuid.Parse(strings.TrimSpace(propertyID)); err != nil {
		return dto.PropertyResponse{}, ValidationError{Items: []FieldError{{
			Field:   "id",
			Message: "id must be a valid UUID",
		}}}
	}

	property, err := s.repo.GetPropertyByIDForUser(ctx, propertyID, userID)
	if err != nil {
		if errors.Is(err, repository.ErrPropertyNotFound) {
			return dto.PropertyResponse{}, ErrPropertyNotFound
		}
		return dto.PropertyResponse{}, fmt.Errorf("get property: %w", err)
	}

	return toPropertyResponse(property), nil
}

func (s *Service) GeneratePlan(
	ctx context.Context,
	userID int64,
	propertyID string,
) (dto.GenerateMaintenancePlanResponse, error) {
	if err := s.ensureEnabled(ctx); err != nil {
		return dto.GenerateMaintenancePlanResponse{}, err
	}

	if _, err := uuid.Parse(strings.TrimSpace(propertyID)); err != nil {
		return dto.GenerateMaintenancePlanResponse{}, ValidationError{Items: []FieldError{{
			Field:   "id",
			Message: "id must be a valid UUID",
		}}}
	}

	property, err := s.repo.GetPropertyByIDForUser(ctx, propertyID, userID)
	if err != nil {
		if errors.Is(err, repository.ErrPropertyNotFound) {
			return dto.GenerateMaintenancePlanResponse{}, ErrPropertyNotFound
		}
		return dto.GenerateMaintenancePlanResponse{}, fmt.Errorf("get property for generation: %w", err)
	}

	currentTasks, err := s.repo.ListTasksByProperty(ctx, property.ID)
	if err != nil {
		return dto.GenerateMaintenancePlanResponse{}, fmt.Errorf("list tasks before generation: %w", err)
	}

	existingByType := make(map[string]model.MaintenanceTask, len(currentTasks))
	for _, task := range currentTasks {
		existingByType[task.TaskType] = task
	}

	now := time.Now().UTC()
	rules := buildMaintenanceRules(property, now)
	for _, rule := range rules {
		var lastCompleted *time.Time
		if existing, ok := existingByType[rule.TaskType]; ok && existing.LastCompletedAt != nil {
			lastCompleted = existing.LastCompletedAt
		}

		base := now
		if lastCompleted != nil {
			base = lastCompleted.UTC()
		}

		nextDueAt := addInterval(base, rule.IntervalMonths)
		task, upsertErr := s.repo.UpsertTask(ctx, model.UpsertMaintenanceTask{
			PropertyID:                property.ID,
			TaskType:                  rule.TaskType,
			RecommendedIntervalMonths: rule.IntervalMonths,
			LastCompletedAt:           lastCompleted,
			NextDueAt:                 nextDueAt,
		})
		if upsertErr != nil {
			return dto.GenerateMaintenancePlanResponse{}, fmt.Errorf("upsert task %s: %w", rule.TaskType, upsertErr)
		}
		existingByType[task.TaskType] = task
	}

	tasks, err := s.repo.ListTasksByProperty(ctx, property.ID)
	if err != nil {
		return dto.GenerateMaintenancePlanResponse{}, fmt.Errorf("list tasks after generation: %w", err)
	}

	responses := s.toTaskResponses(tasks, now)
	return dto.GenerateMaintenancePlanResponse{
		Property:      toPropertyResponse(property),
		GeneratedTask: len(rules),
		Tasks:         responses,
	}, nil
}

func (s *Service) ListTasks(
	ctx context.Context,
	userID int64,
	propertyID string,
) (dto.MaintenanceTaskListResponse, error) {
	if err := s.ensureEnabled(ctx); err != nil {
		return dto.MaintenanceTaskListResponse{}, err
	}

	if _, err := uuid.Parse(strings.TrimSpace(propertyID)); err != nil {
		return dto.MaintenanceTaskListResponse{}, ValidationError{Items: []FieldError{{
			Field:   "id",
			Message: "id must be a valid UUID",
		}}}
	}

	if _, err := s.repo.GetPropertyByIDForUser(ctx, propertyID, userID); err != nil {
		if errors.Is(err, repository.ErrPropertyNotFound) {
			return dto.MaintenanceTaskListResponse{}, ErrPropertyNotFound
		}
		return dto.MaintenanceTaskListResponse{}, fmt.Errorf("verify property ownership: %w", err)
	}

	tasks, err := s.repo.ListTasksByProperty(ctx, propertyID)
	if err != nil {
		return dto.MaintenanceTaskListResponse{}, fmt.Errorf("list tasks: %w", err)
	}

	return dto.MaintenanceTaskListResponse{
		Items: s.toTaskResponses(tasks, time.Now().UTC()),
	}, nil
}

func (s *Service) CompleteTask(
	ctx context.Context,
	userID int64,
	taskID string,
	completedAt *time.Time,
) (dto.CompleteMaintenanceTaskResponse, error) {
	if err := s.ensureEnabled(ctx); err != nil {
		return dto.CompleteMaintenanceTaskResponse{}, err
	}

	if _, err := uuid.Parse(strings.TrimSpace(taskID)); err != nil {
		return dto.CompleteMaintenanceTaskResponse{}, ValidationError{Items: []FieldError{{
			Field:   "task_id",
			Message: "task_id must be a valid UUID",
		}}}
	}

	task, err := s.repo.GetTaskByIDForUser(ctx, taskID, userID)
	if err != nil {
		if errors.Is(err, repository.ErrTaskNotFound) {
			return dto.CompleteMaintenanceTaskResponse{}, ErrTaskNotFound
		}
		return dto.CompleteMaintenanceTaskResponse{}, fmt.Errorf("get task for completion: %w", err)
	}

	completionTime := time.Now().UTC()
	if completedAt != nil {
		completionTime = completedAt.UTC()
	}
	nextDueAt := addInterval(completionTime, task.RecommendedIntervalMonths)

	updated, err := s.repo.CompleteTask(ctx, taskID, completionTime, nextDueAt)
	if err != nil {
		if errors.Is(err, repository.ErrTaskNotFound) {
			return dto.CompleteMaintenanceTaskResponse{}, ErrTaskNotFound
		}
		return dto.CompleteMaintenanceTaskResponse{}, fmt.Errorf("complete task: %w", err)
	}

	items := s.toTaskResponses([]model.MaintenanceTask{updated}, time.Now().UTC())
	return dto.CompleteMaintenanceTaskResponse{Task: items[0]}, nil
}

func (s *Service) ensureEnabled(ctx context.Context) error {
	if s.featureFlags == nil {
		return nil
	}

	enabled, err := s.featureFlags.IsEnabled(ctx, "ai_maintenance_planner")
	if err != nil {
		return ErrPlannerDisabled
	}
	if !enabled {
		return ErrPlannerDisabled
	}
	return nil
}

type maintenanceRule struct {
	TaskType       string
	Title          string
	Description    string
	IntervalMonths int
	CategorySlug   string
}

func buildMaintenanceRules(property model.PropertyProfile, now time.Time) []maintenanceRule {
	rules := baseRulesForPropertyType(property.PropertyType)
	if property.YearBuilt != nil {
		age := now.Year() - *property.YearBuilt
		if age > 20 {
			rules = upsertRule(rules, maintenanceRule{
				TaskType:       "plumbing_inspection",
				Title:          "Plumbing inspection",
				Description:    "Older properties benefit from more frequent plumbing checks.",
				IntervalMonths: 6,
				CategorySlug:   "plumbing",
			})
		}
		if age > 40 {
			rules = upsertRule(rules, maintenanceRule{
				TaskType:       "plumbing_inspection",
				Title:          "Plumbing inspection",
				Description:    "Older properties benefit from more frequent plumbing checks.",
				IntervalMonths: 4,
				CategorySlug:   "plumbing",
			})
		}
	}

	location := strings.ToLower(strings.TrimSpace(property.Location))
	if isCoastalLocation(location) {
		rules = upsertRule(rules, maintenanceRule{
			TaskType:       "corrosion_inspection",
			Title:          "Corrosion inspection",
			Description:    "Coastal conditions can accelerate corrosion on exposed fixtures.",
			IntervalMonths: 12,
			CategorySlug:   "handyman",
		})
	}

	sort.Slice(rules, func(i, j int) bool {
		if rules[i].IntervalMonths == rules[j].IntervalMonths {
			return rules[i].TaskType < rules[j].TaskType
		}
		return rules[i].IntervalMonths < rules[j].IntervalMonths
	})

	return rules
}

func baseRulesForPropertyType(propertyType string) []maintenanceRule {
	switch strings.ToLower(strings.TrimSpace(propertyType)) {
	case "apartment":
		return []maintenanceRule{
			{
				TaskType:       "air_conditioner_service",
				Title:          "Air conditioner service",
				Description:    "Keep cooling efficient and reduce breakdown risk.",
				IntervalMonths: 12,
				CategorySlug:   "appliance-repair",
			},
			{
				TaskType:       "smoke_alarm_test",
				Title:          "Smoke alarm test",
				Description:    "Test alarms and replace batteries where needed.",
				IntervalMonths: 6,
				CategorySlug:   "electrical",
			},
			{
				TaskType:       "pest_inspection",
				Title:          "Pest inspection",
				Description:    "Prevent hidden pest issues from escalating.",
				IntervalMonths: 12,
				CategorySlug:   "pest-control",
			},
			{
				TaskType:       "hot_water_system_check",
				Title:          "Hot water system check",
				Description:    "Inspect system health before faults cause outages.",
				IntervalMonths: 12,
				CategorySlug:   "plumbing",
			},
		}
	default:
		return []maintenanceRule{
			{
				TaskType:       "gutter_cleaning",
				Title:          "Gutter cleaning",
				Description:    "Clear blockages to avoid overflow and water damage.",
				IntervalMonths: 6,
				CategorySlug:   "roof-repair",
			},
			{
				TaskType:       "roof_inspection",
				Title:          "Roof inspection",
				Description:    "Check roof condition before minor issues become major repairs.",
				IntervalMonths: 12,
				CategorySlug:   "roof-repair",
			},
			{
				TaskType:       "pest_inspection",
				Title:          "Pest inspection",
				Description:    "Identify and prevent pest damage early.",
				IntervalMonths: 12,
				CategorySlug:   "pest-control",
			},
			{
				TaskType:       "hot_water_system_check",
				Title:          "Hot water system check",
				Description:    "Routine system checks reduce breakdown risk.",
				IntervalMonths: 12,
				CategorySlug:   "plumbing",
			},
			{
				TaskType:       "smoke_alarm_test",
				Title:          "Smoke alarm test",
				Description:    "Verify alarms are functional and compliant.",
				IntervalMonths: 6,
				CategorySlug:   "electrical",
			},
		}
	}
}

func upsertRule(rules []maintenanceRule, candidate maintenanceRule) []maintenanceRule {
	for index := range rules {
		if rules[index].TaskType == candidate.TaskType {
			rules[index] = candidate
			return rules
		}
	}
	return append(rules, candidate)
}

func isCoastalLocation(location string) bool {
	if location == "" {
		return false
	}

	keywords := []string{
		"coast",
		"beach",
		"wollongong",
		"newcastle",
		"bondi",
		"manly",
		"cronulla",
		"coogee",
		"shellharbour",
		"central coast",
	}
	for _, keyword := range keywords {
		if strings.Contains(location, keyword) {
			return true
		}
	}
	return false
}

func addInterval(base time.Time, months int) time.Time {
	return base.UTC().AddDate(0, months, 0)
}

func toPropertyResponse(property model.PropertyProfile) dto.PropertyResponse {
	return dto.PropertyResponse{
		ID:           property.ID,
		UserID:       property.UserID,
		PropertyType: property.PropertyType,
		Bedrooms:     property.Bedrooms,
		Bathrooms:    property.Bathrooms,
		YearBuilt:    property.YearBuilt,
		Location:     property.Location,
		CreatedAt:    property.CreatedAt.UTC().Format(timestampLayout),
		UpdatedAt:    property.UpdatedAt.UTC().Format(timestampLayout),
	}
}

func (s *Service) toTaskResponses(
	tasks []model.MaintenanceTask,
	now time.Time,
) []dto.MaintenanceTaskResponse {
	metadata := ruleMetadataMap()
	items := make([]dto.MaintenanceTaskResponse, 0, len(tasks))
	for _, task := range tasks {
		meta, ok := metadata[task.TaskType]
		if !ok {
			meta = maintenanceRule{
				TaskType:       task.TaskType,
				Title:          strings.ReplaceAll(task.TaskType, "_", " "),
				Description:    "Recurring maintenance task",
				CategorySlug:   "",
				IntervalMonths: task.RecommendedIntervalMonths,
			}
		}

		response := dto.MaintenanceTaskResponse{
			ID:                        task.ID,
			PropertyID:                task.PropertyID,
			TaskType:                  task.TaskType,
			TaskTitle:                 meta.Title,
			TaskDescription:           meta.Description,
			RecommendedIntervalMonths: task.RecommendedIntervalMonths,
			NextDueAt:                 task.NextDueAt.UTC().Format(timestampLayout),
			Status:                    taskStatus(task, now),
			CategorySlug:              meta.CategorySlug,
			CreatedAt:                 task.CreatedAt.UTC().Format(timestampLayout),
			UpdatedAt:                 task.UpdatedAt.UTC().Format(timestampLayout),
		}
		if task.LastCompletedAt != nil {
			response.LastCompletedAt = task.LastCompletedAt.UTC().Format(timestampLayout)
		}

		items = append(items, response)
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].NextDueAt < items[j].NextDueAt
	})
	return items
}

func ruleMetadataMap() map[string]maintenanceRule {
	rules := append(baseRulesForPropertyType("house"), baseRulesForPropertyType("apartment")...)
	rules = append(rules,
		maintenanceRule{
			TaskType:       "plumbing_inspection",
			Title:          "Plumbing inspection",
			Description:    "Inspection focused on aging pipes and fixtures.",
			CategorySlug:   "plumbing",
			IntervalMonths: 6,
		},
		maintenanceRule{
			TaskType:       "corrosion_inspection",
			Title:          "Corrosion inspection",
			Description:    "Check exposed systems for moisture or salt-air corrosion.",
			CategorySlug:   "handyman",
			IntervalMonths: 12,
		},
	)

	result := make(map[string]maintenanceRule, len(rules))
	for _, rule := range rules {
		result[rule.TaskType] = rule
	}
	return result
}

func taskStatus(task model.MaintenanceTask, now time.Time) string {
	nowUTC := now.UTC()
	if task.NextDueAt.Before(nowUTC) {
		return "overdue"
	}
	if task.LastCompletedAt != nil {
		return "completed"
	}
	return "upcoming"
}
