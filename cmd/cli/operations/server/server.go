// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      caiyan <caiyan@chandao.com>

package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/quicklyon/kingpin/v2"

	"github.com/easysoft/gitfox-community/app/api/router"
	pipelineLogger "github.com/easysoft/gitfox-community/app/pipeline/logger"

	artifactSvc "github.com/easysoft/gitfox-community/app/service/artifact"
	cronSvc "github.com/easysoft/gitfox-community/app/service/cron"
	importerSvc "github.com/easysoft/gitfox-community/app/service/importer"
	pipelineSvc "github.com/easysoft/gitfox-community/app/service/pipeline"
	"github.com/easysoft/gitfox-community/pkg/config"
	"github.com/easysoft/gitfox-community/pkg/errors"
	"github.com/easysoft/gitfox-community/pkg/i18n"
	clii18n "github.com/easysoft/gitfox-community/pkg/i18n/cli"
	pkgserver "github.com/easysoft/gitfox-community/pkg/server"
)

type command struct {
	mode     string
	enableCI bool
}

func (c *command) run(*kingpin.ParseContext) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 监听系统中断信号（拦截 Ctrl+C / Systemd 停止）
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-quit
		// 收到信号后通过 context 触发内部停止
		cancel()
	}()

	mode := c.mode
	if filepath.IsAbs(c.mode) {
		config.SetConfigDir(filepath.Dir(c.mode))
		mode = filepath.Base(c.mode)
	}

	// 直接通过二进制/server 命令或 systemd 启动时，也在加载配置前补齐流水线认证密码。
	if mode != config.Debug {
		changed, err := config.EnsurePipelineAuthPassword(mode)
		if err != nil {
			return fmt.Errorf("ensure pipeline auth password: %w", err)
		}
		if changed {
			fmt.Fprintf(os.Stderr, "[Server] generated pipeline auth password for mode %s\n", mode)
		}
	}

	return RunServerWithContext(ctx, mode, c.enableCI, nil)
}

// RunServerWithContext 是社区版 GitFox 的启动入口。
// 它通过 ctx 控制生命周期：当 ctx 被 cancel 时，执行优雅关机。
// onReady 是一个可选的回调函数，当网络端口挂载完毕、正式开始监听时触发。
func RunServerWithContext(ctx context.Context, mode string, enableCI bool, onReady func()) error {
	app, cleanup, err := NewApp(mode)
	if err != nil {
		// 检查是否是配置文件不存在错误
		if errors.GetType(err) == errors.ConfigNotFoundError {
			fmt.Fprintf(os.Stderr, "panic: %v\n", err)
			os.Exit(1)
		}
		// 这里无法使用 app.SystemLog 因为 app 初始化失败，只能使用 fmt.Printf
		fmt.Printf("[Server] Failed to initialize app server: %v\n", err)
		panic(err)
	}
	return RunWithApp(ctx, app, cleanup, mode, enableCI, onReady)
}

