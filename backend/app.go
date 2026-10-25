package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"runtime/debug"

	adminui "octoback/octoback/internal/admin"
	"octoback/octoback/internal/base/db_"
	"octoback/octoback/internal/base/log_"
	"octoback/octoback/internal/base/web_"
	"octoback/octoback/internal/config"
	"octoback/octoback/internal/handler"
	"octoback/octoback/internal/models"
	"octoback/octoback/internal/modules/auto"
	"octoback/octoback/internal/modules/plugin"
	"octoback/octoback/internal/modules/setting"
	"octoback/octoback/internal/plugins"
	"octoback/octoback/internal/svc"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/static"
	"go.uber.org/zap"
)

// @title OctoBack API
// @version 1.0
// @description OctoBack 的认证与用户管理 API。
// @BasePath /
// @schemes http
// @securityDefinitions.apikey bearerAuth
// @in header
// @name Authorization
// @description 输入 JWT，格式为 "Bearer {token}"。

var (
	port      = flag.String("port", "", "覆盖配置中的监听地址")
	mode      = flag.String("mode", getenv("APP_MODE", "dev"), "运行模式")
	configDir = flag.String("config", "./etc", "配置文件目录")
	prod      = flag.Bool("prod", false, "启用 Fiber prefork")
	adminMode = flag.Bool("admin", false, "进入终端管理界面")
)

func main() {
	flag.Parse()
	cfg, err := config.Load(*configDir, *mode)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "加载配置失败: %v\n", err)
		return
	}
	if _, err := log_.InitZap(log_.ZapConfig{
		Mode:      cfg.Mode,
		Directory: cfg.Log.Directory,
		Level:     cfg.Log.Level,
	}); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "初始化日志失败: %v\n", err)
		return
	}
	defer log_.ToDefer()
	listenAddr := cfg.Server.Port
	if *port != "" {
		listenAddr = *port
	}
	if listenAddr == "" {
		listenAddr = ":3000"
	}
	databasePath := cfg.Database.Path
	if databasePath == "" {
		databasePath = "./data/db.sqlite"
	}
	database, err := db_.OpenSQLite(databasePath)
	if err != nil {
		log_.Logger.Error("连接数据库失败", zap.Error(err))
		return
	}
	if database.Migrator().HasTable("audit_logs") && !database.Migrator().HasTable("audit_log") {
		if err := database.Exec("ALTER TABLE audit_logs RENAME TO audit_log").Error; err != nil {
			log_.Logger.Error("迁移审计日志表失败", zap.Error(err))
			return
		}
	}
	if err := db_.Migrate(database, &models.SysUser{}, &models.SysSetting{}, &models.PluginInstance{}, &models.BackupPlan{}, &models.BackupTask{}, &models.BackupTaskLog{}, &models.RestoreTask{}, &models.RestoreTaskLog{}, &models.AuditLog{}, &models.RepositoryInfo{}); err != nil {
		log_.Logger.Error("初始化数据库失败", zap.Error(err))
		return
	}
	keys, err := setting.NewService(context.Background(), &svc.ServiceContext{Db: database}).InitializeKeys()
	if err != nil {
		log_.Logger.Error("初始化系统密钥失败", zap.Error(err))
		return
	}
	authConfig, err := web_.NewConfig(keys.JWTSecret, cfg.Auth.TokenTTL)
	if err != nil {
		log_.Logger.Error("初始化认证配置失败", zap.Error(err))
		return
	}
	if *adminMode {
		if err := adminui.Run(database, os.Stdin, os.Stdout); err != nil {
			log_.Logger.Error("管理界面退出", zap.Error(err))
		}
		return
	}

	app := fiber.New(fiber.Config{ErrorHandler: web_.ErrorHandler})
	app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
		StackTraceHandler: func(_ fiber.Ctx, value any) {
			log_.Logger.Error("请求处理发生 panic", zap.Any("panic", value), zap.ByteString("stack", debug.Stack()))
		},
	}))
	app.Use(log_.HTTPMiddleware())
	pluginRegistry := plugin.NewRegistry()
	if err := plugins.RegisterAll(pluginRegistry); err != nil {
		log_.Logger.Error("注册插件失败", zap.Error(err))
		return
	}
	serviceContext := &svc.ServiceContext{Db: database, Auth: authConfig, Plugins: pluginRegistry, Restic: cfg.Restic, PluginMasterKey: keys.PluginMasterKey}
	stopAuto, autoErr := auto.Start(serviceContext)
	if autoErr != nil {
		log_.Logger.Error("注册备份计划定时任务失败", zap.Error(autoErr))
		return
	}
	defer stopAuto()
	handler.Register(app, serviceContext)
	app.Get("/*", static.New("static/public", static.Config{FS: publicFiles}))

	log_.Logger.Info("OctoBack 启动", zap.String("mode", cfg.Mode), zap.String("address", listenAddr))
	if err := app.Listen(listenAddr, fiber.ListenConfig{EnablePrefork: *prod}); err != nil {
		log_.Logger.Error("服务停止", zap.Error(err))
	}
}

func getenv(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
