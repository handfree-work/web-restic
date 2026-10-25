package setting

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"

	"gopkg.in/yaml.v3"
	"gorm.io/gorm"
	"handfree-work/octo-backup/internal/base/error_"
	"handfree-work/octo-backup/internal/models"
	"handfree-work/octo-backup/internal/svc"
	"handfree-work/octo-backup/internal/version"
)

const (
	PrivateKey = "sys.private"
	PublicKey  = "sys.public"
	Private    = "private"
	Public     = "public"
)

type PrivateSetting struct {
	Auth PrivateAuthSetting `yaml:"auth" json:"auth"`
}
type PrivateAuthSetting struct {
	JWTSecret string `yaml:"jwtSecret" json:"jwtSecret"`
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

func (s *Service) Private() (*PrivateSetting, error) {
	var row models.SysSetting
	err := s.svcCtx.Db.WithContext(s.ctx).Where("key = ? AND scope = ?", PrivateKey, Private).First(&row).Error
	if err != nil {
		return nil, error_.NewWrapError("读取私有系统配置失败", err)
	}
	var value PrivateSetting
	if err := yaml.Unmarshal([]byte(row.Setting), &value); err != nil {
		return nil, error_.NewWrapError("解析私有系统配置失败", err)
	}
	return &value, nil
}

func (s *Service) InitializePrivate() (*PrivateSetting, error) {
	value, err := s.Private()
	if err == nil && strings.TrimSpace(value.Auth.JWTSecret) != "" {
		return value, nil
	}
	secretBytes := make([]byte, 32)
	if _, err := rand.Read(secretBytes); err != nil {
		return nil, error_.NewWrapError("生成 JWT 密钥失败", err)
	}
	value = &PrivateSetting{Auth: PrivateAuthSetting{JWTSecret: base64.RawURLEncoding.EncodeToString(secretBytes)}}
	content, err := yaml.Marshal(value)
	if err != nil {
		return nil, error_.NewWrapError("序列化私有系统配置失败", err)
	}
	row := &models.SysSetting{Key: PrivateKey, Scope: Private, Setting: string(content)}
	if err := s.svcCtx.Db.WithContext(s.ctx).Where("key = ?", PrivateKey).Assign(row).FirstOrCreate(row).Error; err != nil {
		return nil, error_.NewWrapError("保存私有系统配置失败", err)
	}
	return value, nil
}
