package service

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/cache"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/realtime"
	"github.com/yanhuang/yanhuang/internal/repository"
	"gorm.io/gorm"
)

// ConfigItemService 配置项服务接口
type ConfigItemService interface {
	Create(projectID, groupID uuid.UUID, key, valueType, defaultValue, description string, tags []string, constraints map[string]interface{}, userID uuid.UUID) (*model.ConfigItem, error)
	GetByID(id uuid.UUID) (*model.ConfigItem, error)
	Update(id uuid.UUID, value, description string, tags []string, constraints map[string]interface{}, userID uuid.UUID) (*model.ConfigItem, error)
	Delete(id uuid.UUID) error
	ListByGroup(groupID uuid.UUID, page, pageSize int) ([]model.ConfigItem, int64, error)
	ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.ConfigItem, int64, error)
	Search(projectID uuid.UUID, keyword string, page, pageSize int) ([]model.ConfigItem, int64, error)
	GetVersions(configItemID uuid.UUID, page, pageSize int) ([]model.ConfigVersion, int64, error)
	Rollback(configItemID uuid.UUID, versionID uuid.UUID, userID uuid.UUID) (*model.ConfigItem, error)
	Publish(configItemID uuid.UUID, userID uuid.UUID) (*model.ConfigItem, error)
	Archive(configItemID uuid.UUID, userID uuid.UUID) (*model.ConfigItem, error)
}

type configItemService struct {
	repo  *repository.Repository
	cache *cache.Cache
	hub   *realtime.Hub
}

func NewConfigItemService(repo *repository.Repository, c *cache.Cache, hub *realtime.Hub) ConfigItemService {
	return &configItemService{repo: repo, cache: c, hub: hub}
}

func (s *configItemService) Create(projectID, groupID uuid.UUID, key, valueType, defaultValue, description string, tags []string, constraints map[string]interface{}, userID uuid.UUID) (*model.ConfigItem, error) {
	if _, err := s.repo.Project.GetByID(projectID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	group, err := s.repo.ConfigGroup.GetByID(groupID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if group.ProjectID != projectID {
		return nil, fmt.Errorf("%w: config group does not belong to project", ErrInvalidParam)
	}

	if _, err := s.repo.ConfigItem.GetByKey(projectID, key); err == nil {
		return nil, ErrKeyAlreadyExists
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	if valueType != "number" && valueType != "string" && valueType != "boolean" {
		return nil, fmt.Errorf("%w: unsupported value_type", ErrInvalidParam)
	}

	if err := validateConfigValue(valueType, defaultValue, constraints); err != nil {
		return nil, err
	}

	item := &model.ConfigItem{
		ProjectID:    projectID,
		GroupID:      groupID,
		Key:          key,
		ValueType:    valueType,
		DefaultValue: defaultValue,
		Description:  description,
		Tags:         tags,
		Constraints:  model.JSON(constraints),
		Status:       "published",
		CreatedBy:    userID,
	}

	err = s.repo.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.New(tx)
		if err := txRepo.ConfigItem.Create(item); err != nil {
			return err
		}
		version := &model.ConfigVersion{
			ConfigItemID:  item.ID,
			VersionNumber: 1,
			Value:         defaultValue,
			ChangeType:    "create",
			ChangeDiff:    model.JSON{"new_value": defaultValue},
			PublishedBy:   userID,
			PublishedAt:   time.Now(),
		}
		return txRepo.ConfigVersion.Create(version)
	})
	if err != nil {
		return nil, err
	}
	notifyConfigMutation(s.repo, s.cache, s.hub, item.ProjectID, item.GroupID, item.Key, 1)

	return item, nil
}

func (s *configItemService) GetByID(id uuid.UUID) (*model.ConfigItem, error) {
	return s.repo.ConfigItem.GetByID(id)
}

// Update 提交配置项变更审批申请，审批通过后才会生效
func (s *configItemService) Update(id uuid.UUID, value, description string, tags []string, constraints map[string]interface{}, userID uuid.UUID) (*model.ConfigItem, error) {
	item, err := s.repo.ConfigItem.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if item.Status == "pending_review" {
		return nil, fmt.Errorf("%w: config item is pending review", ErrInvalidStatus)
	}

	if tags == nil {
		tags = item.Tags
	}
	effectiveConstraints := constraints
	if effectiveConstraints == nil {
		effectiveConstraints = map[string]interface{}(item.Constraints)
	}

	if err := validateConfigValue(item.ValueType, value, effectiveConstraints); err != nil {
		return nil, err
	}

	ticket := &model.ApprovalTicket{
		ProjectID: item.ProjectID,
		Type:      "config_publish",
		TargetID:  item.ID,
		TargetSnapshot: model.JSON{
			"key":         item.Key,
			"old_value":   item.DefaultValue,
			"value_type":  item.ValueType,
			"description": item.Description,
		},
		ChangeDiff: model.JSON{
			"old_value":       item.DefaultValue,
			"new_value":       value,
			"description":     description,
			"tags":            tags,
			"constraints":     effectiveConstraints,
			"previous_status": item.Status,
		},
		Environment:  "default",
		Status:       "pending",
		Priority:     "normal",
		SubmitterID:  userID,
		SubmitReason: description,
	}

	err = s.repo.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.New(tx)
		if err := txRepo.Approval.CreateTicket(ticket); err != nil {
			return err
		}
		return txRepo.ConfigItem.UpdateFields(id, map[string]interface{}{"status": "pending_review"})
	})
	if err != nil {
		return nil, err
	}

	item.Status = "pending_review"
	version, _ := s.repo.ConfigVersion.GetVersionNumber(item.ID)
	notifyConfigMutation(s.repo, s.cache, s.hub, item.ProjectID, item.GroupID, item.Key, version)
	return item, nil
}

