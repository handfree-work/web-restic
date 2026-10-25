package setting

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"

	"gopkg.in/yaml.v3"
	"gorm.io/gorm"
	"octoback/octoback/internal/base/error_"
	"octoback/octoback/internal/models"
	"octoback/octoback/internal/svc"
	"octoback/octoback/internal/version"
)

const (
	PublicKey = "sys.public"
	Public    = "public"
	KeysKey   = "sys.keys"
)

type Keys struct {
	JWTSecret       string `yaml:"jwt.secret"`
	PluginMasterKey string `yaml:"plugin.master-key.v1"`
}

type PublicSetting struct {
	App PublicAppSetting `yaml:"app" json:"app"`
}

// PublicAppSetting 是公开返回的应用信息。
type PublicAppSetting struct {
	Version string `yaml:"version" json:"version"`
}

type Service struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewService(ctx context.Context, svcCtx *svc.ServiceContext) *Service {
	return &Service{ctx: ctx, svcCtx: svcCtx}
}

// InitializeKeys loads or creates the persistent system secrets.
func (s *Service) InitializeKeys() (*Keys, error) {
	var row models.SysSetting
	err := s.svcCtx.Db.WithContext(s.ctx).Where("key = ?", KeysKey).First(&row).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, error_.NewWrapError("读取 sys.keys 密钥设置失败", err)
	}

	var keys Keys
	if err == nil {
		if err := yaml.Unmarshal([]byte(row.Setting), &keys); err != nil {
			return nil, error_.NewWrapError("解析 sys.keys 密钥设置失败", err)
		}
	}
	if keys.JWTSecret == "" {
		value, err := generateSecret()
		if err != nil {
			return nil, error_.NewWrapError("生成 JWT 密钥失败", err)
		}
		keys.JWTSecret = value
	}
	if keys.PluginMasterKey == "" {
		value, err := generateSecret()
		if err != nil {
			return nil, error_.NewWrapError("生成插件主密钥失败", err)
		}
		keys.PluginMasterKey = value
	}
	content, err := yaml.Marshal(&keys)
	if err != nil {
		return nil, error_.NewWrapError("序列化 sys.keys 密钥设置失败", err)
	}
	row.Key, row.Setting = KeysKey, string(content)
	if err := s.svcCtx.Db.WithContext(s.ctx).Where("key = ?", KeysKey).Assign(row).FirstOrCreate(&models.SysSetting{Key: KeysKey}).Error; err != nil {
		return nil, error_.NewWrapError("保存 sys.keys 密钥设置失败", err)
	}
	return &keys, nil
}

func generateSecret() (string, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", fmt.Errorf("读取随机数: %w", err)
	}
	return base64.RawStdEncoding.EncodeToString(value), nil
}

func (s *Service) Get(key string) (any, error) {
	if key != PublicKey {
		return nil, error_.NewTextError("系统配置不可公开读取")
	}
	var row models.SysSetting
	if err := s.svcCtx.Db.WithContext(s.ctx).Where("key = ? AND scope = ?", PublicKey, Public).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &PublicSetting{App: PublicAppSetting{Version: version.Value}}, nil
		}
		return nil, error_.NewWrapError("读取公开系统配置失败", err)
	}
	var value PublicSetting
	if err := yaml.Unmarshal([]byte(row.Setting), &value); err != nil {
		return nil, error_.NewWrapError("解析公开系统配置失败", err)
	}
	if value.App.Version == "" {
		value.App.Version = version.Value
	}
	return &value, nil
}

func (s *Service) Save(key string, value any) error {
	if key != PublicKey {
		return error_.NewTextError("系统配置键无效")
	}
	content, err := yaml.Marshal(value)
	if err != nil {
		return error_.NewWrapError("序列化系统配置失败", err)
	}
	return s.svcCtx.Db.WithContext(s.ctx).Where("key = ?", key).Assign(models.SysSetting{Setting: string(content), Scope: Public}).FirstOrCreate(&models.SysSetting{Key: key}).Error
}
