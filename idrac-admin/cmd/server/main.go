package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/idrac/idrac-admin/internal/api"
	"github.com/idrac/idrac-admin/internal/bootstrap"
	"github.com/idrac/idrac-admin/internal/config"
	"github.com/idrac/idrac-admin/internal/pkg/auth"
	"github.com/idrac/idrac-admin/internal/pkg/crypto"
	"github.com/idrac/idrac-admin/internal/pkg/logger"
	alertsvc "github.com/idrac/idrac-admin/internal/service/alert"
	auditsvc "github.com/idrac/idrac-admin/internal/service/audit"
	connsvc "github.com/idrac/idrac-admin/internal/service/connchecker"
	dcsvc "github.com/idrac/idrac-admin/internal/service/dc"
	hwsvc "github.com/idrac/idrac-admin/internal/service/hardware"
	maintsvc "github.com/idrac/idrac-admin/internal/service/maint"
	notifysvc "github.com/idrac/idrac-admin/internal/service/notify"
	reportsvc "github.com/idrac/idrac-admin/internal/service/report"
	lifecyclesvc "github.com/idrac/idrac-admin/internal/service/lifecycle"
	rulesvc "github.com/idrac/idrac-admin/internal/service/rule"
	srvsvc "github.com/idrac/idrac-admin/internal/service/server"
	settingsvc "github.com/idrac/idrac-admin/internal/service/setting"
	ssosvc "github.com/idrac/idrac-admin/internal/service/sso"
	tenantsvc "github.com/idrac/idrac-admin/internal/service/tenant"
	usersvc "github.com/idrac/idrac-admin/internal/service/user"
	"github.com/idrac/idrac-admin/internal/task"
	tsdbfactory "github.com/idrac/idrac-admin/internal/tsdb/factory"
	"go.uber.org/zap"
)

func main() {
	cfgPath := flag.String("c", "configs/config.yaml", "config file path")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		fmt.Printf("load config failed: %v\n", err)
		os.Exit(1)
	}

	if err := logger.Init(cfg.Log.Level, cfg.Log.File); err != nil {
		fmt.Printf("init logger failed: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()
	logger.L.Info("config loaded", zap.String("mode", cfg.App.Mode))

	db, err := bootstrap.InitDB(cfg)
	if err != nil {
		logger.L.Fatal("init mysql failed", zap.Error(err))
	}
	if err := bootstrap.AutoMigrate(db); err != nil {
		logger.L.Fatal("auto migrate failed", zap.Error(err))
	}
	if err := bootstrap.EnsureAdmin(db, cfg.App.AdminInitPassword); err != nil {
		logger.L.Fatal("ensure admin failed", zap.Error(err))
	}

	cipher, err := crypto.NewCipher(cfg.Crypto.Key)
	if err != nil {
		logger.L.Fatal("init cipher failed", zap.Error(err))
	}

	jm := auth.NewJWTManager(cfg.JWT.Secret, cfg.JWT.AccessExpire, cfg.JWT.RefreshExpire)
	userSvc := usersvc.New(db)
	serverSvc := srvsvc.New(db, cipher)
	connSvc := connsvc.New(serverSvc)
	alertSvc := alertsvc.New(db)
	notifySvc := notifysvc.New(db)
	ts, err := tsdbfactory.Build(&cfg.TSDB, db)
	if err != nil {
		logger.L.Fatal("tsdb init failed", zap.Error(err))
	}
	logger.L.Info("tsdb driver ready", zap.String("driver", ts.Name()))
	hwSvc := hwsvc.New(db, serverSvc, ts)
	dcSvc := dcsvc.New(db)
	ruleSvc := rulesvc.New(db, alertSvc)
	maintSvc := maintsvc.New(db, alertSvc)
	auditSvc := auditsvc.New(db)
	reportSvc := reportsvc.New(db)
	ssoSvc := ssosvc.New(db)
	tenantSvc := tenantsvc.New(db)
	lcSvc := lifecyclesvc.New(db)
	settingSvc := settingsvc.New(db, cfg.App.CollectInterval)
	logger.L.Info("settings ready",
		zap.Int("collect_interval_minutes", settingSvc.CollectInterval()),
		zap.Int("config_default_minutes", cfg.App.CollectInterval))

	asynqClient := task.NewClient(&cfg.Redis)
	defer asynqClient.Close()

	r := api.NewRouter(cfg.App.Mode, &api.Deps{
		UserSvc:   userSvc,
		SrvSvc:    serverSvc,
		ConnSvc:   connSvc,
		HwSvc:     hwSvc,
		AlertSvc:  alertSvc,
		NotifySvc: notifySvc,
		DcSvc:     dcSvc,
		RuleSvc:   ruleSvc,
		MaintSvc:  maintSvc,
		AuditSvc:  auditSvc,
		ReportSvc: reportSvc,
		SSOSvc:    ssoSvc,
		TenantSvc:  tenantSvc,
		LCSvc:      lcSvc,
		SettingSvc: settingSvc,
		JWT:        jm,
		Asynq:      asynqClient,
	})

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.App.Port),
		Handler: r,
	}

	go func() {
		logger.L.Info("server starting", zap.Int("port", cfg.App.Port))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.L.Fatal("server listen failed", zap.Error(err))
		}
	}()

	// 内嵌定时采集：周期间隔来自 settingSvc（可在 UI 上动态修改，立即生效）。
	// 每 N 分钟遍历所有服务器跑一次完整采集（温度 / 功耗 / 事件 / 硬件清单），
	// 让单进程部署也能持续填充温度趋势 / 功耗趋势数据。
	// settingSvc.CollectInterval() 返回 0 表示禁用，启动后改大于 0 会自动激活。
	inlineCollectCtx, inlineCollectCancel := context.WithCancel(context.Background())
	defer inlineCollectCancel()
	go runInlineCollector(inlineCollectCtx, serverSvc, hwSvc, settingSvc)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	logger.L.Info("server shutting down", zap.String("hint", "等待已有 HTTP 连接结束，超时后将强制关闭"))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			logger.L.Warn("graceful shutdown timed out, forcing close",
				zap.Duration("grace_period", 30*time.Second),
				zap.String("hint", "常见原因：未结束的请求、SSE、或下游 MySQL/Redis 阻塞；可检查活跃连接"))
		} else {
			logger.L.Warn("graceful shutdown error, forcing close", zap.Error(err))
		}
		if cerr := srv.Close(); cerr != nil {
			logger.L.Error("server close failed", zap.Error(cerr))
		}
		logger.L.Info("server stopped (forced)")
	} else {
		logger.L.Info("server stopped (graceful)")
	}
}

