package plugins

import (
	"octoback/octoback/internal/modules/plugin"
	"octoback/octoback/internal/plugins/access"
	"octoback/octoback/internal/plugins/notification"
	"octoback/octoback/internal/plugins/repository"
	"octoback/octoback/internal/plugins/source"
)

func RegisterAll(r *plugin.Registry) error {
	if err := access.Register(r); err != nil {
		return err
	}
	if err := repository.Register(r); err != nil {
		return err
	}
	if err := source.Register(r); err != nil {
		return err
	}
	return notification.Register(r)
}
