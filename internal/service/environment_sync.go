package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/repository"
	"gorm.io/gorm"
)

// EnvironmentSyncPlan describes the difference between a source and target environment.
type EnvironmentSyncPlan struct {
	SourceEnvironment string                    `json:"source_environment"`
	TargetEnvironment string                    `json:"target_environment"`
	Summary           EnvironmentSyncSummary    `json:"summary"`
	Conflicts         []EnvironmentSyncResource `json:"conflicts"`
	Configs           []EnvironmentSyncResource `json:"configs"`
	Strategies        []EnvironmentSyncResource `json:"strategies"`
}

type EnvironmentSyncSummary struct {
	Total     int `json:"total"`
	Created   int `json:"created"`
	Updated   int `json:"updated"`
	Unchanged int `json:"unchanged"`
	Conflict  int `json:"conflict"`
}

type EnvironmentSyncResource struct {
	Resource string          `json:"resource"`
	Key      string          `json:"key"`
	Name     string          `json:"name"`
	Action   string          `json:"action"`
	Source   json.RawMessage `json:"source"`
	Target   json.RawMessage `json:"target,omitempty"`
	Changes  []FieldChange   `json:"changes"`
}

type FieldChange struct {
	Field  string          `json:"field"`
	Source json.RawMessage `json:"source"`
	Target json.RawMessage `json:"target,omitempty"`
	Kind   string          `json:"kind"`
}

type syncSnapshot struct {
	CreatedConfigIDs   []uuid.UUID           `json:"created_config_ids"`
	CreatedStrategyIDs []uuid.UUID           `json:"created_strategy_ids"`
	ConfigItems        []configItemSnapshot  `json:"config_items"`
	Strategies         []releaseStrategySnap `json:"strategies"`
}

type configItemSnapshot struct {
	ID           uuid.UUID  `json:"id"`
	DefaultValue string     `json:"default_value"`
	ValueType    string     `json:"value_type"`
	Status       string     `json:"status"`
	Constraints  model.JSON `json:"constraints"`
}

type releaseStrategySnap struct {
	ID         uuid.UUID                 `json:"id"`
	Priority   int                       `json:"priority"`
	Rollout    int                       `json:"rollout_percentage"`
	Enabled    bool                      `json:"enabled"`
	HashSalt   string                    `json:"hash_salt"`
	StartTime  *time.Time                `json:"start_time"`
	EndTime    *time.Time                `json:"end_time"`
	Conditions []model.StrategyCondition `json:"conditions"`
	Overrides  []model.StrategyOverride  `json:"overrides"`
	Whitelists []model.Whitelist         `json:"whitelists"`
}

func (s *environmentService) PreviewSync(projectID uuid.UUID, sourceEnvironment, targetEnvironment string, configItemIDs []uuid.UUID) (*EnvironmentSyncPlan, error) {
	_, _, plan, _, err := s.loadSyncState(s.repo, projectID, sourceEnvironment, targetEnvironment, configItemIDs)
	return plan, err
}

func (s *environmentService) SyncWithOptions(projectID uuid.UUID, sourceEnvironment, targetEnvironment string, configItemIDs []uuid.UUID, userID uuid.UUID, force bool) (*EnvironmentSyncResult, error) {
	if err := s.validateSyncEnvironments(projectID, sourceEnvironment, targetEnvironment); err != nil {
		return nil, err
	}
	result := &EnvironmentSyncResult{SourceEnvironment: sourceEnvironment, TargetEnvironment: targetEnvironment}
	err := s.repo.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.New(tx)
		sourceStrategies, sourceItems, plan, snapshot, err := s.loadSyncState(txRepo, projectID, sourceEnvironment, targetEnvironment, configItemIDs)
		if err != nil {
			return err
		}
		if plan.Summary.Conflict > 0 && !force {
			payload, marshalErr := json.Marshal(plan.Conflicts)
			if marshalErr != nil {
				return marshalErr
			}
			return fmt.Errorf("%w: %s", ErrConflict, string(payload))
		}
		record := model.EnvironmentSyncRecord{
			ProjectID:         projectID,
			SourceEnvironment: sourceEnvironment,
			TargetEnvironment: targetEnvironment,
			CreatedCount:      plan.Summary.Created,
			UpdatedCount:      plan.Summary.Updated,
			Status:            "applied",
			Snapshot:          model.RawJSON(mustJSON(snapshot)),
			InitiatedBy:       userID,
		}
		if err := tx.Create(&record).Error; err != nil {
			return err
		}
		result.SyncID = record.ID
		if err := applyConfigItems(txRepo, projectID, sourceEnvironment, targetEnvironment, sourceItems, snapshot, userID); err != nil {
			return err
		}
		if err := applyStrategies(tx, txRepo, projectID, sourceStrategies, targetEnvironment, snapshot, userID); err != nil {
			return err
		}
		result.Created = plan.Summary.Created
		result.Updated = plan.Summary.Updated
		return tx.Model(&record).Updates(map[string]interface{}{
			"created_count": result.Created,
			"updated_count": result.Updated,
			"snapshot":      model.RawJSON(mustJSON(snapshot)),
			"status":        "applied",
		}).Error
	})
	if err != nil {
		return nil, err
	}
	s.invalidateSourceAndTargetCaches(projectID)
	return result, nil
}