// RunWithApp 是 GitFox 的通用启动引擎，接收一个已装配好的 App。
// 社区版通过 NewApp 装配，overlay 版本（企业版）可通过自己的注入器装配后复用此函数。
// 它通过 ctx 控制生命周期：当 ctx 被 cancel 时，执行优雅关机。
// onReady 是一个可选的回调函数，当网络端口挂载完毕、正式开始监听时触发。
func RunWithApp(ctx context.Context, app *App, cleanup func(), mode string, enableCI bool, onReady func()) error {
	defer func() {
		app.SystemLog.Info("[Server] Cleaning up resources...")
		cleanup()
		// Flush 日志确保所有异步日志都被写入
		_ = app.SystemLog.Flush()
	}()

	// 1. 数据迁移
	app.runMigrations()

	// 2. 注册后台任务处理器
	app.registerJobHandlers()

	// 3. 注册定时任务
	app.registerRecurringJobs(ctx)

	// 启动 Job Scheduler
	app.SystemLog.Info("[Server] Starting job scheduler...")
	jobSchedulerCtx, cancelJobScheduler := context.WithCancel(context.Background())
	defer cancelJobScheduler() // Ensure context is canceled on all return paths
	jobSchedulerErrors := make(chan error, 1)

	go func() {
		if err := app.JobScheduler.Run(jobSchedulerCtx); err != nil && err != context.Canceled {
			app.SystemLog.Errorw("[Server] Job scheduler error", "error", err)
			jobSchedulerErrors <- err
		}
	}()
	app.SystemLog.Info("[Server] Job scheduler started")

	// 启动 HTTP 服务器
	addr := fmt.Sprintf("%s:%d", app.SystemConfig.Server.Host, app.SystemConfig.Server.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: router.NewRouter(mode, app.APILog.SugaredMateLogger, app.Controller, app.ContainerHandler, app.MavenHandler, app.SystemConfig),
	}

	// 创建错误通道用于捕获服务器启动错误
	serverErrors := make(chan error, 3) // 增加容量以支持 HTTP、SSH 和 JobScheduler

	// 在 goroutine 中启动 HTTP 服务器
	go func() {
		app.SystemLog.Infow("[Server] Starting HTTP server", "address", addr)
		// 显式 Listen + WrapChunkedFix：在 net/http 解析请求前修复 docker 28
		// PATCH/PUT 漏带 Transfer-Encoding 的兼容问题（OCI Registry blob 续传）。
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			app.SystemLog.Errorw("[Server] HTTP listen failed", "error", err)
			serverErrors <- err
			return
		}
		ln = pkgserver.WrapChunkedFix(ln)
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			app.SystemLog.Errorw("[Server] HTTP server error", "error", err)
			serverErrors <- err
		}
	}()

	// 在 goroutine 中启动 SSH 服务器(如果配置启用)
	if app.SystemConfig.SSH.Enable {
		go func() {
			sshAddr := fmt.Sprintf("%s:%d", app.SystemConfig.SSH.Host, app.SystemConfig.SSH.Port)
			app.SystemLog.Infow("[Server] Starting SSH server", "address", sshAddr)
			if err := app.SSHServer.ListenAndServe(); err != nil {
				app.SystemLog.Errorw("[Server] SSH server error", "error", err)
				serverErrors <- err
			}
		}()
	} else {
		app.SystemLog.Info("[Server] SSH server is disabled in configuration")
	}

	pollerCtx, cancelPoller := context.WithCancel(context.Background())
	defer cancelPoller()
	if enableCI {
		// start poller for CI build executions (non-critical for API)
		go app.Poller.Poll(
			pipelineLogger.WithWrappedLogger(pollerCtx),
			int(app.SystemConfig.Ci.ParallelWorkers),
		)
	}

	// 当主业务模块挂载成功时，通知外部组件
	if onReady != nil {
		onReady()
	}

	// 阻塞等待：等待外部取消请求或内部子服务抛出致命错误
	select {
	case <-ctx.Done():
		app.SystemLog.Info("[Server] Context canceled, initiating graceful shutdown...")
	case err := <-serverErrors:
		app.SystemLog.Errorw("[Server] Server error occurred", "error", err)
		return err
	case err := <-jobSchedulerErrors:
		app.SystemLog.Errorw("[Server] Job scheduler error occurred", "error", err)
		return err
	}

	// 使用 context 通知服务器在配置的超时时间内完成当前请求
	shutdownTimeout := app.SystemConfig.Server.ShutdownTimeout
	if shutdownTimeout == 0 {
		// 如果配置文件中未设置，使用默认值 5 秒
		shutdownTimeout = 5 * time.Second
	}
	// 使用新的带超时的 context 来执行优雅关机操作
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer shutdownCancel()

	app.SystemLog.Infow("[Server] Gracefully shutting down", "timeout", shutdownTimeout)

	// 关闭 HTTP 服务器
	if err := srv.Shutdown(shutdownCtx); err != nil {
		app.SystemLog.Errorw("[Server] HTTP server forced to shutdown", "error", err)
		// 不直接返回,继续清理其他资源
	} else {
		app.SystemLog.Info("[Server] HTTP server shutdown completed")
	}

	// 关闭 SSH 服务器(如果已启用)
	if app.SystemConfig.SSH.Enable {
		app.SystemLog.Info("[Server] Shutting down SSH server...")
		if err := app.SSHServer.Shutdown(shutdownCtx); err != nil {
			app.SystemLog.Errorw("[Server] SSH server forced to shutdown", "error", err)
		} else {
			app.SystemLog.Info("[Server] SSH server shutdown completed")
		}
	}

	// 停止 CI Poller
	app.SystemLog.Info("[Server] Stopping CI poller...")
	cancelPoller()
	app.SystemLog.Info("[Server] CI poller shutdown completed")

	// 关闭事件系统（取消所有事件消费者）
	app.SystemLog.Info("[Server] Stopping event system...")
	app.EventContext.Cancel()
	app.SystemLog.Info("[Server] Event system shutdown completed")

	// 停止 Job Scheduler
	app.SystemLog.Info("[Server] Stopping job scheduler...")
	app.JobScheduler.WaitJobsDone(shutdownCtx)
	app.SystemLog.Info("[Server] Job scheduler shutdown completed")

	return nil
}

