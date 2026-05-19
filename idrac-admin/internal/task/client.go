package task

import (
	"github.com/hibiken/asynq"
	"github.com/idrac/idrac-admin/internal/config"
)

// NewRedisOpt 返回 Asynq Redis 连接配置
func NewRedisOpt(cfg *config.RedisConfig) asynq.RedisConnOpt {
	return asynq.RedisClientOpt{
		Addr:     cfg.Addr(),
		Password: cfg.Password,
		DB:       cfg.DB,
		PoolSize: cfg.PoolSize,
	}
}

// NewClient 创建 Asynq 客户端
func NewClient(cfg *config.RedisConfig) *asynq.Client {
	return asynq.NewClient(NewRedisOpt(cfg))
}
