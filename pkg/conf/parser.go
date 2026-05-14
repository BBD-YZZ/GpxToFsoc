package conf

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/ini.v1"
	"gopkg.in/yaml.v3"

	"github.com/BurntSushi/toml"
)

// Parser 配置文件解析器
type Parser interface {
	Parse(data []byte, config interface{}) error
}

// JSONParser JSON配置解析器
type JSONParser struct{}

// Parse 解析JSON配置
func (p *JSONParser) Parse(data []byte, config interface{}) error {
	return json.Unmarshal(data, config)
}

// YAMLParser YAML配置解析器
type YAMLParser struct{}

// Parse 解析YAML配置
func (p *YAMLParser) Parse(data []byte, config interface{}) error {
	return yaml.Unmarshal(data, config)
}

// INIParser INI配置解析器
type INIParser struct{}

// Parse 解析INI配置
func (p *INIParser) Parse(data []byte, config interface{}) error {
	cfg, err := ini.Load(data)
	if err != nil {
		return err
	}
	return cfg.MapTo(config)
}

// TOMLParser TOML配置解析器
type TOMLParser struct{}

// Parse 解析TOML配置
func (p *TOMLParser) Parse(data []byte, config interface{}) error {
	_, err := toml.Decode(string(data), config)
	return err
}

// GetParser 根据文件扩展名获取解析器
func GetParser(filename string) (Parser, error) {
	ext := filepath.Ext(filename)
	switch ext {
	case ".json":
		return &JSONParser{}, nil
	case ".yaml", ".yml":
		return &YAMLParser{}, nil
	case ".ini":
		return &INIParser{}, nil
	case ".toml":
		return &TOMLParser{}, nil
	default:
		return nil, fmt.Errorf("unsupported config file format: %s", ext)
	}
}

// LoadFile 从文件加载配置
func LoadFile(filename string, config interface{}) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	parser, err := GetParser(filename)
	if err != nil {
		return err
	}

	return parser.Parse(data, config)
}