func (s *environmentService) loadSyncState(txRepo *repository.Repository, projectID uuid.UUID, sourceEnvironment, targetEnvironment string, configItemIDs []uuid.UUID) ([]model.ReleaseStrategy, []model.ConfigItem, *EnvironmentSyncPlan, *syncSnapshot, error) {
	if err := s.validateSyncEnvironments(projectID, sourceEnvironment, targetEnvironment); err != nil {
		return nil, nil, nil, nil, err
	}
	allStrategies, _, err := txRepo.ReleaseStrategy.ListByProject(projectID, 1, 1000)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	sourceStrategies := make([]model.ReleaseStrategy, 0)
	targetStrategies := make([]model.ReleaseStrategy, 0)
	for _, strategy := range allStrategies {
		if strategy.Environment == sourceEnvironment {
			sourceStrategies = append(sourceStrategies, strategy)
		} else if strategy.Environment == targetEnvironment {
			targetStrategies = append(targetStrategies, strategy)
		}
	}
	if len(sourceStrategies) == 0 {
		return nil, nil, nil, nil, fmt.Errorf("%w: no release strategies found in source environment", ErrNotFound)
	}

	sourceItems, err := collectSourceConfigItems(txRepo, sourceStrategies, configItemIDs)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	if len(sourceItems) == 0 {
		return nil, nil, nil, nil, fmt.Errorf("%w: no config items found in source environment", ErrNotFound)
	}

	plan := &EnvironmentSyncPlan{SourceEnvironment: sourceEnvironment, TargetEnvironment: targetEnvironment}
	snapshot := &syncSnapshot{CreatedConfigIDs: []uuid.UUID{}, CreatedStrategyIDs: []uuid.UUID{}}
	for _, item := range sourceItems {
		existing, lookupErr := txRepo.ConfigItem.GetByKey(projectID, item.Key)
		if lookupErr != nil && !errors.Is(lookupErr, gorm.ErrRecordNotFound) {
			return nil, nil, nil, nil, lookupErr
		}
		if existing != nil && errors.Is(lookupErr, gorm.ErrRecordNotFound) {
			existing = nil
		}
		resource := EnvironmentSyncResource{Resource: "config_item", Key: item.Key, Name: item.Key, Source: mustJSON(configPayload(item))}
		if existing == nil {
			resource.Action = "create"
			plan.Summary.Created++
			snapshot.CreatedConfigIDs = append(snapshot.CreatedConfigIDs, item.ID)
		} else {
			snapshot.ConfigItems = append(snapshot.ConfigItems, configItemSnapshot{
				ID: existing.ID, DefaultValue: existing.DefaultValue, ValueType: existing.ValueType,
				Status: existing.Status, Constraints: existing.Constraints,
			})
			resource.Target = mustJSON(configPayload(*existing))
			resource.Changes = diffFields(configPayload(item), configPayload(*existing))
			if len(resource.Changes) == 0 {
				resource.Action = "unchanged"
				plan.Summary.Unchanged++
			} else {
				resource.Action = "update"
				plan.Summary.Updated++
				if existing.Status == "published" {
					resource.Action = "conflict"
					plan.Summary.Conflict++
				}
			}
		}
		plan.Summary.Total++
		plan.Configs = append(plan.Configs, resource)
		if resource.Action == "conflict" {
			plan.Conflicts = append(plan.Conflicts, resource)
		}
	}

	for _, strategy := range sourceStrategies {
		existing := findStrategy(targetStrategies, strategy.ConfigGroupID, strategy.Name)
		resource := EnvironmentSyncResource{Resource: "release_strategy", Key: strategy.Name, Name: strategy.Name, Source: mustJSON(strategyPayload(strategy))}
		if existing == nil {
			resource.Action = "create"
			plan.Summary.Created++
			snapshot.CreatedStrategyIDs = append(snapshot.CreatedStrategyIDs, strategy.ID)
		} else {
			snapshot.Strategies = append(snapshot.Strategies, strategySnapshot(*existing))
			resource.Target = mustJSON(strategyPayload(*existing))
			resource.Changes = diffFields(strategyPayload(strategy), strategyPayload(*existing))
			if len(resource.Changes) == 0 {
				resource.Action = "unchanged"
				plan.Summary.Unchanged++
			} else if hasSemanticDiff(existing, &strategy) {
				resource.Action = "conflict"
				plan.Summary.Conflict++
			} else {
				resource.Action = "update"
				plan.Summary.Updated++
			}
		}
		plan.Summary.Total++
		plan.Strategies = append(plan.Strategies, resource)
		if resource.Action == "conflict" {
			plan.Conflicts = append(plan.Conflicts, resource)
		}
	}
	return sourceStrategies, sourceItems, plan, snapshot, nil
}

