package maint

import (
	"errors"
	"fmt"
	"time"

	"github.com/idrac/idrac-admin/internal/model"
	alertsvc "github.com/idrac/idrac-admin/internal/service/alert"
	"gorm.io/gorm"
)

type Service struct {
	db       *gorm.DB
	alertSvc *alertsvc.Service
}

func New(db *gorm.DB, alertSvc *alertsvc.Service) *Service {
	return &Service{db: db, alertSvc: alertSvc}
}

func (s *Service) List(serverID uint64, page, size int) ([]*model.MaintRecord, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	q := s.db.Model(&model.MaintRecord{})
	if serverID > 0 {
		q = q.Where("server_id = ?", serverID)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []*model.MaintRecord
	if err := q.Order("end_at DESC").
		Limit(size).Offset((page - 1) * size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (s *Service) Create(in *model.MaintRecord) error {
	if in.ServerID == 0 {
		return errors.New("server_id 不能为空")
	}
	if err := s.db.Create(in).Error; err != nil {
		return err
	}
	return s.syncServer(in.ServerID)
}

func (s *Service) Update(id uint64, in *model.MaintRecord) error {
	if err := s.db.Model(&model.MaintRecord{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"vendor":      in.Vendor,
			"level":       in.Level,
			"contract":    in.Contract,
			"start_at":    in.StartAt,
			"end_at":      in.EndAt,
			"cost":        in.Cost,
			"attachments": in.Attachments,
			"remark":      in.Remark,
		}).Error; err != nil {
		return err
	}
	var r model.MaintRecord
	if err := s.db.First(&r, id).Error; err == nil {
		return s.syncServer(r.ServerID)
	}
	return nil
}

func (s *Service) Delete(id uint64) error {
	var r model.MaintRecord
	if err := s.db.First(&r, id).Error; err != nil {
		return err
	}
	if err := s.db.Delete(&model.MaintRecord{}, id).Error; err != nil {
		return err
	}
	return s.syncServer(r.ServerID)
}

// syncServer 把该机器最新的维保记录回写到 servers 表
func (s *Service) syncServer(serverID uint64) error {
	var r model.MaintRecord
	err := s.db.Where("server_id = ?", serverID).Order("end_at DESC").First(&r).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return s.db.Model(&model.Server{}).Where("id = ?", serverID).
			Updates(map[string]interface{}{
				"warranty_start": nil,
				"warranty_end":   nil,
				"warranty_level": "",
				"vendor":         "",
			}).Error
	}
	if err != nil {
		return err
	}
	return s.db.Model(&model.Server{}).Where("id = ?", serverID).
		Updates(map[string]interface{}{
			"warranty_start": r.StartAt,
			"warranty_end":   r.EndAt,
			"warranty_level": r.Level,
			"vendor":         r.Vendor,
		}).Error
}

// ExpiringServer 即将到期/已过期的服务器
type ExpiringServer struct {
	ID          uint64    `json:"id"`
	TenantID    uint64    `json:"tenant_id"`
	Hostname    string    `json:"hostname"`
	BMCIP       string    `json:"bmc_ip"`
	Vendor      string    `json:"vendor"`
	Level       string    `json:"level"`
	WarrantyEnd time.Time `json:"warranty_end"`
	DaysLeft    int       `json:"days_left"`
}

// Expiring 列出未来 N 天内到期或已过期的服务器
func (s *Service) Expiring(daysAhead int) ([]ExpiringServer, error) {
	if daysAhead <= 0 {
		daysAhead = 90
	}
	deadline := time.Now().Add(time.Duration(daysAhead) * 24 * time.Hour)
	var rows []struct {
		ID            uint64
		TenantID      uint64
		Hostname      string
		BMCIP         string
		Vendor        string
		WarrantyLevel string
		WarrantyEnd   *time.Time
	}
	if err := s.db.Model(&model.Server{}).
		Select("id, tenant_id, hostname, bmc_ip, vendor, warranty_level, warranty_end").
		Where("warranty_end IS NOT NULL AND warranty_end <= ?", deadline).
		Order("warranty_end ASC").Scan(&rows).Error; err != nil {
		return nil, err
	}
	now := time.Now()
	out := make([]ExpiringServer, 0, len(rows))
	for _, r := range rows {
		if r.WarrantyEnd == nil {
			continue
		}
		out = append(out, ExpiringServer{
			ID: r.ID, TenantID: r.TenantID, Hostname: r.Hostname, BMCIP: r.BMCIP,
			Vendor: r.Vendor, Level: r.WarrantyLevel,
			WarrantyEnd: *r.WarrantyEnd,
			DaysLeft:    int(r.WarrantyEnd.Sub(now).Hours() / 24),
		})
	}
	return out, nil
}

// FireExpiryAlerts 巡检任务调用：对 30 天内到期的机器触发预警
func (s *Service) FireExpiryAlerts() ([]*model.Alert, error) {
	expiring, err := s.Expiring(30)
	if err != nil {
		return nil, err
	}
	out := make([]*model.Alert, 0)
	for _, e := range expiring {
		severity := model.SeverityWarning
		msg := fmt.Sprintf("剩余 %d 天到期（%s）", e.DaysLeft, e.WarrantyEnd.Format("2006-01-02"))
		if e.DaysLeft <= 0 {
			severity = model.SeverityCritical
			msg = fmt.Sprintf("已过保 %d 天（%s）", -e.DaysLeft, e.WarrantyEnd.Format("2006-01-02"))
		}
		a, isNew, err := s.alertSvc.Fire(&alertsvc.FireInput{
			TenantID: e.TenantID,
			ServerID: e.ID,
			BMCIP:    e.BMCIP,
			Hostname: e.Hostname,
			Source:   "maint",
			Severity: severity,
			Title:    "维保到期预警",
			Message:  msg,
		})
		if err == nil && isNew && a != nil {
			out = append(out, a)
		}
	}
	return out, nil
}