func (s *configItemService) Delete(id uuid.UUID) error {
	item, err := s.repo.ConfigItem.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	version, _ := s.repo.ConfigVersion.GetVersionNumber(item.ID)
	if err := s.repo.ConfigItem.Delete(id); err != nil {
		return err
	}
	notifyConfigMutation(s.repo, s.cache, s.hub, item.ProjectID, item.GroupID, item.Key, version)
	return nil
}

func (s *configItemService) ListByGroup(groupID uuid.UUID, page, pageSize int) ([]model.ConfigItem, int64, error) {
	return s.repo.ConfigItem.ListByGroup(groupID, page, pageSize)
}

func (s *configItemService) ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.ConfigItem, int64, error) {
	return s.repo.ConfigItem.ListByProject(projectID, page, pageSize)
}

func (s *configItemService) Search(projectID uuid.UUID, keyword string, page, pageSize int) ([]model.ConfigItem, int64, error) {
	return s.repo.ConfigItem.Search(projectID, keyword, page, pageSize)
}

func (s *configItemService) GetVersions(configItemID uuid.UUID, page, pageSize int) ([]model.ConfigVersion, int64, error) {
	return s.repo.ConfigVersion.ListByConfigItem(configItemID, page, pageSize)
}

// Rollback 提交配置回滚审批申请，审批通过后才会生效
func (s *configItemService) Rollback(configItemID uuid.UUID, versionID uuid.UUID, userID uuid.UUID) (*model.ConfigItem, error) {
	item, err := s.repo.ConfigItem.GetByID(configItemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if item.Status == "pending_review" {
		return nil, fmt.Errorf("%w: config item is pending review", ErrInvalidStatus)
	}

	version, err := s.repo.ConfigVersion.GetByID(versionID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if version.ConfigItemID != configItemID {
		return nil, fmt.Errorf("%w: version does not belong to config item", ErrInvalidParam)
	}

	if err := validateConfigValue(item.ValueType, version.Value, map[string]interface{}(item.Constraints)); err != nil {
		return nil, err
	}

	latestValue := item.DefaultValue
	if latest, err := s.repo.ConfigVersion.GetLatestByConfigItem(configItemID); err == nil {
		latestValue = latest.Value
	}

	ticket := &model.ApprovalTicket{
		ProjectID: item.ProjectID,
		Type:      "config_rollback",
		TargetID:  item.ID,
		TargetSnapshot: model.JSON{
			"key":        item.Key,
			"old_value":  latestValue,
			"value_type": item.ValueType,
		},
		ChangeDiff: model.JSON{
			"old_value":        latestValue,
			"new_value":        version.Value,
			"rollback_to":      versionID.String(),
			"rollback_version": version.VersionNumber,
			"previous_status":  item.Status,
		},
		Environment: "default",
		Status:      "pending",
		Priority:    "normal",
		SubmitterID: userID,
	}

	err = s.repo.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.New(tx)
		if err := txRepo.Approval.CreateTicket(ticket); err != nil {
			return err
		}
		return txRepo.ConfigItem.UpdateFields(configItemID, map[string]interface{}{"status": "pending_review"})
	})
	if err != nil {
		return nil, err
	}

	item.Status = "pending_review"
	latestVersion, _ := s.repo.ConfigVersion.GetVersionNumber(item.ID)
	notifyConfigMutation(s.repo, s.cache, s.hub, item.ProjectID, item.GroupID, item.Key, latestVersion)
	return item, nil
}

