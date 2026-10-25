package setting_test

import (
	"context"
	"encoding/base64"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
	"gorm.io/gorm"
	"octoback/octoback/internal/base/db_"
	"octoback/octoback/internal/models"
	"octoback/octoback/internal/modules/setting"
	"octoback/octoback/internal/svc"
)

func TestInitializeKeysCreatesAndReusesDatabaseRecord(t *testing.T) {
	database := newSettingTestDatabase(t)
	service := setting.NewService(context.Background(), &svc.ServiceContext{Db: database})

	first, err := service.InitializeKeys()
	if err != nil {
		t.Fatalf("InitializeKeys() error = %v", err)
	}
	if first.JWTSecret == "" || first.PluginMasterKey == "" {
		t.Fatalf("generated keys = %#v", first)
	}
	decoded, err := base64.RawStdEncoding.DecodeString(first.PluginMasterKey)
	if err != nil || len(decoded) != 32 {
		t.Fatalf("plugin master key = %q, decoded length = %d, error = %v", first.PluginMasterKey, len(decoded), err)
	}

	var rows []models.SysSetting
	if err := database.Where("key = ?", setting.KeysKey).Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("sys.keys rows = %d, want 1", len(rows))
	}
	var stored setting.Keys
	if err := yaml.Unmarshal([]byte(rows[0].Setting), &stored); err != nil {
		t.Fatal(err)
	}
	if stored != *first {
		t.Fatalf("stored keys = %#v, want %#v", stored, *first)
	}

	second, err := service.InitializeKeys()
	if err != nil || *second != *first {
		t.Fatalf("second InitializeKeys() = %#v, %v; want %#v", second, err, *first)
	}
}

func TestInitializeKeysFillsOnlyMissingField(t *testing.T) {
	database := newSettingTestDatabase(t)
	if err := database.Create(&models.SysSetting{Key: setting.KeysKey, Setting: "jwt.secret: retained\n"}).Error; err != nil {
		t.Fatal(err)
	}

	keys, err := setting.NewService(context.Background(), &svc.ServiceContext{Db: database}).InitializeKeys()
	if err != nil {
		t.Fatalf("InitializeKeys() error = %v", err)
	}
	if keys.JWTSecret != "retained" || keys.PluginMasterKey == "" {
		t.Fatalf("keys = %#v", keys)
	}
	var rows []models.SysSetting
	if err := database.Where("key = ?", setting.KeysKey).Find(&rows).Error; err != nil || len(rows) != 1 {
		t.Fatalf("sys.keys rows = %#v, error = %v", rows, err)
	}
}

func TestInitializeKeysReturnsDatabaseErrors(t *testing.T) {
	database := newSettingTestDatabase(t)
	if err := database.Migrator().DropTable(&models.SysSetting{}); err != nil {
		t.Fatal(err)
	}
	_, err := setting.NewService(context.Background(), &svc.ServiceContext{Db: database}).InitializeKeys()
	if err == nil || !containsAll(err.Error(), "密钥", "sys_setting") {
		t.Fatalf("InitializeKeys() error = %v, want contextual database error", err)
	}
}

func newSettingTestDatabase(t *testing.T) *gorm.DB {
	t.Helper()
	database, err := db_.OpenSQLite(filepath.Join(t.TempDir(), "settings.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	if err := db_.Migrate(database, &models.SysSetting{}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := database.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return database
}

func containsAll(value string, parts ...string) bool {
	for _, part := range parts {
		if !strings.Contains(value, part) {
			return false
		}
	}
	return true
}