func (s *environmentService) validateSyncEnvironments(projectID uuid.UUID, sourceEnvironment, targetEnvironment string) error {
	if sourceEnvironment == "" || targetEnvironment == "" {
		return fmt.Errorf("%w: source_environment and target_environment are required", ErrInvalidParam)
	}
	if sourceEnvironment == targetEnvironment {
		return fmt.Errorf("%w: source and target environment cannot be identical", ErrInvalidParam)
	}
	if _, err := s.repo.Environment.GetByCode(projectID, sourceEnvironment); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%w: source environment does not exist", ErrNotFound)
		}
		return err
	}
	if _, err := s.repo.Environment.GetByCode(projectID, targetEnvironment); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%w: target environment does not exist", ErrNotFound)
		}
		return err
	}
	return nil
}

func collectSourceConfigItems(txRepo *repository.Repository, strategies []model.ReleaseStrategy, selectedIDs []uuid.UUID) ([]model.ConfigItem, error) {
	selected := make(map[uuid.UUID]bool, len(selectedIDs))
	for _, id := range selectedIDs {
		selected[id] = true
	}
	seenKeys := make(map[string]bool)
	seenIDs := make(map[uuid.UUID]bool)
	items := make([]model.ConfigItem, 0)
	for _, strategy := range strategies {
		groupItems, _, err := txRepo.ConfigItem.ListByGroup(strategy.ConfigGroupID, 1, 1000)
		if err != nil {
			return nil, err
		}
		for _, item := range groupItems {
			if len(selectedIDs) > 0 && !selected[item.ID] {
				continue
			}
			if seenKeys[item.Key] || seenIDs[item.ID] {
				continue
			}
			seenKeys[item.Key] = true
			seenIDs[item.ID] = true
			items = append(items, item)
		}
	}
	return items, nil
}

