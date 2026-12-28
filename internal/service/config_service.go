package service

import (
	"errors"
	"fmt"
	"hash/crc32"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/cache"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/repository"
	"gorm.io/gorm"
)

// ConfigService 配置获取服务接口
type ConfigService interface {
	GetConfig(projectID uuid.UUID, environment string, deviceInfo *DeviceInfo, appKey string) (*ConfigResponse, error)
	GetGroupConfig(projectID uuid.UUID, groupCode string, environment string, deviceInfo *DeviceInfo, appKey string) (*GroupConfigResponse, error)
	ValidateApp(projectID uuid.UUID, appKey, packageName string) (*model.App, error)
}

type DeviceInfo struct {
	DeviceID    string `json:"device_id"`
	Brand       string `json:"brand"`
	Model       string `json:"model"`
	OS          string `json:"os"`
	OSVersion   string `json:"os_version"`
	AppVersion  string `json:"app_version"`
	IP          string `json:"ip"`
	PackageName string `json:"package_name"` // 应用包名
}

type ConfigResponse struct {
	Configs map[string]ConfigValue `json:"configs"`
	Version int                    `json:"version"`
}

type GroupConfigResponse struct {
	GroupCode  string                 `json:"config_group"`
	Configs    map[string]ConfigValue `json:"configs"`
	Experiment *ExperimentInfo        `json:"experiment,omitempty"`
	Version    int                    `json:"version"`
}

type ConfigValue struct {
	Type  string      `json:"type"`
	Value interface{} `json:"value"`
}

type ExperimentInfo struct {
	ID        string `json:"id"`
	VariantID string `json:"variant_id"`
}

type configService struct {
	repo  *repository.Repository
	cache *cache.Cache
}

func NewConfigService(repo *repository.Repository, c *cache.Cache) ConfigService {
	return &configService{repo: repo, cache: c}
}

// ValidateApp 验证应用（属于当前项目、包名与AppKey一致且处于启用状态）
func (s *configService) ValidateApp(projectID uuid.UUID, appKey, packageName string) (*model.App, error) {
	if appKey == "" || packageName == "" {
		return nil, fmt.Errorf("%w: app_key and package_name are required", ErrInvalidParam)
	}

	app, err := s.repo.App.ValidateAppInProject(projectID, appKey, packageName)
	if err != nil {
		return nil, ErrInvalidApp
	}

	return app, nil
}

func (s *configService) GetConfig(projectID uuid.UUID, environment string, deviceInfo *DeviceInfo, appKey string) (*ConfigResponse, error) {
	if deviceInfo == nil || deviceInfo.DeviceID == "" {
		return nil, fmt.Errorf("%w: device_id is required", ErrInvalidParam)
	}

	if _, err := s.ValidateApp(projectID, appKey, deviceInfo.PackageName); err != nil {
		return nil, err
	}

	// 分页获取项目下所有配置组合，避免固定上限截断
	groups, err := s.listAllGroups(projectID)
	if err != nil {
		return nil, err
	}

	configs := make(map[string]ConfigValue)

	for _, group := range groups {
		groupConfigs, err := s.getGroupConfigs(group.ID, environment, deviceInfo)
		if err != nil {
			return nil, err
		}
		for k, v := range groupConfigs {
			configs[k] = v
		}
	}

	return &ConfigResponse{
		Configs: configs,
		Version: 1,
	}, nil
}

func (s *configService) listAllGroups(projectID uuid.UUID) ([]model.ConfigGroup, error) {
	if cached, ok := cacheGetJSON[[]model.ConfigGroup](s.cache, groupsCacheKey(projectID)); ok {
		return cached, nil
	}
	const pageSize = 500
	var all []model.ConfigGroup
	for page := 1; ; page++ {
		groups, total, err := s.repo.ConfigGroup.ListByProject(projectID, page, pageSize)
		if err != nil {
			return nil, err
		}
		all = append(all, groups...)
		if len(all) >= int(total) || len(groups) == 0 {
			break
		}
	}
	cacheSetJSON(s.cache, groupsCacheKey(projectID), all)
	return all, nil
}

func (s *configService) listAllItems(groupID uuid.UUID) ([]model.ConfigItem, error) {
	if cached, ok := cacheGetJSON[[]model.ConfigItem](s.cache, itemsCacheKey(groupID)); ok {
		return cached, nil
	}
	const pageSize = 500
	var all []model.ConfigItem
	for page := 1; ; page++ {
		items, total, err := s.repo.ConfigItem.ListByGroup(groupID, page, pageSize)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		if len(all) >= int(total) || len(items) == 0 {
			break
		}
	}
	cacheSetJSON(s.cache, itemsCacheKey(groupID), all)
	return all, nil
}