func (s *configItemService) Publish(configItemID uuid.UUID, userID uuid.UUID) (*model.ConfigItem, error) {
	item, err := s.repo.ConfigItem.GetByID(configItemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if item.Status == "pending_review" {
		return nil, fmt.Errorf("%w: config item is pending review", ErrInvalidStatus)
	}
	if err := validateConfigValue(item.ValueType, item.DefaultValue, map[string]interface{}(item.Constraints)); err != nil {
		return nil, err
	}
	nextVersion, err := s.repo.ConfigVersion.GetVersionNumber(item.ID)
	if err != nil {
		return nil, err
	}
	err = s.repo.Transaction(func(tx *gorm.DB) error {
		txRepo := repository.New(tx)
		if err := txRepo.ConfigVersion.Create(&model.ConfigVersion{
			ConfigItemID:  item.ID,
			VersionNumber: nextVersion + 1,
			Value:         item.DefaultValue,
			ChangeType:    "release",
			ChangeDiff:    model.JSON{"status": "published", "previous_status": item.Status},
			PublishedBy:   userID,
			PublishedAt:   time.Now(),
		}); err != nil {
			return err
		}
		return txRepo.ConfigItem.UpdateFields(item.ID, map[string]interface{}{"status": "published"})
	})
	if err != nil {
		return nil, err
	}
	item.Status = "published"
	notifyConfigMutation(s.repo, s.cache, s.hub, item.ProjectID, item.GroupID, item.Key, nextVersion+1)
	return item, nil
}

func (s *configItemService) Archive(configItemID uuid.UUID, userID uuid.UUID) (*model.ConfigItem, error) {
	item, err := s.repo.ConfigItem.GetByID(configItemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if item.Status == "pending_review" {
		return nil, fmt.Errorf("%w: config item is pending review", ErrInvalidStatus)
	}
	versionNumber, _ := s.repo.ConfigVersion.GetVersionNumber(item.ID)
	if err := s.repo.ConfigItem.UpdateFields(item.ID, map[string]interface{}{"status": "archived"}); err != nil {
		return nil, err
	}
	item.Status = "archived"
	notifyConfigMutation(s.repo, s.cache, s.hub, item.ProjectID, item.GroupID, item.Key, versionNumber)
	return item, nil
}

// applyApprovalToConfigItem 在审批通过时执行配置发布/回滚；由审批服务在事务中调用
func applyApprovalToConfigItem(txRepo *repository.Repository, ticket *model.ApprovalTicket) (bool, error) {
	if ticket.Type != "config_publish" && ticket.Type != "config_rollback" {
		return false, nil
	}

	item, err := txRepo.ConfigItem.GetByIDForUpdate(ticket.TargetID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, ErrNotFound
		}
		return false, err
	}

	if item.Status != "pending_review" {
		return false, ErrInvalidStatus
	}

	changeDiff := ticket.ChangeDiff
	var newValue, changeType string
	diff := model.JSON{"old_value": item.DefaultValue}

	if ticket.Type == "config_publish" {
		nv, ok := changeDiff["new_value"].(string)
		if !ok {
			return false, fmt.Errorf("%w: new_value is required", ErrInvalidParam)
		}
		newValue = nv
		changeType = "update"

		if desc, ok := changeDiff["description"].(string); ok {
			item.Description = desc
		}
		if raw, ok := changeDiff["tags"]; ok && raw != nil {
			item.Tags = toStringSlice(raw)
		}
		if raw, ok := changeDiff["constraints"]; ok && raw != nil {
			if m, ok := raw.(map[string]interface{}); ok {
				item.Constraints = model.JSON(m)
			}
		}
	} else {
		rollbackTo, _ := changeDiff["rollback_to"].(string)
		versionID, err := uuid.Parse(rollbackTo)
		if err != nil {
			return false, fmt.Errorf("%w: invalid rollback_to", ErrInvalidParam)
		}
		version, err := txRepo.ConfigVersion.GetByID(versionID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return false, ErrNotFound
			}
			return false, err
		}
		if version.ConfigItemID != item.ID {
			return false, ErrInvalidParam
		}
		newValue = version.Value
		changeType = "rollback"
		diff["rollback_to"] = rollbackTo
		diff["rollback_version"] = version.VersionNumber
	}

	if err := validateConfigValue(item.ValueType, newValue, map[string]interface{}(item.Constraints)); err != nil {
		return false, err
	}

	latest, err := txRepo.ConfigVersion.GetLatestByConfigItem(item.ID)
	if err == nil {
		diff["old_value"] = latest.Value
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, err
	}
	diff["new_value"] = newValue

	nextVersion, err := txRepo.ConfigVersion.GetVersionNumber(item.ID)
	if err != nil {
		return false, err
	}

	approvalID := ticket.ID
	version := &model.ConfigVersion{
		ConfigItemID:  item.ID,
		VersionNumber: nextVersion + 1,
		Value:         newValue,
		ChangeType:    changeType,
		ChangeDiff:    diff,
		PublishedBy:   ticket.SubmitterID,
		PublishedAt:   time.Now(),
		ApprovalID:    &approvalID,
	}
	if err := txRepo.ConfigVersion.Create(version); err != nil {
		return false, err
	}

	item.DefaultValue = newValue
	item.Status = "published"
	if err := txRepo.ConfigItem.Update(item); err != nil {
		return false, err
	}

	return true, nil
}

