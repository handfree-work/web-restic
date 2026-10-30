package backup

import (
	"fmt"
	"octoback/octoback/internal/base/error_"
	"octoback/octoback/internal/base/error_/code_"
	"octoback/octoback/internal/base/web_"
	"octoback/octoback/internal/modules/plugin"
	logic "octoback/octoback/internal/modules/plugin/service"
	"octoback/octoback/internal/svc"
	"strconv"

	"github.com/gofiber/fiber/v3"
)

// PluginInstanceRegister 注册插件 metadata 和实例管理接口。
func PluginInstanceRegister(app *fiber.App, s *svc.ServiceContext) {
	r := app.Group("/api/plugin")
	web_.RegisterRoutes(r, s.Auth,
		web_.Route{Path: "/metadata", Permission: web_.Read, Handler: web_.HandleJSON(PluginInstancePluginMetadata(s))},
	)
	instances := app.Group("/api/plugin/instance")
	web_.RegisterRoutes(instances, s.Auth,
		web_.Route{Path: "/page", Permission: web_.Read, Handler: web_.HandleJSON(PluginInstancePluginInstancePage(s))},
		web_.Route{Path: "/info", Permission: web_.Read, Handler: web_.Handle(PluginInstancePluginInstanceInfo(s))},
		web_.Route{Path: "/simpleByIds", Permission: web_.Read, Handler: web_.HandleJSON(PluginInstancePluginInstanceSimpleByIds(s))},
		web_.Route{Path: "/create", Permission: web_.Write, Handler: web_.HandleJSON(PluginInstancePluginInstanceCreate(s))},
		web_.Route{Path: "/update", Permission: web_.Write, Handler: web_.HandleJSON(PluginInstancePluginInstanceUpdate(s))},
		web_.Route{Path: "/action", Permission: web_.Write, Handler: web_.HandleJSON(PluginInstancePluginInstanceAction(s))},
		web_.Route{Path: "/delete", Permission: web_.Admin, Handler: web_.Handle(PluginInstancePluginInstanceDelete(s))},
	)
}

// PluginInstancePluginInstanceInfo godoc
// @Summary 获取插件实例详情
// @Tags 插件
// @Accept json
// @Produce json
// @Security bearerAuth
// @Param id query int64 true "插件 Id"
// @Success 200 {object} map[string]interface{}
// @Router /api/plugin/instance/info [post]
func PluginInstancePluginInstanceInfo(s *svc.ServiceContext) func(fiber.Ctx) (map[string]any, error) {
	return func(c fiber.Ctx) (map[string]any, error) {
		id, err := strconv.ParseInt(c.Query("id"), 10, 64)
		if err != nil {
			return nil, error_.NewCodeTextError(code_.ParamError, "插件 Id 无效")
		}
		return logic.NewPluginInstanceService(c.Context(), s).Info(id)
	}
}

// PluginInstancePluginInstanceSimpleByIds godoc
// @Summary 按 Id 批量获取插件简要信息
// @Tags 插件
// @Accept json
// @Produce json
// @Security bearerAuth
// @Param request body object{ids=[]int64} true "插件 Id 列表"
// @Success 200 {array} map[string]interface{}
// @Router /api/plugin/instance/simpleByIds [post]
type pluginInstanceIdsRequest struct {
	Ids []int64 `json:"ids"`
}

func PluginInstancePluginInstanceSimpleByIds(s *svc.ServiceContext) func(fiber.Ctx, *pluginInstanceIdsRequest) ([]map[string]any, error) {
	return func(c fiber.Ctx, q *pluginInstanceIdsRequest) ([]map[string]any, error) {
		return logic.NewPluginInstanceService(c.Context(), s).GetSimpleByIds(q.Ids)
	}
}
func PluginInstancePluginInstanceUpdate(s *svc.ServiceContext) func(fiber.Ctx, *logic.PluginInstanceInput) (map[string]any, error) {
	return func(c fiber.Ctx, in *logic.PluginInstanceInput) (map[string]any, error) {
		id, err := strconv.ParseInt(c.Query("id"), 10, 64)
		if err != nil {
			return nil, error_.NewCodeTextError(code_.ParamError, "插件 Id 无效")
		}
		defer web_.AuditLog(c, fmt.Sprintf("更新插件实例(%d,%v)", id, in.Name))
		return logic.NewPluginInstanceService(c.Context(), s).Update(id, in)
	}
}

type pluginMetadataRequest struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

func PluginInstancePluginMetadata(s *svc.ServiceContext) func(fiber.Ctx, *pluginMetadataRequest) ([]plugin.Metadata, error) {
	return func(c fiber.Ctx, q *pluginMetadataRequest) ([]plugin.Metadata, error) {
		return logic.NewPluginInstanceService(c.Context(), s).Metadata(q.Type, q.Name), nil
	}
}
func PluginInstancePluginInstancePage(s *svc.ServiceContext) func(fiber.Ctx, *logic.PluginInstancePageQuery) (*logic.PluginInstancePageResult, error) {
	return func(c fiber.Ctx, q *logic.PluginInstancePageQuery) (*logic.PluginInstancePageResult, error) {
		return logic.NewPluginInstanceService(c.Context(), s).Page(q)
	}
}
func PluginInstancePluginInstanceCreate(s *svc.ServiceContext) func(fiber.Ctx, *logic.PluginInstanceInput) (map[string]any, error) {
	return func(c fiber.Ctx, in *logic.PluginInstanceInput) (map[string]any, error) {
		defer web_.AuditLog(c, fmt.Sprintf("创建插件实例(%v)", in.PluginName))
		return logic.NewPluginInstanceService(c.Context(), s).Create(in)
	}
}

type pluginInstanceActionRequest struct {
	Form       map[string]any `json:"form"`
	Params     map[string]any `json:"params"`
	PluginName string         `json:"pluginName"`
	PluginType string         `json:"pluginType"`
	ActionName string         `json:"actionName"`
}

// PluginInstancePluginInstanceAction godoc
// @Summary 执行插件 action
// @Tags 插件
// @Accept json
// @Produce json
// @Security bearerAuth
// @Param request body pluginInstanceActionRequest true "插件表单与 action 参数"
// @Success 200 {object} map[string]interface{}
// @Router /api/plugin/instance/action [post]
func PluginInstancePluginInstanceAction(s *svc.ServiceContext) func(fiber.Ctx, *pluginInstanceActionRequest) (any, error) {
	return func(c fiber.Ctx, in *pluginInstanceActionRequest) (any, error) {
		defer web_.AuditLog(c, fmt.Sprintf("执行插件操作(plugin=%s, action=%s)", in.PluginName, in.ActionName))
		return logic.NewPluginInstanceService(c.Context(), s).Action(logic.PluginInstanceActionInput{
			Form: in.Form, Params: in.Params, PluginName: in.PluginName, PluginType: in.PluginType, ActionName: in.ActionName,
		})
	}
}
func PluginInstancePluginInstanceDelete(s *svc.ServiceContext) func(fiber.Ctx) (fiber.Map, error) {
	return func(c fiber.Ctx) (fiber.Map, error) {
		id, err := strconv.ParseInt(c.Query("id"), 10, 64)
		if err != nil {
			return nil, error_.NewCodeTextError(code_.ParamError, "插件 Id 无效")
		}
		defer web_.AuditLog(c, fmt.Sprintf("删除插件实例(Id=%d)", id))
		if err := logic.NewPluginInstanceService(c.Context(), s).Delete(id); err != nil {
			return nil, err
		}
		return fiber.Map{}, nil
	}
}