func (s *configService) listGroupStrategies(groupID uuid.UUID, environment string) ([]model.ReleaseStrategy, error) {
	all, ok := cacheGetJSON[[]model.ReleaseStrategy](s.cache, strategiesCacheKey(groupID))
	if !ok {
		var err error
		all, err = s.repo.ReleaseStrategy.ListByConfigGroup(groupID, "")
		if err != nil {
			return nil, err
		}
		cacheSetJSON(s.cache, strategiesCacheKey(groupID), all)
	}
	if environment == "" {
		return all, nil
	}
	filtered := make([]model.ReleaseStrategy, 0, len(all))
	for _, strategy := range all {
		if strategy.Environment == environment {
			filtered = append(filtered, strategy)
		}
	}
	return filtered, nil
}

func (s *configService) listGroupExperiments(groupID uuid.UUID, environment string) ([]model.Experiment, error) {
	all, ok := cacheGetJSON[[]model.Experiment](s.cache, experimentsCacheKey(groupID))
	if !ok {
		var err error
		all, err = s.repo.Experiment.ListByConfigGroup(groupID, "")
		if err != nil {
			return nil, err
		}
		cacheSetJSON(s.cache, experimentsCacheKey(groupID), all)
	}
	if environment == "" {
		return all, nil
	}
	filtered := make([]model.Experiment, 0, len(all))
	for _, experiment := range all {
		if experiment.Environment == environment {
			filtered = append(filtered, experiment)
		}
	}
	return filtered, nil
}

func (s *configService) GetGroupConfig(projectID uuid.UUID, groupCode string, environment string, deviceInfo *DeviceInfo, appKey string) (*GroupConfigResponse, error) {
	if deviceInfo == nil || deviceInfo.DeviceID == "" {
		return nil, fmt.Errorf("%w: device_id is required", ErrInvalidParam)
	}

	if _, err := s.ValidateApp(projectID, appKey, deviceInfo.PackageName); err != nil {
		return nil, err
	}

	group, err := s.repo.ConfigGroup.GetByCode(projectID, groupCode)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	configs, err := s.getGroupConfigs(group.ID, environment, deviceInfo)
	if err != nil {
		return nil, err
	}

	experimentInfo, variantValues, err := s.getExperimentInfo(group.ID, environment, deviceInfo)
	if err != nil {
		// 实验获取失败不影响配置返回
		experimentInfo = nil
		variantValues = nil
	}
	if experimentInfo != nil && len(variantValues) > 0 {
		for key, raw := range variantValues {
			setConfigValue(configs, key, raw)
		}
	}

	return &GroupConfigResponse{
		GroupCode:  groupCode,
		Configs:    configs,
		Experiment: experimentInfo,
		Version:    1,
	}, nil
}

func (s *configService) getGroupConfigs(groupID uuid.UUID, environment string, deviceInfo *DeviceInfo) (map[string]ConfigValue, error) {
	configItems, err := s.listAllItems(groupID)
	if err != nil {
		return nil, err
	}

	configs := make(map[string]ConfigValue)

	// 仅下发已发布或处于审批中（审批中继续下发旧值）的配置项
	for _, item := range configItems {
		if item.Status == "draft" || item.Status == "archived" {
			continue
		}
		configs[item.Key] = ConfigValue{
			Type:  item.ValueType,
			Value: ParseValueType(item.ValueType, item.DefaultValue),
		}
	}

	strategies, err := s.listGroupStrategies(groupID, environment)
	if err != nil {
		return configs, nil
	}

	now := time.Now()
	applied := make(map[string]bool)

	// 策略按 priority DESC 返回，高优先级已覆盖的 key 不再被低优先级覆盖
	for _, strategy := range strategies {
		if !strategy.Enabled {
			continue
		}
		if strategy.StartTime != nil && now.Before(*strategy.StartTime) {
			continue
		}
		if strategy.EndTime != nil && now.After(*strategy.EndTime) {
			continue
		}

		matched := s.isInWhitelist(strategy.Whitelists, deviceInfo)
		if !matched {
			if !s.matchConditions(strategy.Conditions, deviceInfo) {
				continue
			}
			if !s.isInRollout(strategy.RolloutPercentage, strategy.HashSalt, deviceInfo.DeviceID) {
				continue
			}
		}

		for _, override := range strategy.Overrides {
			if applied[override.ConfigKey] {
				continue
			}
			setConfigValue(configs, override.ConfigKey, override.Value)
			applied[override.ConfigKey] = true
		}
	}

	return configs, nil
}

func setConfigValue(configs map[string]ConfigValue, key string, raw interface{}) {
	cv, exists := configs[key]
	if !exists || cv.Type == "" {
		switch raw.(type) {
		case bool:
			cv.Type = "boolean"
		case float64, float32, int, int64, int32:
			cv.Type = "number"
		default:
			cv.Type = "string"
		}
	}
	var value interface{}
	if str, ok := raw.(string); ok {
		value = ParseValueType(cv.Type, str)
	} else {
		value = ParseValueType(cv.Type, fmt.Sprint(raw))
	}
	configs[key] = ConfigValue{Type: cv.Type, Value: value}
}

