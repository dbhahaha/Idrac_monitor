package hardware

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/idrac/idrac-admin/internal/collector"
	"github.com/idrac/idrac-admin/internal/collector/factory"
	"github.com/idrac/idrac-admin/internal/model"
	"github.com/idrac/idrac-admin/internal/pkg/logger"
	srvsvc "github.com/idrac/idrac-admin/internal/service/server"
	"github.com/idrac/idrac-admin/internal/tsdb"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Service struct {
	db     *gorm.DB
	srvSvc *srvsvc.Service
	ts     tsdb.TSDB
}

func New(db *gorm.DB, srvSvc *srvsvc.Service, ts tsdb.TSDB) *Service {
	return &Service{db: db, srvSvc: srvSvc, ts: ts}
}

// CollectResult 一次完整采集的结果
type CollectResult struct {
	ServerID        uint64                `json:"server_id"`
	Protocol        string                `json:"protocol"`
	SensorCount     int                   `json:"sensor_count"`
	EventCount      int                   `json:"event_count"`
	PowerWatts      float64               `json:"power_watts"`
	System          *collector.SystemInfo `json:"system"`
	CPUCount        int                   `json:"cpu_count"`
	MemoryCount     int                   `json:"memory_count"`
	StorageCount    int                   `json:"storage_count"`
	NetworkCount    int                   `json:"network_count"`
	ControllerCount int                   `json:"controller_count"`
	VolumeCount     int                   `json:"volume_count"`
	Error           string                `json:"error"`
}

// Collect 完整采集：sensors + power + events，写入 DB
func (s *Service) Collect(ctx context.Context, serverID uint64) (*CollectResult, error) {
	srv, err := s.srvSvc.GetByID(serverID)
	if err != nil {
		return nil, err
	}
	pwd, err := s.srvSvc.DecryptPassword(srv)
	if err != nil {
		return nil, err
	}

	dctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	c, protocol, err := factory.Build(dctx, srv.BMCProtocol, collector.ConnectInfo{
		Host:     srv.BMCIP,
		Port:     srv.BMCPort,
		Username: srv.BMCUsername,
		Password: pwd,
		Insecure: true,
		Timeout:  15 * time.Second,
	})
	if err != nil {
		return &CollectResult{ServerID: serverID, Error: err.Error()}, err
	}
	defer c.Close()

	res := &CollectResult{ServerID: serverID, Protocol: protocol}

	// SystemInfo（同时回写 BIOS/BMC 版本、UUID、电源状态、品牌/型号）
	if sys, err := c.GetSystemInfo(dctx); err == nil && sys != nil {
		res.System = sys
		fields := map[string]interface{}{
			"health": sys.Health,
		}
		if sys.BIOSVersion != "" {
			fields["bios_version"] = sys.BIOSVersion
		}
		if sys.BMCVersion != "" {
			fields["bmc_version"] = sys.BMCVersion
		}
		if sys.UUID != "" {
			fields["uuid"] = sys.UUID
		}
		if sys.PowerState != "" {
			fields["power_state"] = string(sys.PowerState)
		}
		if sys.Manufacturer != "" {
			fields["brand"] = sys.Manufacturer
		}
		if sys.Model != "" {
			fields["model"] = sys.Model
		}
		if sys.SerialNumber != "" {
			fields["sn"] = sys.SerialNumber
		}
		_ = s.srvSvc.UpdateBasicInfo(serverID, fields)
	} else if errors.Is(err, collector.ErrNotImplemented) {
		// 占位，不做处理
	}

	// Sensors
	if sensors, err := c.GetSensors(dctx); err == nil {
		_ = s.saveSensors(serverID, sensors)
		res.SensorCount = len(sensors)
	} else {
		logger.L.Warn("collect_sensors_skip", zap.Uint64("server_id", serverID), zap.String("bmc_ip", srv.BMCIP), zap.Error(err))
	}

	// Power
	if power, err := c.GetPower(dctx); err == nil && power != nil {
		_ = s.savePower(serverID, power)
		res.PowerWatts = power.Watts
	} else if err != nil {
		logger.L.Warn("collect_power_skip", zap.Uint64("server_id", serverID), zap.String("bmc_ip", srv.BMCIP), zap.Error(err))
	}

	// Events：首次采集（数据库无记录）零值 since → 全量拉取；后续按 lastEvent 增量。
	// 这样能把 BMC 历史 SEL/Lifecycle Log 一次性导入，避免被时间窗口过滤。
	var since time.Time
	var lastEvent model.EventLog
	if err := s.db.Where("server_id = ?", serverID).Order("occur_at DESC").First(&lastEvent).Error; err == nil {
		since = lastEvent.OccurAt
	}
	if events, err := c.GetEvents(dctx, since); err == nil {
		count, saveErr := s.saveEvents(serverID, srv.BMCIP, events)
		res.EventCount = count
		logger.L.Info("collect_events done",
			zap.Uint64("server_id", serverID),
			zap.String("bmc_ip", srv.BMCIP),
			zap.Time("since", since),
			zap.Int("from_bmc", len(events)),
			zap.Int("saved", count),
			zap.Error(saveErr))
	} else {
		logger.L.Warn("collect_events err",
			zap.Uint64("server_id", serverID),
			zap.String("bmc_ip", srv.BMCIP),
			zap.Error(err))
	}

	// Inventory：CPU / 内存 / 磁盘 / 网卡 / RAID 控制器 / 虚拟卷（容忍失败）
	if inv, err := c.GetInventory(dctx); err == nil && inv != nil {
		_ = s.saveInventory(serverID, inv)
		res.CPUCount = len(inv.Processors)
		res.MemoryCount = len(inv.Memory)
		res.StorageCount = len(inv.Storage)
		res.NetworkCount = len(inv.Networks)
		res.ControllerCount = len(inv.Controllers)
		res.VolumeCount = len(inv.Volumes)
	} else if err != nil {
		logger.L.Warn("collect_inventory_skip", zap.Uint64("server_id", serverID), zap.String("bmc_ip", srv.BMCIP), zap.Error(err))
	}
	return res, nil
}

