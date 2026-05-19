package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/hibiken/asynq"
	"github.com/idrac/idrac-admin/internal/bootstrap"
	"github.com/idrac/idrac-admin/internal/config"
	"github.com/idrac/idrac-admin/internal/pkg/crypto"
	"github.com/idrac/idrac-admin/internal/pkg/logger"
	alertsvc "github.com/idrac/idrac-admin/internal/service/alert"
	connsvc "github.com/idrac/idrac-admin/internal/service/connchecker"
	hwsvc "github.com/idrac/idrac-admin/internal/service/hardware"
	notifysvc "github.com/idrac/idrac-admin/internal/service/notify"
	rulesvc "github.com/idrac/idrac-admin/internal/service/rule"
	srvsvc "github.com/idrac/idrac-admin/internal/service/server"
	"github.com/idrac/idrac-admin/internal/task"
	tsdbfactory "github.com/idrac/idrac-admin/internal/tsdb/factory"
	"go.uber.org/zap"
)

func main() {
	cfgPath := flag.String("c", "configs/config.yaml", "config file path")
	concurrency := flag.Int("concurrency", 50, "worker concurrency")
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

	db, err := bootstrap.InitDB(cfg)
	if err != nil {
		logger.L.Fatal("init mysql failed", zap.Error(err))
	}

	cipher, err := crypto.NewCipher(cfg.Crypto.Key)
	if err != nil {
		logger.L.Fatal("init cipher failed", zap.Error(err))
	}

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
	ruleSvc := rulesvc.New(db, alertSvc)

	redisOpt := task.NewRedisOpt(&cfg.Redis)
	enqueuer := asynq.NewClient(redisOpt)
	defer enqueuer.Close()

	handler := task.NewHandler(serverSvc, connSvc, hwSvc, alertSvc, notifySvc, ruleSvc, enqueuer)

	mux := asynq.NewServeMux()
	handler.Register(mux)

	server := asynq.NewServer(
		redisOpt,
		asynq.Config{
			Concurrency: *concurrency,
			Queues:      map[string]int{"default": 10},
		},
	)

	logger.L.Info("worker starting", zap.Int("concurrency", *concurrency))
	if err := server.Run(mux); err != nil {
		logger.L.Fatal("worker run failed", zap.Error(err))
	}
}