func applyConfigItems(txRepo *repository.Repository, projectID uuid.UUID, sourceEnvironment, targetEnvironment string, sourceItems []model.ConfigItem, snapshot *syncSnapshot, userID uuid.UUID) error {
	snapshot.CreatedConfigIDs = make([]uuid.UUID, 0, len(sourceItems))
	for _, item := range sourceItems {
		existing, lookupErr := txRepo.ConfigItem.GetByKey(projectID, item.Key)
		if lookupErr != nil && !errors.Is(lookupErr, gorm.ErrRecordNotFound) {
			return lookupErr
		}
		if existing == nil || errors.Is(lookupErr, gorm.ErrRecordNotFound) {
			newItem := item
			newItem.ID = uuid.Nil
			newItem.CreatedAt = time.Time{}
			newItem.UpdatedAt = time.Time{}
			newItem.DeletedAt = gorm.DeletedAt{}
			newItem.Status = "published"
			if err := txRepo.ConfigItem.Create(&newItem); err != nil {
				return err
			}
			existing = &newItem
			snapshot.CreatedConfigIDs = append(snapshot.CreatedConfigIDs, existing.ID)
		} else {
			existing.DefaultValue = item.DefaultValue
			existing.ValueType = item.ValueType
			existing.Constraints = item.Constraints
			existing.Status = "published"
			if err := txRepo.ConfigItem.Update(existing); err != nil {
				return err
			}
		}
		versionNumber, err := txRepo.ConfigVersion.GetVersionNumber(existing.ID)
		if err != nil {
			return err
		}
		if err := txRepo.ConfigVersion.Create(&model.ConfigVersion{
			ConfigItemID:  existing.ID,
			VersionNumber: versionNumber + 1,
			Value:         item.DefaultValue,
			ChangeType:    "env_sync",
			ChangeDiff:    model.JSON{"source_environment": sourceEnvironment, "target_environment": targetEnvironment, "sync": true},
			PublishedBy:   userID,
			PublishedAt:   time.Now(),
		}); err != nil {
			return err
		}
	}
	return nil
}

func applyStrategies(tx *gorm.DB, txRepo *repository.Repository, projectID uuid.UUID, sourceStrategies []model.ReleaseStrategy, targetEnvironment string, snapshot *syncSnapshot, userID uuid.UUID) error {
	snapshot.CreatedStrategyIDs = make([]uuid.UUID, 0, len(sourceStrategies))
	for _, source := range sourceStrategies {
		var existing model.ReleaseStrategy
		err := tx.Where("project_id = ? AND config_group_id = ? AND environment = ? AND name = ?", projectID, source.ConfigGroupID, targetEnvironment, source.Name).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			target := source
			target.ID = uuid.Nil
			target.CreatedAt = time.Time{}
			target.UpdatedAt = time.Time{}
			target.DeletedAt = gorm.DeletedAt{}
			target.Environment = targetEnvironment
			target.CreatedBy = userID
			target.Conditions = cloneConditions(source.Conditions)
			target.Overrides = cloneOverrides(source.Overrides)
			target.Whitelists = cloneWhitelists(source.Whitelists)
			if err := tx.Create(&target).Error; err != nil {
				return err
			}
			snapshot.CreatedStrategyIDs = append(snapshot.CreatedStrategyIDs, target.ID)
			continue
		}
		if err != nil {
			return err
		}
		existing.Priority = source.Priority
		existing.RolloutPercentage = source.RolloutPercentage
		existing.Enabled = source.Enabled
		existing.HashSalt = source.HashSalt
		existing.StartTime = source.StartTime
		existing.EndTime = source.EndTime
		if err := txRepo.ReleaseStrategy.Update(&existing); err != nil {
			return err
		}
		if err := txRepo.ReleaseStrategy.ReplaceConditions(existing.ID, cloneConditions(source.Conditions)); err != nil {
			return err
		}
		if err := txRepo.ReleaseStrategy.ReplaceOverrides(existing.ID, cloneOverrides(source.Overrides)); err != nil {
			return err
		}
		if err := txRepo.ReleaseStrategy.ReplaceWhitelists(existing.ID, cloneWhitelists(source.Whitelists)); err != nil {
			return err
		}
	}
	return nil
}

func findStrategy(strategies []model.ReleaseStrategy, configGroupID uuid.UUID, name string) *model.ReleaseStrategy {
	for i := range strategies {
		if strategies[i].ConfigGroupID == configGroupID && strategies[i].Name == name {
			return &strategies[i]
		}
	}
	return nil
}

func configPayload(item model.ConfigItem) map[string]interface{} {
	return map[string]interface{}{
		"default_value": item.DefaultValue,
		"value_type":    item.ValueType,
		"description":   item.Description,
		"constraints":   item.Constraints,
		"tags":          item.Tags,
		"status":        item.Status,
	}
}

func strategyPayload(strategy model.ReleaseStrategy) map[string]interface{} {
	return map[string]interface{}{
		"name":               strategy.Name,
		"priority":           strategy.Priority,
		"rollout_percentage": strategy.RolloutPercentage,
		"enabled":            strategy.Enabled,
		"hash_salt":          strategy.HashSalt,
		"start_time":         strategy.StartTime,
		"end_time":           strategy.EndTime,
		"conditions":         strategy.Conditions,
		"overrides":          strategy.Overrides,
		"whitelists":         strategy.Whitelists,
	}
}

