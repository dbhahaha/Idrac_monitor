package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/idrac/idrac-admin/internal/config"
	"github.com/idrac/idrac-admin/internal/pkg/logger"
	"github.com/idrac/idrac-admin/internal/task"
	"go.uber.org/zap"
)

func main() {
	cfgPath := flag.String("c", "configs/config.yaml", "config file path")
	connCron := flag.String("conn-cron", "@every 5m", "BMC 连通性巡检周期")
	fullCron := flag.String("full-cron", "@every 15m", "完整采集周期")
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

	sch := task.NewScheduler(task.SchedulerConfig{
		RedisOpt:      task.NewRedisOpt(&cfg.Redis),
		ConnCheckCron: *connCron,
		FullCron:      *fullCron,
	})

	logger.L.Info("scheduler starting",
		zap.String("conn_cron", *connCron),
		zap.String("full_cron", *fullCron))

	if err := sch.Start(); err != nil {
		logger.L.Fatal("scheduler start failed", zap.Error(err))
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	sch.Shutdown()
	logger.L.Info("scheduler stopped")
}
