package service

import "strconv"

// ParseValueType 解析配置值类型
func ParseValueType(valueType string, value string) interface{} {
	switch valueType {
	case "number":
		if number, err := strconv.ParseFloat(value, 64); err == nil {
			return number
		}
		return float64(0)
	case "boolean":
		if boolean, err := strconv.ParseBool(value); err == nil {
			return boolean
		}
		return false
	default:
		return value
	}
}