func diffFields(source, target map[string]interface{}) []FieldChange {
	keys := make([]string, 0, len(source))
	for key := range source {
		keys = append(keys, key)
	}
	changes := make([]FieldChange, 0)
	for _, key := range keys {
		sourceValue := mustJSON(source[key])
		targetValue := mustJSON(target[key])
		if string(sourceValue) == string(targetValue) {
			continue
		}
		kind := "update"
		if isEmptyValue(source[key]) {
			kind = "removed"
		} else if isEmptyValue(target[key]) {
			kind = "added"
		}
		changes = append(changes, FieldChange{Field: key, Source: sourceValue, Target: targetValue, Kind: kind})
	}
	return changes
}

func isEmptyValue(value interface{}) bool {
	return value == nil || value == "" || reflect.DeepEqual(value, []interface{}{})
}

func hasSemanticDiff(existing, source *model.ReleaseStrategy) bool {
	return !sameStrategyChildren(existing.Conditions, source.Conditions) ||
		!sameStrategyChildren(existing.Overrides, source.Overrides) ||
		!sameStrategyChildren(existing.Whitelists, source.Whitelists)
}

func sameStrategyChildren[T any](left, right []T) bool {
	if len(left) != len(right) {
		return false
	}
	leftPayload := mustJSON(left)
	rightPayload := mustJSON(right)
	var leftValue, rightValue interface{}
	if json.Unmarshal(leftPayload, &leftValue) != nil || json.Unmarshal(rightPayload, &rightValue) != nil {
		return false
	}
	return reflect.DeepEqual(normalizeOrder(leftValue), normalizeOrder(rightValue))
}

func normalizeOrder(value interface{}) interface{} {
	switch typed := value.(type) {
	case []interface{}:
		normalized := make([]interface{}, 0, len(typed))
		for _, item := range typed {
			normalized = append(normalized, normalizeOrder(item))
		}
		return normalized
	case map[string]interface{}:
		normalized := make(map[string]interface{}, len(typed))
		for key, item := range typed {
			if key == "id" || key == "created_at" || key == "updated_at" || key == "deleted_at" || key == "strategy_id" {
				continue
			}
			normalized[key] = normalizeOrder(item)
		}
		return normalized
	default:
		return value
	}
}

func cloneConditions(items []model.StrategyCondition) []model.StrategyCondition {
	result := make([]model.StrategyCondition, 0, len(items))
	for _, item := range items {
		item.ID = uuid.Nil
		item.CreatedAt = time.Time{}
		item.UpdatedAt = time.Time{}
		item.DeletedAt = gorm.DeletedAt{}
		result = append(result, item)
	}
	return result
}

func cloneOverrides(items []model.StrategyOverride) []model.StrategyOverride {
	result := make([]model.StrategyOverride, 0, len(items))
	for _, item := range items {
		item.ID = uuid.Nil
		item.CreatedAt = time.Time{}
		item.UpdatedAt = time.Time{}
		item.DeletedAt = gorm.DeletedAt{}
		result = append(result, item)
	}
	return result
}

func cloneWhitelists(items []model.Whitelist) []model.Whitelist {
	result := make([]model.Whitelist, 0, len(items))
	for _, item := range items {
		item.ID = uuid.Nil
		item.CreatedAt = time.Time{}
		item.UpdatedAt = time.Time{}
		item.DeletedAt = gorm.DeletedAt{}
		result = append(result, item)
	}
	return result
}

func mustJSON(value interface{}) json.RawMessage {
	payload, err := json.Marshal(value)
	if err != nil {
		return json.RawMessage(`null`)
	}
	return payload
}

func strategySnapshot(strategy model.ReleaseStrategy) releaseStrategySnap {
	return releaseStrategySnap{
		ID: strategy.ID, Priority: strategy.Priority, Rollout: strategy.RolloutPercentage, Enabled: strategy.Enabled,
		HashSalt: strategy.HashSalt, StartTime: strategy.StartTime, EndTime: strategy.EndTime,
		Conditions: append([]model.StrategyCondition(nil), strategy.Conditions...),
		Overrides:  append([]model.StrategyOverride(nil), strategy.Overrides...),
		Whitelists: append([]model.Whitelist(nil), strategy.Whitelists...),
	}
}

