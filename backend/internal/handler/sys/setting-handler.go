package sys

import (
	"github.com/gofiber/fiber/v3"
	"handfree-work/octo-backup/internal/base/web_"
	logic "handfree-work/octo-backup/internal/modules/setting"
	"handfree-work/octo-backup/internal/svc"
)

type settingSaveInput struct {
	Setting logic.PublicSetting `json:"setting"`
}

// RegisterSetting 注册公开系统配置的读取和保存接口。
func SettingRegister(app *fiber.App, s *svc.ServiceContext) {
	r := app.Group("/api/setting")
	web_.RegisterRoutes(r, s.Auth,
		web_.Route{Path: "/get", Permission: web_.Read, Handler: web_.HandleJSON(SettingGet(s))},
		web_.Route{Path: "/save", Permission: web_.Admin, Handler: web_.HandleJSON(SettingSave(s))},
	)
}

func SettingGet(s *svc.ServiceContext) func(fiber.Ctx, *struct{}) (any, error) {
	return func(c fiber.Ctx, _ *struct{}) (any, error) {
		return logic.NewService(c.Context(), s).Get(logic.PublicKey)
	}
}

func SettingSave(s *svc.ServiceContext) func(fiber.Ctx, *settingSaveInput) (any, error) {
	return func(c fiber.Ctx, input *settingSaveInput) (any, error) {
		return nil, logic.NewService(c.Context(), s).Save(logic.PublicKey, input.Setting)
	}
}
