package service

import (
	"fmt"
	"hash/crc32"
	"net"
	"strconv"
	"strings"

	"github.com/yanhuang/yanhuang/internal/model"
)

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
			if containsValue(whitelist.Values, deviceInfo.DeviceID) {
				return true
			}
		case "ip":
			if containsValue(whitelist.Values, deviceInfo.IP) {
				return true
			}
		case "ip_cidr":
			ip := net.ParseIP(deviceInfo.IP)
			if ip == nil {
				continue
			}
			for _, value := range whitelist.Values {
				_, network, err := net.ParseCIDR(value)
				if err == nil && network.Contains(ip) {
					return true
				}
			}
		case "ip_group":
			if containsAnyValue(whitelist.Values, deviceInfo.IPProfile.Groups) {
				return true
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
	if condition.Dimension == "ip_group" {
		matched := containsAnyValue(condition.Values, deviceInfo.IPProfile.Groups)
		if condition.Operator == "not_in" {
			return !matched
		}
		return matched || condition.Operator == "in"
	}

	value := deviceProfileValue(condition.Dimension, deviceInfo)
	if condition.Dimension != "app_version" && value == "" {
		// 未提供的设备信息不能参与大小比较，但仍允许 in/not_in 的精确不匹配。
		switch condition.Operator {
		case "gte", "lte", "gt", "lt":
			return false
		}
	}

	return matchStringOperator(condition.Operator, value, condition.Values)
}

func deviceProfileValue(dimension string, deviceInfo *DeviceInfo) string {
	switch dimension {
	case "manufacturer":
		return deviceInfo.Manufacturer
	case "brand":
		return deviceInfo.Brand
	case "model":
		return deviceInfo.Model
	case "os":
		return deviceInfo.OS
	case "os_version":
		return deviceInfo.OSVersion
	case "rom_version":
		return deviceInfo.ROMVersion
	case "app_version":
		return deviceInfo.AppVersion
	case "ip":
		return deviceInfo.IP
	case "ip_country":
		return deviceInfo.IPProfile.Country
	case "ip_province":
		return deviceInfo.IPProfile.Province
	case "ip_city":
		return deviceInfo.IPProfile.City
	default:
		return ""
	}
}

func matchStringOperator(operator, value string, candidates []string) bool {
	switch operator {
	case "in":
		return containsValue(candidates, value)
	case "not_in":
		return !containsValue(candidates, value)
	case "eq":
		return len(candidates) > 0 && candidates[0] == value
	case "gte":
		return len(candidates) > 0 && compareVersions(value, candidates[0]) >= 0
	case "lte":
		return len(candidates) > 0 && compareVersions(value, candidates[0]) <= 0
	case "gt":
		return len(candidates) > 0 && compareVersions(value, candidates[0]) > 0
	case "lt":
		return len(candidates) > 0 && compareVersions(value, candidates[0]) < 0
	default:
		return false
	}
}

func containsValue(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

func containsAnyValue(expected, actual []string) bool {
	for _, a := range actual {
		if containsValue(expected, a) {
			return true
		}
	}
	return false
}

func compareVersions(a, b string) int {
	left := strings.Split(a, ".")
	right := strings.Split(b, ".")
	size := maxInt(len(left), len(right))
	for i := 0; i < size; i++ {
		leftValue, rightValue := 0, 0
		if i < len(left) {
			leftValue = versionPart(left[i])
		}
		if i < len(right) {
			rightValue = versionPart(right[i])
		}
		if leftValue < rightValue {
			return -1
		}
		if leftValue > rightValue {
			return 1
		}
	}
	return 0
}

func versionPart(value string) int {
	number, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return number
}

func (s *configService) isInRollout(percentage int, hashSalt string, deviceID string) bool {
	if percentage >= 100 {
		return true
	}
	if percentage <= 0 {
		return false
	}
	return int(crc32.ChecksumIEEE([]byte(hashSalt+deviceID))%100) < percentage
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
