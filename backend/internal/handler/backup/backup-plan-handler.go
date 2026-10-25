package backup

import (
	"handfree-work/octo-backup/internal/base/error_"
	"handfree-work/octo-backup/internal/base/error_/code_"
	"handfree-work/octo-backup/internal/base/web_"
	logic "handfree-work/octo-backup/internal/modules/backup"
	"handfree-work/octo-backup/internal/svc"
	"strconv"

	"github.com/gofiber/fiber/v3"
)

// BackupPlanRegister 注册备份计划和运行记录接口。
func BackupPlanRegister(app *fiber.App, s *svc.ServiceContext) {
	r := app.Group("/api/plan")
	web_.RegisterRoutes(r, s.Auth,
		web_.Route{Path: "/page", Permission: web_.Read, Handler: web_.HandleJSON(BackupPlanBackupPlanPage(s))},
		web_.Route{Path: "/list", Permission: web_.Read, Handler: web_.Handle(BackupPlanBackupPlanList(s))},
		web_.Route{Path: "/info", Permission: web_.Read, Handler: web_.Handle(BackupPlanBackupPlanInfo(s))},
		web_.Route{Path: "/create", Permission: web_.Write, Handler: web_.HandleJSON(BackupPlanBackupPlanCreate(s))},
		web_.Route{Path: "/update", Permission: web_.Write, Handler: web_.HandleJSON(BackupPlanBackupPlanUpdate(s))},
		web_.Route{Path: "/delete", Permission: web_.Admin, Handler: web_.Handle(BackupPlanBackupPlanDelete(s))},
		web_.Route{Path: "/run", Permission: web_.Write, Handler: web_.HandleJSON(BackupPlanBackupPlanRun(s))},
		web_.Route{Path: "/run/info", Permission: web_.Read, Handler: web_.Handle(BackupPlanBackupPlanLog(s))},
		web_.Route{Path: "/run/log", Permission: web_.Read, Handler: web_.Handle(BackupPlanBackupPlanLogContent(s))},
		web_.Route{Path: "/run/page", Permission: web_.Read, Handler: web_.HandleJSON(BackupPlanBackupPlanLogPage(s))},
	)
}

// BackupPlanRegisterRestoreTask 注册独立恢复任务接口。
func BackupPlanRegisterRestoreTask(app *fiber.App, s *svc.ServiceContext) {
	r := app.Group("/api/restore/task")
	web_.RegisterRoutes(r, s.Auth,
		web_.Route{Path: "/create", Permission: web_.Write, Handler: web_.HandleJSON(BackupPlanRestoreTaskCreate(s))},
		web_.Route{Path: "/page", Permission: web_.Read, Handler: web_.HandleJSON(BackupPlanRestoreTaskPage(s))},
		web_.Route{Path: "/info", Permission: web_.Read, Handler: web_.Handle(BackupPlanRestoreTaskInfo(s))},
		web_.Route{Path: "/log", Permission: web_.Read, Handler: web_.Handle(BackupPlanRestoreTaskLog(s))},
		web_.Route{Path: "/delete", Permission: web_.Write, Handler: web_.Handle(BackupPlanRestoreTaskDelete(s))},
	)
}

func BackupPlanRestoreTaskCreate(s *svc.ServiceContext) func(fiber.Ctx, *logic.RestoreTaskInput) (map[string]any, error) {
	return func(c fiber.Ctx, input *logic.RestoreTaskInput) (map[string]any, error) {
		return logic.NewRestoreTaskService(c.Context(), s).Create(input)
	}
}

func BackupPlanRestoreTaskInfo(s *svc.ServiceContext) func(fiber.Ctx) (map[string]any, error) {
	return func(c fiber.Ctx) (map[string]any, error) {
		id, err := strconv.ParseInt(c.Query("id"), 10, 64)
		if err != nil {
			return nil, error_.NewCodeTextError(code_.ParamError, "恢复任务 Id 无效")
		}
		return logic.NewRestoreTaskService(c.Context(), s).Info(id)
	}
}
func BackupPlanRestoreTaskPage(s *svc.ServiceContext) func(fiber.Ctx, *logic.RestoreTaskPageQuery) (*logic.RestoreTaskPageResult, error) {
	return func(c fiber.Ctx, q *logic.RestoreTaskPageQuery) (*logic.RestoreTaskPageResult, error) {
		return logic.NewRestoreTaskService(c.Context(), s).Page(q)
	}
}
func BackupPlanRestoreTaskLog(s *svc.ServiceContext) func(fiber.Ctx) (map[string]any, error) {
	return func(c fiber.Ctx) (map[string]any, error) {
		id, err := strconv.ParseInt(c.Query("id"), 10, 64)
		if err != nil {
			return nil, error_.NewCodeTextError(code_.ParamError, "恢复任务 Id 无效")
		}
		return logic.NewRestoreTaskService(c.Context(), s).LogContent(id)
	}
}
func BackupPlanRestoreTaskDelete(s *svc.ServiceContext) func(fiber.Ctx) (fiber.Map, error) {
	return func(c fiber.Ctx) (fiber.Map, error) {
		id, err := strconv.ParseInt(c.Query("id"), 10, 64)
		if err != nil {
			return nil, error_.NewCodeTextError(code_.ParamError, "恢复任务 Id 无效")
		}
		if err := logic.NewRestoreTaskService(c.Context(), s).Delete(id); err != nil {
			return nil, err
		}
		return fiber.Map{}, nil
	}
}
func BackupPlanBackupPlanList(s *svc.ServiceContext) func(fiber.Ctx) ([]logic.BackupPlanSimple, error) {
	return func(c fiber.Ctx) ([]logic.BackupPlanSimple, error) {
		return logic.NewBackupPlanService(c.Context(), s).List()
	}
}

