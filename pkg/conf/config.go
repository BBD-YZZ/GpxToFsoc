package conf

import (
	"fmt"
	"os"
	"reflect"
	"strings"
)

// Config 基础配置接口
type Config interface {
	Load() error
	Validate() error
}

// BaseConfig 基础配置结构
type BaseConfig struct {
	LogLevel string `json:"log_level" yaml:"log_level" ini:"log_level" toml:"log_level"`
}

// DefaultBaseConfig 默认基础配置
func DefaultBaseConfig() BaseConfig {
	return BaseConfig{
		LogLevel: "info",
	}
}

// LoadEnv 从环境变量加载配置
func LoadEnv(prefix string, config interface{}) error {
	v := reflect.ValueOf(config).Elem()
	t := v.Type()
	
	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)
		
		if !fieldValue.CanSet() {
			continue
		}
		
		envKey := prefix + "_" + strings.ToUpper(strings.Replace(field.Name, "", "_", -1))
		envValue, exists := os.LookupEnv(envKey)
		if !exists {
			continue
		}
		
		switch fieldValue.Kind() {
		case reflect.String:
			fieldValue.SetString(envValue)
		case reflect.Bool:
			boolValue := strings.ToLower(envValue) == "true" || envValue == "1" || envValue == "yes"
			fieldValue.SetBool(boolValue)
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			var intValue int64
			if _, err := fmt.Sscanf(envValue, "%d", &intValue); err == nil {
				fieldValue.SetInt(intValue)
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			var uintValue uint64
			if _, err := fmt.Sscanf(envValue, "%d", &uintValue); err == nil {
				fieldValue.SetUint(uintValue)
			}
		case reflect.Float32, reflect.Float64:
			var floatValue float64
			if _, err := fmt.Sscanf(envValue, "%f", &floatValue); err == nil {
				fieldValue.SetFloat(floatValue)
			}
		}
	}
	
	return nil
}

// GetEnv 获取环境变量，如果不存在则返回默认值
func GetEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

// GetEnvBool 获取布尔类型的环境变量
func GetEnvBool(key string, defaultValue bool) bool {
	if value, exists := os.LookupEnv(key); exists {
		value = strings.ToLower(value)
		return value == "true" || value == "1" || value == "yes"
	}
	return defaultValue
}

// GetEnvInt 获取整数类型的环境变量
func GetEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		var intValue int
		if _, err := fmt.Sscanf(value, "%d", &intValue); err == nil {
			return intValue
		}
	}
	return defaultValue
}
