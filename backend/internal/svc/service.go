package svc

import (
	"octoback/octoback/internal/base/web_"
	"octoback/octoback/internal/config"
	"octoback/octoback/internal/modules/plugin"

	"gorm.io/gorm"
)

type ServiceContext struct {
	Db              *gorm.DB
	Auth            web_.Config
	Plugins         *plugin.Registry
	Restic          config.ResticConfig
	PluginMasterKey string
}
