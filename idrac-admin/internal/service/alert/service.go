package alert

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"time"

	"github.com/idrac/idrac-admin/internal/model"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Service {
	return &Service{db: db}
}

// FireInput 触发告警的输入
type FireInput struct {
	TenantID uint64
	ServerID uint64
	BMCIP    string
	Hostname string
	Source   string
	Severity string
	Title    string
	Message  string
	RawData  string
}

// Fingerprint 生成指纹用于去重
func Fingerprint(in *FireInput) string {
	raw := in.BMCIP + "|" + in.Source + "|" + in.Title
	sum := sha1.Sum([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// Fire 触发告警：相同 fingerprint 且 firing 状态则只更新 last_at 与 count
func (s *Service) Fire(in *FireInput) (*model.Alert, bool, error) {
	if in.Severity == "" {
		in.Severity = model.SeverityWarning
	}
	fp := Fingerprint(in)
	now := time.Now()

	var existing model.Alert
	err := s.db.Where("fingerprint = ? AND status = ?", fp, model.AlertStatusFiring).
		First(&existing).Error
	if err == nil {
		s.db.Model(&existing).Updates(map[string]interface{}{
			"last_at": now,
			"count":   gorm.Expr("count + 1"),
			"message": in.Message,
		})
		existing.LastAt = now
		existing.Count++
		return &existing, false, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, err
	}
	alert := &model.Alert{
		TenantID:    in.TenantID,
		ServerID:    in.ServerID,
		BMCIP:       in.BMCIP,
		Hostname:    in.Hostname,
		Source:      in.Source,
		Severity:    in.Severity,
		Fingerprint: fp,
		Title:       in.Title,
		Message:     in.Message,
		Status:      model.AlertStatusFiring,
		FirstAt:     now,
		LastAt:      now,
		Count:       1,
		RawData:     in.RawData,
	}
	if err := s.db.Create(alert).Error; err != nil {
		return nil, false, err
	}
	return alert, true, nil
}

// Resolve 解除某个 fingerprint 的告警
func (s *Service) ResolveByFingerprint(fp, source string) error {
	now := time.Now()
	return s.db.Model(&model.Alert{}).
		Where("fingerprint = ? AND status = ?", fp, model.AlertStatusFiring).
		Updates(map[string]interface{}{
			"status":      model.AlertStatusResolved,
			"resolved_at": &now,
		}).Error
}

// Ack 确认告警
func (s *Service) Ack(id uint64, by string) error {
	now := time.Now()
	return s.db.Model(&model.Alert{}).Where("id = ? AND status = ?", id, model.AlertStatusFiring).
		Updates(map[string]interface{}{
			"status":  model.AlertStatusAcked,
			"ack_by":  by,
			"ack_at":  &now,
		}).Error
}

// Resolve 手动解除
func (s *Service) Resolve(id uint64) error {
	now := time.Now()
	return s.db.Model(&model.Alert{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":      model.AlertStatusResolved,
			"resolved_at": &now,
		}).Error
}

// ListParams 列表参数
type ListParams struct {
	Page     int
	Size     int
	Status   string
	Severity string
	ServerID uint64
	Keyword  string
	Role     string
	TenantID uint64
}

func applyAlertTenantScope(q *gorm.DB, role string, tenantID uint64) *gorm.DB {
	if (role == model.RoleSuperAdmin || role == model.RoleAuditor) && tenantID == 0 {
		return q
	}
	return q.Where("tenant_id = ?", tenantID)
}

func (s *Service) List(p *ListParams) ([]*model.Alert, int64, error) {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Size <= 0 || p.Size > 200 {
		p.Size = 20
	}
	q := s.db.Model(&model.Alert{})
	q = applyAlertTenantScope(q, p.Role, p.TenantID)
	if p.Status != "" {
		q = q.Where("status = ?", p.Status)
	}
	if p.Severity != "" {
		q = q.Where("severity = ?", p.Severity)
	}
	if p.ServerID > 0 {
		q = q.Where("server_id = ?", p.ServerID)
	}
	if p.Keyword != "" {
		like := "%" + p.Keyword + "%"
		q = q.Where("title LIKE ? OR message LIKE ? OR bmc_ip LIKE ? OR hostname LIKE ?", like, like, like, like)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []*model.Alert
	if err := q.Order("id DESC").
		Limit(p.Size).Offset((p.Page - 1) * p.Size).
		Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// Stats 仪表盘统计
type Stats struct {
	Firing   int64 `json:"firing"`
	Critical int64 `json:"critical"`
	Warning  int64 `json:"warning"`
	Today    int64 `json:"today"`
}

func (s *Service) Stats() (*Stats, error) {
	return s.StatsWithTenant("", 0)
}

// StatsWithTenant 按租户范围统计
func (s *Service) StatsWithTenant(role string, tenantID uint64) (*Stats, error) {
	st := &Stats{}
	base := func() *gorm.DB {
		return applyAlertTenantScope(s.db.Model(&model.Alert{}), role, tenantID)
	}
	if err := base().Where("status = ?", model.AlertStatusFiring).Count(&st.Firing).Error; err != nil {
		return nil, err
	}
	if err := base().Where("status = ? AND severity = ?",
		model.AlertStatusFiring, model.SeverityCritical).Count(&st.Critical).Error; err != nil {
		return nil, err
	}
	if err := base().Where("status = ? AND severity = ?",
		model.AlertStatusFiring, model.SeverityWarning).Count(&st.Warning).Error; err != nil {
		return nil, err
	}
	today := time.Now().Truncate(24 * time.Hour)
	if err := base().Where("created_at >= ?", today).Count(&st.Today).Error; err != nil {
		return nil, err
	}
	return st, nil
}