// BackupPlanBackupPlanLogContent 返回指定备份运行记录的可读日志和 Restic summary。
// @Summary 查询备份日志详情
// @Description 返回全量可读执行日志以及解析后的 Restic summary 对象。
// @Tags 备份计划
// @Accept json
// @Produce json
// @Param id query int true "运行记录 Id"
// @Success 200 {object} map[string]interface{}
// @Router /api/plan/run/log [post]
func BackupPlanBackupPlanLogContent(s *svc.ServiceContext) func(fiber.Ctx) (map[string]any, error) {
	return func(c fiber.Ctx) (map[string]any, error) {
		id, err := strconv.ParseInt(c.Query("id"), 10, 64)
		if err != nil {
			return nil, error_.NewCodeTextError(code_.ParamError, "运行记录 Id 无效")
		}
		return logic.NewBackupPlanService(c.Context(), s).LogContent(id)
	}
}
func BackupPlanBackupPlanLogPage(s *svc.ServiceContext) func(fiber.Ctx, *logic.BackupTaskPageQuery) (*logic.BackupTaskPageResult, error) {
	return func(c fiber.Ctx, q *logic.BackupTaskPageQuery) (*logic.BackupTaskPageResult, error) {
		return logic.NewBackupPlanService(c.Context(), s).LogPage(q)
	}
}
func BackupPlanBackupPlanRun(s *svc.ServiceContext) func(fiber.Ctx, *struct{}) (map[string]any, error) {
	return func(c fiber.Ctx, _ *struct{}) (map[string]any, error) {
		defer web_.AuditLog(c, "执行备份计划")
		id, err := strconv.ParseInt(c.Query("id"), 10, 64)
		if err != nil {
			return nil, error_.NewCodeTextError(code_.ParamError, "备份计划 Id 无效")
		}
		return logic.NewBackupPlanService(c.Context(), s).Run(id)
	}
}
func BackupPlanBackupPlanLog(s *svc.ServiceContext) func(fiber.Ctx) (map[string]any, error) {
	return func(c fiber.Ctx) (map[string]any, error) {
		id, err := strconv.ParseInt(c.Query("id"), 10, 64)
		if err != nil {
			return nil, error_.NewCodeTextError(code_.ParamError, "运行记录 Id 无效")
		}
		return logic.NewBackupPlanService(c.Context(), s).Log(id)
	}
}
func BackupPlanBackupPlanPage(s *svc.ServiceContext) func(fiber.Ctx, *logic.BackupPlanPageQuery) (*logic.BackupPlanPageResult, error) {
	return func(c fiber.Ctx, q *logic.BackupPlanPageQuery) (*logic.BackupPlanPageResult, error) {
		return logic.NewBackupPlanService(c.Context(), s).Page(q)
	}
}
func BackupPlanBackupPlanInfo(s *svc.ServiceContext) func(fiber.Ctx) (map[string]any, error) {
	return func(c fiber.Ctx) (map[string]any, error) {
		id, err := strconv.ParseInt(c.Query("id"), 10, 64)
		if err != nil {
			return nil, error_.NewCodeTextError(code_.ParamError, "备份计划 Id 无效")
		}
		return logic.NewBackupPlanService(c.Context(), s).Info(id)
	}
}
func BackupPlanBackupPlanCreate(s *svc.ServiceContext) func(fiber.Ctx, *logic.BackupPlanInput) (map[string]any, error) {
	return func(c fiber.Ctx, in *logic.BackupPlanInput) (map[string]any, error) {
		defer web_.AuditLog(c, "创建备份计划")
		return logic.NewBackupPlanService(c.Context(), s).Create(in)
	}
}
func BackupPlanBackupPlanUpdate(s *svc.ServiceContext) func(fiber.Ctx, *logic.BackupPlanInput) (map[string]any, error) {
	return func(c fiber.Ctx, in *logic.BackupPlanInput) (map[string]any, error) {
		defer web_.AuditLog(c, "更新备份计划")
		id, err := strconv.ParseInt(c.Query("id"), 10, 64)
		if err != nil {
			return nil, error_.NewCodeTextError(code_.ParamError, "备份计划 Id 无效")
		}
		return logic.NewBackupPlanService(c.Context(), s).Update(id, in)
	}
}
func BackupPlanBackupPlanDelete(s *svc.ServiceContext) func(fiber.Ctx) (fiber.Map, error) {
	return func(c fiber.Ctx) (fiber.Map, error) {
		defer web_.AuditLog(c, "删除备份计划")
		id, err := strconv.ParseInt(c.Query("id"), 10, 64)
		if err != nil {
			return nil, error_.NewCodeTextError(code_.ParamError, "备份计划 Id 无效")
		}
		if err = logic.NewBackupPlanService(c.Context(), s).Delete(id); err != nil {
			return nil, err
		}
		return fiber.Map{}, nil
	}
}
