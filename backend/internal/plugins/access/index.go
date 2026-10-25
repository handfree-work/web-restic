package access

import (
	"octoback/octoback/internal/base/error_"
	"octoback/octoback/internal/modules/plugin"
	"octoback/octoback/internal/plugins/access/aliyun"
	"octoback/octoback/internal/plugins/access/ftp"
	"octoback/octoback/internal/plugins/access/ssh"
)

type provider interface {
	Definition() (*plugin.Definition, error)
}

func Register(r *plugin.Registry) error {
	providers := []provider{ssh.Provider{}, ftp.Provider{}, aliyun.Provider{}}
	for _, p := range providers {
		d, err := p.Definition()
		if err != nil {
			return error_.NewWrapError("加载授权插件", err)
		}
		if err := r.Register(d); err != nil {
			return err
		}
	}
	return nil
}