// saveInventory 全量替换硬件清单（CPU / 内存 / 磁盘 / 网卡 / RAID / 卷）
func (s *Service) saveInventory(serverID uint64, inv *collector.HardwareInventory) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("server_id = ?", serverID).Delete(&model.Processor{}).Error; err != nil {
			return err
		}
		if err := tx.Where("server_id = ?", serverID).Delete(&model.MemoryModule{}).Error; err != nil {
			return err
		}
		if err := tx.Where("server_id = ?", serverID).Delete(&model.StorageDevice{}).Error; err != nil {
			return err
		}
		if err := tx.Where("server_id = ?", serverID).Delete(&model.NetworkInterface{}).Error; err != nil {
			return err
		}
		if err := tx.Where("server_id = ?", serverID).Delete(&model.StorageController{}).Error; err != nil {
			return err
		}
		if err := tx.Where("server_id = ?", serverID).Delete(&model.Volume{}).Error; err != nil {
			return err
		}
		if len(inv.Processors) > 0 {
			rows := make([]*model.Processor, 0, len(inv.Processors))
			for _, p := range inv.Processors {
				rows = append(rows, &model.Processor{
					ServerID:     serverID,
					Socket:       p.Socket,
					Model:        p.Model,
					Manufacturer: p.Manufacturer,
					Cores:        p.Cores,
					Threads:      p.Threads,
					MaxSpeedMHz:  p.MaxSpeedMHz,
					Status:       p.Status,
				})
			}
			if err := tx.CreateInBatches(rows, 100).Error; err != nil {
				return err
			}
		}
		if len(inv.Memory) > 0 {
			rows := make([]*model.MemoryModule, 0, len(inv.Memory))
			for _, m := range inv.Memory {
				rows = append(rows, &model.MemoryModule{
					ServerID:     serverID,
					Slot:         m.Slot,
					Manufacturer: m.Manufacturer,
					PartNumber:   m.PartNumber,
					SerialNumber: m.SerialNumber,
					CapacityMiB:  m.CapacityMiB,
					SpeedMHz:     m.SpeedMHz,
					Type:         m.Type,
					Status:       m.Status,
				})
			}
			if err := tx.CreateInBatches(rows, 100).Error; err != nil {
				return err
			}
		}
		if len(inv.Storage) > 0 {
			rows := make([]*model.StorageDevice, 0, len(inv.Storage))
			for _, d := range inv.Storage {
				rows = append(rows, &model.StorageDevice{
					ServerID:      serverID,
					Name:          d.Name,
					Manufacturer:  d.Manufacturer,
					Model:         d.Model,
					SerialNumber:  d.SerialNumber,
					MediaType:     d.MediaType,
					Protocol:      d.Protocol,
					CapacityBytes: d.CapacityBytes,
					Status:        d.Status,
				})
			}
			if err := tx.CreateInBatches(rows, 100).Error; err != nil {
				return err
			}
		}
		if len(inv.Networks) > 0 {
			rows := make([]*model.NetworkInterface, 0, len(inv.Networks))
			for _, n := range inv.Networks {
				rows = append(rows, &model.NetworkInterface{
					ServerID:     serverID,
					Name:         n.Name,
					Manufacturer: n.Manufacturer,
					Model:        n.Model,
					MAC:          n.MAC,
					SpeedMbps:    n.SpeedMbps,
					LinkStatus:   n.LinkStatus,
					Status:       n.Status,
				})
			}
			if err := tx.CreateInBatches(rows, 100).Error; err != nil {
				return err
			}
		}
		if len(inv.Controllers) > 0 {
			rows := make([]*model.StorageController, 0, len(inv.Controllers))
			for _, c := range inv.Controllers {
				rows = append(rows, &model.StorageController{
					ServerID:           serverID,
					Name:               c.Name,
					Manufacturer:       c.Manufacturer,
					Model:              c.Model,
					FirmwareVersion:    c.FirmwareVersion,
					SerialNumber:       c.SerialNumber,
					SupportedRAIDTypes: joinStrings(c.SupportedRAIDTypes, ","),
					CacheMiB:           c.CacheMiB,
					BBUStatus:          c.BBUStatus,
					Status:             c.Status,
				})
			}
			if err := tx.CreateInBatches(rows, 100).Error; err != nil {
				return err
			}
		}
		if len(inv.Volumes) > 0 {
			rows := make([]*model.Volume, 0, len(inv.Volumes))
			for _, v := range inv.Volumes {
				rows = append(rows, &model.Volume{
					ServerID:       serverID,
					Name:           v.Name,
					RAIDType:       v.RAIDType,
					CapacityBytes:  v.CapacityBytes,
					BlockSizeBytes: v.BlockSizeBytes,
					Status:         v.Status,
					ControllerName: v.ControllerName,
				})
			}
			if err := tx.CreateInBatches(rows, 100).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func joinStrings(arr []string, sep string) string {
	if len(arr) == 0 {
		return ""
	}
	out := arr[0]
	for i := 1; i < len(arr); i++ {
		out += sep + arr[i]
	}
	return out
}

func (s *Service) saveSensors(serverID uint64, sensors []collector.Sensor) error {
	now := time.Now()
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("server_id = ?", serverID).Delete(&model.HardwareSensor{}).Error; err != nil {
			return err
		}
		if len(sensors) == 0 {
			return nil
		}
		rows := make([]*model.HardwareSensor, 0, len(sensors))
		for _, s2 := range sensors {
			rows = append(rows, &model.HardwareSensor{
				ServerID: serverID,
				Name:     s2.Name,
				Type:     s2.Type,
				Reading:  s2.Reading,
				Unit:     s2.Unit,
				Status:   s2.Status,
				UpdateAt: now,
			})
		}
		return tx.CreateInBatches(rows, 100).Error
	})
	if err != nil {
		return err
	}
	if s.ts != nil && len(sensors) > 0 {
		samples := make([]tsdb.Sample, 0, len(sensors))
		for _, s2 := range sensors {
			samples = append(samples, tsdb.Sample{
				ServerID: serverID,
				Metric:   fmt.Sprintf("%s_%s", s2.Type, sanitizeMetric(s2.Name)),
				Value:    s2.Reading,
				At:       now,
				Labels:   map[string]string{"unit": s2.Unit},
			})
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.ts.Write(ctx, samples)
	}
	return nil
}