func (s *configService) isInWhitelist(whitelists []model.Whitelist, deviceInfo *DeviceInfo) bool {
	for _, whitelist := range whitelists {
		switch whitelist.Type {
		case "device_id":
			for _, v := range whitelist.Values {
				if v == deviceInfo.DeviceID {
					return true
				}
			}
		case "ip":
			for _, v := range whitelist.Values {
				if v == deviceInfo.IP {
					return true
				}
			}
		}
	}
	return false
}

func (s *configService) matchConditions(conditions []model.StrategyCondition, deviceInfo *DeviceInfo) bool {
	for _, condition := range conditions {
		if !s.matchCondition(condition, deviceInfo) {
			return false
		}
	}
	return true
}

func (s *configService) matchCondition(condition model.StrategyCondition, deviceInfo *DeviceInfo) bool {
	var value string

	switch condition.Dimension {
	case "brand":
		value = deviceInfo.Brand
	case "model":
		value = deviceInfo.Model
	case "os":
		value = deviceInfo.OS
	case "os_version":
		value = deviceInfo.OSVersion
	case "app_version":
		value = deviceInfo.AppVersion
	default:
		return false
	}

	switch condition.Operator {
	case "in":
		for _, v := range condition.Values {
			if v == value {
				return true
			}
		}
		return false
	case "not_in":
		for _, v := range condition.Values {
			if v == value {
				return false
			}
		}
		return true
	case "eq":
		return len(condition.Values) > 0 && condition.Values[0] == value
	case "gte":
		return len(condition.Values) > 0 && compareVersions(value, condition.Values[0]) >= 0
	case "lte":
		return len(condition.Values) > 0 && compareVersions(value, condition.Values[0]) <= 0
	case "gt":
		return len(condition.Values) > 0 && compareVersions(value, condition.Values[0]) > 0
	case "lt":
		return len(condition.Values) > 0 && compareVersions(value, condition.Values[0]) < 0
	default:
		return false
	}
}

func compareVersions(a, b string) int {
	as := strings.Split(a, ".")
	bs := strings.Split(b, ".")
	n := len(as)
	if len(bs) > n {
		n = len(bs)
	}
	for i := 0; i < n; i++ {
		av, bv := 0, 0
		if i < len(as) {
			av, _ = strconv.Atoi(as[i])
		}
		if i < len(bs) {
			bv, _ = strconv.Atoi(bs[i])
		}
		if av < bv {
			return -1
		}
		if av > bv {
			return 1
		}
	}
	return 0
}

func (s *configService) isInRollout(percentage int, hashSalt string, deviceID string) bool {
	if percentage >= 100 {
		return true
	}
	if percentage <= 0 {
		return false
	}

	hash := crc32.ChecksumIEEE([]byte(hashSalt + deviceID))
	bucket := hash % 100

	return int(bucket) < percentage
}

func (s *configService) getExperimentInfo(groupID uuid.UUID, environment string, deviceInfo *DeviceInfo) (*ExperimentInfo, model.JSON, error) {
	experiments, err := s.listGroupExperiments(groupID, environment)
	if err != nil {
		return nil, nil, err
	}

	now := time.Now()
	for _, experiment := range experiments {
		if experiment.Status != "running" {
			continue
		}
		if experiment.StartTime != nil && now.Before(*experiment.StartTime) {
			continue
		}
		if experiment.EndTime != nil && now.After(*experiment.EndTime) {
			continue
		}

		if len(experiment.Targeting) > 0 && !s.matchExperimentTargeting(experiment.Targeting, deviceInfo) {
			continue
		}

		variantID := s.calculateVariant(experiment.HashSalt, deviceInfo.DeviceID, experiment.Variants)
		if variantID == "" {
			continue
		}

		var variantValues model.JSON
		for _, v := range experiment.Variants {
			if v.ID.String() == variantID {
				variantValues = v.ConfigValues
				break
			}
		}

		return &ExperimentInfo{
			ID:        experiment.ID.String(),
			VariantID: variantID,
		}, variantValues, nil
	}

	return nil, nil, nil
}

func (s *configService) matchExperimentTargeting(targeting []model.ExperimentTargeting, deviceInfo *DeviceInfo) bool {
	for _, t := range targeting {
		condition := model.StrategyCondition{
			Dimension: t.Dimension,
			Operator:  t.Operator,
			Values:    t.Values,
		}
		if !s.matchCondition(condition, deviceInfo) {
			return false
		}
	}
	return true
}

func (s *configService) calculateVariant(hashSalt string, deviceID string, variants []model.Variant) string {
	hash := crc32.ChecksumIEEE([]byte(hashSalt + deviceID))
	bucket := int(hash % 100)

	cumulative := 0
	for _, variant := range variants {
		cumulative += variant.TrafficWeight
		if bucket < cumulative {
			return variant.ID.String()
		}
	}

	return ""
}

// ParseValueType 解析配置值类型
func ParseValueType(valueType string, value string) interface{} {
	switch valueType {
	case "number":
		if v, err := strconv.ParseFloat(value, 64); err == nil {
			return v
		}
		return float64(0)
	case "boolean":
		if v, err := strconv.ParseBool(value); err == nil {
			return v
		}
		return false
	default:
		return value
	}
}