func (s *environmentService) GetSyncRecord(syncRecordID uuid.UUID) (*model.EnvironmentSyncRecord, error) {
	var record model.EnvironmentSyncRecord
	if err := s.repo.DB().First(&record, "id = ?", syncRecordID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &record, nil
}

func (s *environmentService) ListSyncRecords(projectID uuid.UUID, page, pageSize int) ([]model.EnvironmentSyncRecord, int64, error) {
	var records []model.EnvironmentSyncRecord
	var total int64
	query := s.repo.DB().Model(&model.EnvironmentSyncRecord{}).Where("project_id = ?", projectID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&records).Error
	return records, total, err
}

func (s *environmentService) RollbackSync(syncRecordID, userID uuid.UUID) (*EnvironmentSyncResult, error) {
	var record model.EnvironmentSyncRecord
	result := &EnvironmentSyncResult{}
	err := s.repo.Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&record, "id = ?", syncRecordID).Error; err != nil {
			return err
		}
		if record.Status != "applied" {
			return fmt.Errorf("%w: sync record is already rolled back", ErrInvalidStatus)
		}
		var snapshot syncSnapshot
		if err := json.Unmarshal(record.Snapshot, &snapshot); err != nil {
			return err
		}
		txRepo := repository.New(tx)
		for _, strategyID := range snapshot.CreatedStrategyIDs {
			var strategy model.ReleaseStrategy
			if err := tx.First(&strategy, "id = ?", strategyID).Error; err == nil {
				if err := tx.Where("project_id = ? AND environment = ?", strategy.ProjectID, strategy.Environment).Delete(&model.ReleaseStrategy{}, "id = ?", strategyID).Error; err != nil {
					return err
				}
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
		}
		for _, configID := range snapshot.CreatedConfigIDs {
			if err := txRepo.ConfigItem.Delete(configID); err != nil {
				return err
			}
		}
		for _, item := range snapshot.ConfigItems {
			var existing model.ConfigItem
			if err := tx.First(&existing, "id = ?", item.ID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					continue
				}
				return err
			}
			existing.DefaultValue = item.DefaultValue
			existing.ValueType = item.ValueType
			existing.Status = item.Status
			existing.Constraints = item.Constraints
			if err := txRepo.ConfigItem.Update(&existing); err != nil {
				return err
			}
			versionNumber, err := txRepo.ConfigVersion.GetVersionNumber(existing.ID)
			if err != nil {
				return err
			}
			if err := txRepo.ConfigVersion.Create(&model.ConfigVersion{
				ConfigItemID: existing.ID, VersionNumber: versionNumber + 1, Value: item.DefaultValue,
				ChangeType: "env_sync_rollback", PublishedBy: userID, PublishedAt: time.Now(),
				ChangeDiff: model.JSON{"sync_record_id": syncRecordID.String()},
			}); err != nil {
				return err
			}
		}
		for _, strategy := range snapshot.Strategies {
			var existing model.ReleaseStrategy
			if err := tx.First(&existing, "id = ?", strategy.ID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					continue
				}
				return err
			}
			existing.Priority = strategy.Priority
			existing.RolloutPercentage = strategy.Rollout
			existing.Enabled = strategy.Enabled
			existing.HashSalt = strategy.HashSalt
			existing.StartTime = strategy.StartTime
			existing.EndTime = strategy.EndTime
			if err := txRepo.ReleaseStrategy.Update(&existing); err != nil {
				return err
			}
			if err := txRepo.ReleaseStrategy.ReplaceConditions(existing.ID, strategy.Conditions); err != nil {
				return err
			}
			if err := txRepo.ReleaseStrategy.ReplaceOverrides(existing.ID, strategy.Overrides); err != nil {
				return err
			}
			if err := txRepo.ReleaseStrategy.ReplaceWhitelists(existing.ID, strategy.Whitelists); err != nil {
				return err
			}
		}
		result.SourceEnvironment = record.TargetEnvironment
		result.TargetEnvironment = record.SourceEnvironment
		result.SyncID = record.ID
		return tx.Model(&record).Update("status", "rolled_back").Error
	})
	if err != nil {
		return nil, err
	}
	s.invalidateSourceAndTargetCaches(record.ProjectID)
	return result, nil
}
