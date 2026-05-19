package v1

import (
	"context"
	"time"

	"github.com/idrac/idrac-admin/internal/collector"
	"github.com/idrac/idrac-admin/internal/collector/factory"
	"github.com/idrac/idrac-admin/internal/model"
)

// buildCollector 根据 server 配置构建采集器
func buildCollector(ctx context.Context, srv *model.Server, pwd string) (collector.Collector, string, error) {
	return factory.Build(ctx, srv.BMCProtocol, collector.ConnectInfo{
		Host:     srv.BMCIP,
		Port:     srv.BMCPort,
		Username: srv.BMCUsername,
		Password: pwd,
		Insecure: true,
		Timeout:  15 * time.Second,
	})
}
