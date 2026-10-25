package config

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"octoback/octoback/internal/base/error_"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Name     string         `yaml:"name"`
	Mode     string         `yaml:"mode"`
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Auth     AuthConfig     `yaml:"auth"`
	Log      LogConfig      `yaml:"log"`
	Restic   ResticConfig   `yaml:"restic"`
}

type Keys struct {
	JWTSecret       string `yaml:"jwtSecret"`
	PluginMasterKey string `yaml:"pluginMasterKey"`
}

type ServerConfig struct {
	Port string `yaml:"port"`
}

type DatabaseConfig struct {
	Path string `yaml:"path"`
}

type AuthConfig struct {
	JWTSecret string `yaml:"jwtSecret"`
	TokenTTL  string `yaml:"tokenTTL"`
}

type LogConfig struct {
	Directory string `yaml:"directory"`
	Level     string `yaml:"level"`
}

type ResticConfig struct {
	Version string `yaml:"version"`
}

// Load 先加载 dev.yaml 作为默认配置，再加载指定运行模式的配置覆盖同名字段。
func Load(configDir, mode string) (*Config, error) {
	if strings.TrimSpace(mode) == "" {
		mode = "dev"
	}

	var cfg Config
	if err := loadFile(filepath.Join(configDir, "dev.yaml"), &cfg); err != nil {
		return nil, err
	}
	if mode != "dev" {
		if err := loadFile(filepath.Join(configDir, mode+".yaml"), &cfg); err != nil {
			return nil, err
		}
	}
	if cfg.Mode == "" {
		cfg.Mode = mode
	}
	return &cfg, nil
}

func LoadKeys(configDir string) (*Keys, error) {
	path := filepath.Join(configDir, "sys.keys")
	var keys Keys
	content, err := os.ReadFile(path)
	if err == nil {
		if err := yaml.Unmarshal(content, &keys); err != nil {
			return nil, error_.NewWrapError(fmt.Sprintf("解析密钥文件 %s", path), err)
		}
	} else if !os.IsNotExist(err) {
		return nil, error_.NewWrapError(fmt.Sprintf("读取密钥文件 %s", path), err)
	}
	if keys.JWTSecret == "" {
		value, err := generateKey()
		if err != nil {
			return nil, error_.NewWrapError("生成 JWT 密钥失败", err)
		}
		keys.JWTSecret = value
	}
	if keys.PluginMasterKey == "" {
		value, err := generateKey()
		if err != nil {
			return nil, error_.NewWrapError("生成插件主密钥失败", err)
		}
		keys.PluginMasterKey = value
	}
	content, err = yaml.Marshal(&keys)
	if err != nil {
		return nil, error_.NewWrapError("序列化密钥文件失败", err)
	}
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		return nil, error_.NewWrapError("创建密钥目录失败", err)
	}
	if err := os.WriteFile(path, content, 0o600); err != nil {
		return nil, error_.NewWrapError(fmt.Sprintf("保存密钥文件 %s", path), err)
	}
	return &keys, nil
}

func generateKey() (string, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return base64.RawStdEncoding.EncodeToString(value), nil
}

func loadFile(path string, cfg *Config) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return error_.NewWrapError(fmt.Sprintf("读取配置文件 %s", path), err)
	}
	if err := yaml.Unmarshal(content, cfg); err != nil {
		return error_.NewWrapError(fmt.Sprintf("解析配置文件 %s", path), err)
	}
	return nil
}
