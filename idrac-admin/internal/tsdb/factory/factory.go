package factory

import (
	"fmt"

	"github.com/idrac/idrac-admin/internal/config"
	"github.com/idrac/idrac-admin/internal/tsdb"
	mysqlts "github.com/idrac/idrac-admin/internal/tsdb/mysql"
	"github.com/idrac/idrac-admin/internal/tsdb/victoria"
	"gorm.io/gorm"
)

// Build 根据配置构建 TSDB
func Build(cfg *config.TSDBConfig, db *gorm.DB) (tsdb.TSDB, error) {
	driver := "mysql"
	if cfg != nil && cfg.Driver != "" {
		driver = cfg.Driver
	}
	switch driver {
	case "mysql":
		return mysqlts.New(db), nil
	case "victoria", "victoriametrics", "vm":
		vc := &victoria.Config{
			BaseURL:  cfg.Victoria.BaseURL,
			Username: cfg.Victoria.Username,
			Password: cfg.Victoria.Password,
			Timeout:  cfg.Victoria.Timeout,
			Step:     cfg.Victoria.Step,
		}
		return victoria.New(vc)
	default:
		return nil, fmt.Errorf("unsupported tsdb driver: %s", driver)
	}
}