// runMigrations 执行启动时的数据迁移任务。
func (app *App) runMigrations() {
	migrateCtx := context.Background()

	if err := app.ScanRuleSvc.Migrate(migrateCtx); err != nil {
		app.SystemLog.Errorw("[Server] Failed to migrate scan rules", "error", err)
		panic(err)
	}

	if err := app.PipelineService.Migrate(migrateCtx, app.SystemConfig.Ci.PluginsZipUrl); err != nil {
		app.SystemLog.Errorw("[Server] Failed to migrate plugins", "error", err)
		panic(err)
	}

	if err := app.TokenStore.SetDevopsToken(migrateCtx); err != nil {
		app.SystemLog.Errorw("[Server] Failed to set devops token", "error", err)
		panic(err)
	}

	// 迁移过来的代码库导入
	if err := app.RepoImporterSvc.Migrate(migrateCtx); err != nil {
		app.SystemLog.Errorw("[Server] Failed to migrate repo, please check the default.log for the specific reason for the failure.", "error", err)
	}
}

// registerJobHandlers 注册后台任务处理器（Pipeline Cron、Scan Cron、Artifact GC）。
func (app *App) registerJobHandlers() {
	if err := cronSvc.RegisterPipelineHandler(
		app.JobScheduler, app.Triggerer, app.PipelineService, app.RepoService); err != nil {
		app.SystemLog.Errorw("[Server] Failed to register pipeline cron handler", "error", err)
		panic(err)
	}

	if err := cronSvc.RegisterGitlabPipelineHandler(
		app.JobScheduler, app.Triggerer, app.PipelineService, app.RepoService, app.SystemConfig.Devops, app.TokenStore); err != nil {
		app.SystemLog.Errorw("[Server] Failed to register GitLab pipeline cron handler", "error", err)
		panic(err)
	}

	if err := cronSvc.RegisterJenkinsPipelineHandler(
		app.JobScheduler, app.Triggerer, app.PipelineService, app.RepoService, app.SystemConfig.Devops, app.TokenStore); err != nil {
		app.SystemLog.Errorw("[Server] Failed to register Jenkins pipeline cron handler", "error", err)
		panic(err)
	}

	if err := cronSvc.RegisterPipelineSyncHandler(
		app.JobScheduler, app.SystemConfig.Devops, app.TokenStore); err != nil {
		app.SystemLog.Errorw("[Server] Failed to register external pipeline sync handler", "error", err)
		panic(err)
	}

	if err := cronSvc.RegisterScanHandler(
		app.JobScheduler, app.ScanTaskSvc, app.ScanPlanSvc, app.ScanTriggerStore, app.RepoService); err != nil {
		app.SystemLog.Errorw("[Server] Failed to register scan cron handler", "error", err)
		panic(err)
	}

	if err := cronSvc.RegisterArtifactGCHandler(app.JobScheduler, app.ArtifactService); err != nil {
		app.SystemLog.Errorw("[Server] Failed to register artifact GC handler", "error", err)
		panic(err)
	}

	if err := app.JobScheduler.RegisterHandler(importerSvc.JobType, app.RepoImporterSvc); err != nil {
		app.SystemLog.Errorw("[Server] Failed to register repo importer handler", "error", err)
		panic(err)
	}

	mirrorSyncHandler := app.RepoImporterSvc.NewMirrorSyncHandler()
	if err := app.JobScheduler.RegisterHandler(importerSvc.JobTypeMirrorSync, mirrorSyncHandler); err != nil {
		app.SystemLog.Errorw("[Server] Failed to register mirror sync handler", "error", err)
		panic(err)
	}
	if err := app.JobScheduler.RegisterHandler(importerSvc.JobTypeMirrorSyncCron, mirrorSyncHandler); err != nil {
		app.SystemLog.Errorw("[Server] Failed to register mirror sync cron handler", "error", err)
		panic(err)
	}
}

