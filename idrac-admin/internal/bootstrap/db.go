package bootstrap

import (
	"fmt"
	"time"

	"github.com/idrac/idrac-admin/internal/config"
	"github.com/idrac/idrac-admin/internal/model"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitDB 初始化数据库连接（带握手重试，应对 MySQL 端 idle 连接未释放时新进程被拒）
func InitDB(cfg *config.Config) (*gorm.DB, error) {
	gormCfg := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	}

	var db *gorm.DB
	var lastErr error
	const maxAttempts = 6
	for i := 0; i < maxAttempts; i++ {
		var err error
		db, err = gorm.Open(mysql.Open(cfg.MySQL.DSN()), gormCfg)
		if err == nil {
			sqlDB, dbErr := db.DB()
			if dbErr == nil {
				if pingErr := sqlDB.Ping(); pingErr == nil {
					sqlDB.SetMaxIdleConns(cfg.MySQL.MaxIdleConns)
					sqlDB.SetMaxOpenConns(cfg.MySQL.MaxOpenConns)
					sqlDB.SetConnMaxLifetime(time.Duration(cfg.MySQL.ConnMaxLifetime) * time.Second)
					return db, nil
				} else {
					lastErr = pingErr
				}
			} else {
				lastErr = dbErr
			}
		} else {
			lastErr = err
		}
		// 退避等待：5s,10s,15s,20s,25s
		time.Sleep(time.Duration(5*(i+1)) * time.Second)
	}
	return nil, fmt.Errorf("mysql init after %d attempts: %w", maxAttempts, lastErr)
}

// AutoMigrate 自动迁移所有模型
func AutoMigrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&model.User{},
		&model.Server{},
		&model.Alert{},
		&model.NotifyChannel{},
		&model.NotifyRecord{},
		&model.HardwareSensor{},
		&model.PowerSupply{},
		&model.Processor{},
		&model.MemoryModule{},
		&model.StorageDevice{},
		&model.NetworkInterface{},
		&model.StorageController{},
		&model.Volume{},
		&model.MetricSample{},
		&model.EventLog{},
		&model.DataCenter{},
		&model.Room{},
		&model.Rack{},
		&model.MaintRecord{},
		&model.RoomDecoration{},
		&model.AppSetting{},
		&model.AlertRule{},
		&model.AuditLog{},
		&model.SSOProvider{},
		&model.Tenant{},
		&model.LifecycleTicket{},
	); err != nil {
		return err
	}
	// conn_error 由 256 扩到 1024（长 Redfish 探测错误）；AutoMigrate 不一定改列宽
	if db.Migrator().HasColumn(&model.Server{}, "conn_error") {
		_ = db.Migrator().AlterColumn(&model.Server{}, "ConnError")
	}
	return nil
}

// EnsureAdmin 确保默认 admin 用户存在
func EnsureAdmin(db *gorm.DB, initPassword string) error {
	var u model.User
	if err := db.Where("username = ?", "admin").First(&u).Error; err == nil {
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(initPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	admin := &model.User{
		Username:      "admin",
		PasswordHash:  string(hash),
		Nickname:      "超级管理员",
		Role:          model.RoleSuperAdmin,
		Status:        model.UserStatusEnabled,
		MustChangePwd: true,
		Remark:        "系统初始化创建",
	}
	return db.Create(admin).Error
}
