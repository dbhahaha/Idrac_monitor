package tsdb

import (
	"context"
	"time"
)

// Sample 单个采样点
type Sample struct {
	ServerID uint64
	Metric   string
	Labels   map[string]string
	Value    float64
	At       time.Time
}

// Point 查询返回点
type Point struct {
	T     int64   `json:"t"` // 毫秒
	Value float64 `json:"v"`
}

// Query 查询参数
type Query struct {
	ServerID uint64
	Metric   string
	From     time.Time
	To       time.Time
	Limit    int
}

// TSDB 时序后端接口
type TSDB interface {
	Write(ctx context.Context, samples []Sample) error
	Query(ctx context.Context, q Query) ([]Point, error)
	Name() string
}