// revertConfigItemStatus 审批被驳回或取消时恢复配置项原状态
func revertConfigItemStatus(txRepo *repository.Repository, ticket *model.ApprovalTicket) error {
	if ticket.Type != "config_publish" && ticket.Type != "config_rollback" {
		return nil
	}
	prev := "published"
	if v, ok := ticket.ChangeDiff["previous_status"].(string); ok && v != "" {
		prev = v
	}
	return txRepo.ConfigItem.UpdateFields(ticket.TargetID, map[string]interface{}{"status": prev})
}

func toStringSlice(raw interface{}) []string {
	switch v := raw.(type) {
	case []string:
		return v
	case []interface{}:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if item != nil {
				out = append(out, fmt.Sprint(item))
			}
		}
		return out
	default:
		return nil
	}
}

func validateConfigValue(valueType, value string, constraints map[string]interface{}) error {
	switch valueType {
	case "number":
		f, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return fmt.Errorf("%w: value must be a number", ErrInvalidParam)
		}
		if constraints != nil {
			if min, ok := toFloat(constraints["min"]); ok && f < min {
				return fmt.Errorf("%w: value must be >= %v", ErrInvalidParam, min)
			}
			if max, ok := toFloat(constraints["max"]); ok && f > max {
				return fmt.Errorf("%w: value must be <= %v", ErrInvalidParam, max)
			}
		}
	case "boolean":
		if _, err := strconv.ParseBool(value); err != nil {
			return fmt.Errorf("%w: value must be a boolean", ErrInvalidParam)
		}
	case "string":
		if constraints != nil {
			length := int64(utf8.RuneCountInString(value))
			if min, ok := toFloat(constraints["min_length"]); ok && float64(length) < min {
				return fmt.Errorf("%w: string is shorter than min_length", ErrInvalidParam)
			}
			if max, ok := toFloat(constraints["max_length"]); ok && float64(length) > max {
				return fmt.Errorf("%w: string is longer than max_length", ErrInvalidParam)
			}
			if pattern, ok := constraints["pattern"].(string); ok && pattern != "" {
				re, err := regexp.Compile(pattern)
				if err != nil {
					return fmt.Errorf("%w: invalid pattern constraint", ErrInvalidParam)
				}
				if !re.MatchString(value) {
					return fmt.Errorf("%w: value does not match pattern", ErrInvalidParam)
				}
			}
			if rawEnum, ok := constraints["enum"]; ok {
				if enum, ok := rawEnum.([]interface{}); ok && len(enum) > 0 {
					found := false
					for _, e := range enum {
						if fmt.Sprint(e) == value {
							found = true
							break
						}
					}
					if !found {
						return fmt.Errorf("%w: value is not in enum", ErrInvalidParam)
					}
				}
			}
		}
	default:
		return fmt.Errorf("%w: unsupported value_type", ErrInvalidParam)
	}
	return nil
}

func toFloat(raw interface{}) (float64, bool) {
	switch v := raw.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case string:
		f, err := strconv.ParseFloat(v, 64)
		return f, err == nil
	default:
		return 0, false
	}
}