// runInlineCollector 内嵌的定时采集循环：单机部署也能持续填充温度 / 功耗趋势。
// 采集间隔由 settingSvc 动态提供，UI 改了之后通过 settingSvc.Subscribe 通知本循环，
// 不需要重启进程就能生效。settingSvc.CollectInterval()==0 表示暂停采集。
// 启动后延迟 5s 跑一次首采，避开启动时的连接初始化抖动。
func runInlineCollector(
	ctx context.Context,
	srvSvc *srvsvc.Service,
	hwSvc *hwsvc.Service,
	settingSvc *settingsvc.Service,
) {
	change := settingSvc.Subscribe()
	logger.L.Info("inline_collector started",
		zap.Int("initial_interval_min", settingSvc.CollectInterval()))

	runOnce := func() {
		list, err := srvSvc.ListAll()
		if err != nil {
			logger.L.Warn("inline_collector list_servers_err", zap.Error(err))
			return
		}
		logger.L.Info("inline_collector tick", zap.Int("server_count", len(list)))
		for _, srv := range list {
			if ctx.Err() != nil {
				return
			}
			if srv.BMCIP == "" {
				continue
			}
			// 每台单独限时，避免某台卡死拖累整体
			taskCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
			_, err := hwSvc.Collect(taskCtx, srv.ID)
			cancel()
			if err != nil {
				logger.L.Warn("inline_collector collect_err",
					zap.Uint64("server_id", srv.ID),
					zap.String("bmc_ip", srv.BMCIP),
					zap.Error(err))
			}
		}
	}

	// 计算 ticker 等待时间。0 / 负值代表"暂停"，此时阻塞等设置变更。
	makeTimer := func() (*time.Timer, bool) {
		min := settingSvc.CollectInterval()
		if min <= 0 {
			return nil, false
		}
		return time.NewTimer(time.Duration(min) * time.Minute), true
	}

	// 首次采集稍延迟，等服务和连接池就绪
	select {
	case <-time.After(5 * time.Second):
		if settingSvc.CollectInterval() > 0 {
			runOnce()
		}
	case <-ctx.Done():
		return
	}

	for {
		timer, enabled := makeTimer()
		if !enabled {
			// 采集已禁用：阻塞等待设置变更 / 退出信号
			logger.L.Info("inline_collector paused (interval=0)")
			select {
			case <-ctx.Done():
				return
			case <-change:
				logger.L.Info("inline_collector interval changed",
					zap.Int("new_interval_min", settingSvc.CollectInterval()))
				continue
			}
		}
		select {
		case <-ctx.Done():
			timer.Stop()
			logger.L.Info("inline_collector stopped")
			return
		case <-change:
			// 设置变化，重置定时器；如果新值大于 0 则不立刻跑，等下个周期，
			// 避免管理员误改触发雪崩。
			timer.Stop()
			logger.L.Info("inline_collector interval changed",
				zap.Int("new_interval_min", settingSvc.CollectInterval()))
			continue
		case <-timer.C:
			runOnce()
		}
	}
}
