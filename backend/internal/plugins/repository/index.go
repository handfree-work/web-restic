package repository

import (
	"octoback/octoback/internal/base/error_"
	"octoback/octoback/internal/modules/plugin"
	"octoback/octoback/internal/plugins/repository/alioss"
	"octoback/octoback/internal/plugins/repository/sftp"
)

type provider interface {
	Definition() (*plugin.Definition, error)
}

func Register(r *plugin.Registry) error {
	providers := []provider{sftp.Provider{}, alioss.Provider{}}
	for _, p := range providers {
		d, err := p.Definition()
		if err != nil {
			return error_.NewWrapError("加载仓库插件", err)
		}
		if err := r.Register(d); err != nil {
			return err
		}
	}
	return nil
}
