package task

import (
	"fmt"

	"github.com/hibiken/asynq"
)

// SchedulerConfig 调度器配置
type SchedulerConfig struct {
	RedisOpt asynq.RedisConnOpt
	// Cron 表达式
	ConnCheckCron string // 例如 "@every 5m"
	FullCron      string // 例如 "@every 15m"
}

// NewScheduler 创建 Asynq 周期调度器
func NewScheduler(cfg SchedulerConfig) *asynq.Scheduler {
	if cfg.ConnCheckCron == "" {
		cfg.ConnCheckCron = "@every 5m"
	}
	if cfg.FullCron == "" {
		cfg.FullCron = "@every 15m"
	}
	sch := asynq.NewScheduler(cfg.RedisOpt, &asynq.SchedulerOpts{})

	connTask, _ := NewScheduleAll("conn")
	fullTask, _ := NewScheduleAll("full")
	if _, err := sch.Register(cfg.ConnCheckCron, connTask); err != nil {
		fmt.Printf("[scheduler] register conn check failed: %v\n", err)
	}
	if _, err := sch.Register(cfg.FullCron, fullTask); err != nil {
		fmt.Printf("[scheduler] register full collect failed: %v\n", err)
	}
	return sch
}
