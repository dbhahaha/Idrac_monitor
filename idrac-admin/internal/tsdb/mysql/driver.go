package mysql

import (
	"context"
	"time"

	"github.com/idrac/idrac-admin/internal/model"
	"github.com/idrac/idrac-admin/internal/tsdb"
	"gorm.io/gorm"
)

type Driver struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Driver { return &Driver{db: db} }

func (d *Driver) Name() string { return "mysql" }

func (d *Driver) Write(_ context.Context, samples []tsdb.Sample) error {
	if len(samples) == 0 {
		return nil
	}
	rows := make([]*model.MetricSample, 0, len(samples))
	for _, s := range samples {
		t := s.At
		if t.IsZero() {
			t = time.Now()
		}
		rows = append(rows, &model.MetricSample{
			ServerID:  s.ServerID,
			Metric:    s.Metric,
			Value:     s.Value,
			Timestamp: t,
		})
	}
	return d.db.CreateInBatches(rows, 200).Error
}

func (d *Driver) Query(_ context.Context, q tsdb.Query) ([]tsdb.Point, error) {
	limit := q.Limit
	if limit <= 0 {
		limit = 2000
	}
	if limit > 50000 {
		limit = 50000
	}
	var rows []struct {
		Timestamp time.Time
		Value     float64
	}
	// 按 DESC 取最新 limit 个，避免 ASC + Limit 截掉最近数据的问题；
	// 之后翻转回 ASC 给前端绘图。
	if err := d.db.Model(&model.MetricSample{}).
		Where("server_id = ? AND metric = ? AND timestamp BETWEEN ? AND ?",
			q.ServerID, q.Metric, q.From, q.To).
		Order("timestamp DESC").Limit(limit).
		Select("timestamp, value").Scan(&rows).Error; err != nil {
		return nil, err
	}
	// 翻转为 ASC（按时间升序）
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	pts := make([]tsdb.Point, 0, len(rows))
	for _, r := range rows {
		pts = append(pts, tsdb.Point{T: r.Timestamp.UnixMilli(), Value: r.Value})
	}
	return pts, nil
}