func sanitizeMetric(s string) string {
	if s == "" {
		return "unknown"
	}
	b := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
			b = append(b, c)
		default:
			b = append(b, '_')
		}
	}
	return string(b)
}

func (s *Service) savePower(serverID uint64, power *collector.PowerInfo) error {
	now := time.Now()
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("server_id = ?", serverID).Delete(&model.PowerSupply{}).Error; err != nil {
			return err
		}
		if len(power.Supplies) > 0 {
			rows := make([]*model.PowerSupply, 0, len(power.Supplies))
			for _, p := range power.Supplies {
				rows = append(rows, &model.PowerSupply{
					ServerID:     serverID,
					Name:         p.Name,
					Manufacturer: p.Manufacturer,
					Model:        p.Model,
					SerialNumber: p.SerialNumber,
					Status:       p.Status,
					PowerWatts:   p.PowerWatts,
				})
			}
			if err := tx.CreateInBatches(rows, 100).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if s.ts != nil && power.Watts > 0 {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.ts.Write(ctx, []tsdb.Sample{{
			ServerID: serverID,
			Metric:   "power_total_watts",
			Value:    power.Watts,
			At:       now,
		}})
	}
	return nil
}

func (s *Service) saveEvents(serverID uint64, bmcIP string, events []collector.Event) (int, error) {
	if len(events) == 0 {
		return 0, nil
	}
	// 已有事件 id 集合（最近 7 天）
	var existed []string
	since := time.Now().Add(-7 * 24 * time.Hour)
	_ = s.db.Model(&model.EventLog{}).
		Where("server_id = ? AND occur_at >= ?", serverID, since).
		Pluck("event_id", &existed).Error
	have := make(map[string]struct{}, len(existed))
	for _, e := range existed {
		have[e] = struct{}{}
	}
	rows := make([]*model.EventLog, 0, len(events))
	for _, e := range events {
		if e.ID == "" {
			continue
		}
		if _, ok := have[e.ID]; ok {
			continue
		}
		rows = append(rows, &model.EventLog{
			ServerID:    serverID,
			BMCIP:       bmcIP,
			EventID:     e.ID,
			ServerIDIdx: serverID,
			Severity:    e.Severity,
			Source:      e.Source,
			Message:     e.Message,
			OccurAt:     e.Created,
		})
	}
	if len(rows) == 0 {
		return 0, nil
	}
	if err := s.db.CreateInBatches(rows, 100).Error; err != nil {
		return 0, err
	}
	return len(rows), nil
}

// ListSensors 当前传感器
func (s *Service) ListSensors(serverID uint64) ([]*model.HardwareSensor, error) {
	var list []*model.HardwareSensor
	err := s.db.Where("server_id = ?", serverID).
		Order("type ASC, name ASC").Find(&list).Error
	return list, err
}

// ListPower 当前电源
func (s *Service) ListPower(serverID uint64) ([]*model.PowerSupply, error) {
	var list []*model.PowerSupply
	err := s.db.Where("server_id = ?", serverID).
		Order("name ASC").Find(&list).Error
	return list, err
}

// ListProcessors 当前 CPU
func (s *Service) ListProcessors(serverID uint64) ([]*model.Processor, error) {
	var list []*model.Processor
	err := s.db.Where("server_id = ?", serverID).
		Order("socket ASC").Find(&list).Error
	return list, err
}

// ListMemory 当前内存
func (s *Service) ListMemory(serverID uint64) ([]*model.MemoryModule, error) {
	var list []*model.MemoryModule
	err := s.db.Where("server_id = ?", serverID).
		Order("slot ASC").Find(&list).Error
	return list, err
}

// ListStorage 当前磁盘
func (s *Service) ListStorage(serverID uint64) ([]*model.StorageDevice, error) {
	var list []*model.StorageDevice
	err := s.db.Where("server_id = ?", serverID).
		Order("name ASC").Find(&list).Error
	return list, err
}

// ListNetworks 当前网卡
func (s *Service) ListNetworks(serverID uint64) ([]*model.NetworkInterface, error) {
	var list []*model.NetworkInterface
	err := s.db.Where("server_id = ?", serverID).
		Order("name ASC").Find(&list).Error
	return list, err
}

// ListControllers 当前 RAID/HBA 控制器
func (s *Service) ListControllers(serverID uint64) ([]*model.StorageController, error) {
	var list []*model.StorageController
	err := s.db.Where("server_id = ?", serverID).
		Order("name ASC").Find(&list).Error
	return list, err
}

// ListVolumes 当前虚拟卷 / RAID 阵列
func (s *Service) ListVolumes(serverID uint64) ([]*model.Volume, error) {
	var list []*model.Volume
	err := s.db.Where("server_id = ?", serverID).
		Order("name ASC").Find(&list).Error
	return list, err
}

// ListEvents 事件日志
func (s *Service) ListEvents(serverID uint64, page, size int) ([]*model.EventLog, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 200 {
		size = 20
	}
	q := s.db.Model(&model.EventLog{}).Where("server_id = ?", serverID)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []*model.EventLog
	if err := q.Order("occur_at DESC").
		Limit(size).Offset((page - 1) * size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// Point 时序数据点（向前兼容；与 tsdb.Point 等价）
type Point = tsdb.Point

// QueryMetrics 查询时序（走抽象层，按配置走 MySQL 或 VictoriaMetrics）
//
// 入参的 metric 来自前端选项，形如 "Temperature.CPU1 Temp" 或 "power.total_watts"，
// 而 saveSensors/savePower 实际写入 TSDB 的名字是经过 sanitizeMetric 处理的
// （非字母数字一律替换为下划线）。这里统一做一次规范化，避免查询永远命中不到。
func (s *Service) QueryMetrics(serverID uint64, metric string, from, to time.Time, limit int) ([]Point, error) {
	if s.ts == nil {
		return nil, errors.New("TSDB 未初始化")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return s.ts.Query(ctx, tsdb.Query{
		ServerID: serverID,
		Metric:   sanitizeMetric(metric),
		From:     from,
		To:       to,
		Limit:    limit,
	})
}

// TSDriver 返回当前 TSDB 名（供 UI 显示）
func (s *Service) TSDriver() string {
	if s.ts == nil {
		return "none"
	}
	return s.ts.Name()
}
