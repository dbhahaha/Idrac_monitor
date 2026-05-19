package setting

import (
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/idrac/idrac-admin/internal/model"
	"gorm.io/gorm"
)

// Service 系统设置服务：负责读取 / 写入 app_settings 表，
// 并通过 channel 通知监听者（如内嵌采集器）配置已变更。
type Service struct {
	db *gorm.DB

	// 当前采集间隔（分钟）。0 表示禁用内嵌采集。
	// 用 atomic 提供给后台 goroutine 无锁读取。
	collectInterval atomic.Int64

	mu        sync.Mutex
	listeners []chan struct{}
}

// New 创建 setting 服务。
// defaultCollectInterval 来自 config.yaml 的 app.collect_interval，
// 当数据库无 setting 记录时作为初始值。
func New(db *gorm.DB, defaultCollectInterval int) *Service {
	s := &Service{db: db}
	s.collectInterval.Store(int64(defaultCollectInterval))

	// 启动时尝试从 DB 加载已有设置（允许失败：表可能尚未迁移完）
	if v, ok := s.readInt(model.SettingKeyCollectInterval); ok {
		s.collectInterval.Store(int64(v))
	}
	return s
}

// CollectInterval 返回当前内嵌采集间隔（分钟）
func (s *Service) CollectInterval() int {
	return int(s.collectInterval.Load())
}

// SetCollectInterval 写入并广播变更
func (s *Service) SetCollectInterval(minutes int) error {
	if minutes < 0 {
		minutes = 0
	}
	if minutes > 1440 {
		minutes = 1440 // 上限 1 天
	}
	if err := s.upsertInt(model.SettingKeyCollectInterval, minutes); err != nil {
		return err
	}
	old := s.collectInterval.Swap(int64(minutes))
	if old != int64(minutes) {
		s.broadcast()
	}
	return nil
}

// Subscribe 订阅设置变更。返回的 channel 在每次设置变化时收到一个空 struct。
// 注意：通道是 buffer=1 的，调用方应及时消费，溢出的事件会被丢弃（等同于"已通知"语义）。
func (s *Service) Subscribe() <-chan struct{} {
	ch := make(chan struct{}, 1)
	s.mu.Lock()
	s.listeners = append(s.listeners, ch)
	s.mu.Unlock()
	return ch
}

func (s *Service) broadcast() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, ch := range s.listeners {
		select {
		case ch <- struct{}{}:
		default:
			// 已有未消费的事件，忽略本次（订阅者只关心"曾发生过变更"）
		}
	}
}

// ListAll 返回所有 setting kv 对（前端通用展示）
func (s *Service) ListAll() ([]*model.AppSetting, error) {
	var list []*model.AppSetting
	err := s.db.Order("`key` ASC").Find(&list).Error
	return list, err
}

// =================== 内部 ===================

func (s *Service) readInt(key string) (int, bool) {
	var row model.AppSetting
	if err := s.db.Where("`key` = ?", key).First(&row).Error; err != nil {
		return 0, false
	}
	v, err := strconv.Atoi(row.Value)
	if err != nil {
		return 0, false
	}
	return v, true
}

func (s *Service) upsertInt(key string, v int) error {
	return s.upsertStr(key, strconv.Itoa(v))
}

func (s *Service) upsertStr(key, v string) error {
	var row model.AppSetting
	err := s.db.Where("`key` = ?", key).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return s.db.Create(&model.AppSetting{Key: key, Value: v}).Error
	} else if err != nil {
		return err
	}
	row.Value = v
	return s.db.Save(&row).Error
}