// registerRecurringJobs 注册定时调度任务。
func (app *App) registerRecurringJobs(ctx context.Context) {
	// 制品库 GC：北京时间每天 02:00 触发一次（cron 在 CST 下解析）。
	if err := app.JobScheduler.AddRecurringWithData(
		ctx,
		artifactSvc.JobUIDArtifactGC,
		artifactSvc.JobTypeArtifactGC,
		"{\"retention_time\":0}",
		artifactSvc.JobCronArtifactGC,
		time.Duration(artifactSvc.ArtifactGCJobMaxDurationSeconds)*time.Second,
	); err != nil {
		app.SystemLog.Errorw("[Server] Failed to register artifact GC recurring job", "error", err)
		panic(err)
	}

	// 外部流水线同步：每 5 分钟触发一次
	if err := app.JobScheduler.AddRecurringWithData(
		ctx,
		pipelineSvc.JobUIDPipelineSync,
		pipelineSvc.JobPipelineSyncCron,
		"",
		pipelineSvc.JobCronPipelineSync,
		pipelineSvc.JobPipelineSyncMaxDuration,
	); err != nil {
		app.SystemLog.Errorw("[Server] Failed to register pipeline sync recurring job", "error", err)
		panic(err)
	}

	// TODO: 重新协商方案 启动时对账：确保所有 trigger 的 cron job 与 DB 一致（修复上次异常退出可能导致的不一致）
	// app.SystemLog.Info("[Server] Reconciling pipeline cron jobs...")
	// if err := app.PipelineService.ReconcileCronJobs(context.Background()); err != nil {
	// 	app.SystemLog.Errorw("[Server] Failed to reconcile pipeline cron jobs", "error", err)
	// 	panic(err)
	// }
	// app.SystemLog.Info("[Server] Pipeline cron jobs reconciled")
}

// Register the server command.
func Register(app *kingpin.Application) {
	c := new(command)

	cmd := app.Command(clii18n.T(i18n.CliServer), clii18n.T(i18n.CliServerDescription)).
		Default().
		Action(c.run).Hidden()

	cmd.Arg("mode", clii18n.T(i18n.CliServerModeArg)).
		Default("dev").
		StringVar(&c.mode)

	cmd.Flag("enable-ci", clii18n.T(i18n.CliServerEnableCiFlag)).
		Default("true").
		Envar("ENABLE_CI").
		BoolVar(&c.enableCI)
}
