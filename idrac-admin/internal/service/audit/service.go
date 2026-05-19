package audit

import (
	"github.com/idrac/idrac-admin/internal/model"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Service { return &Service{db: db} }

func (s *Service) Save(log *model.AuditLog) error {
	return s.db.Create(log).Error
}

// ListParams 查询条件
type ListParams struct {
	Page     int
	Size     int
	Keyword  string
	Username string
	Action   string
}

func (s *Service) List(p *ListParams) ([]*model.AuditLog, int64, error) {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Size <= 0 {
		p.Size = 20
	}
	q := s.db.Model(&model.AuditLog{})
	if p.Username != "" {
		q = q.Where("username LIKE ?", "%"+p.Username+"%")
	}
	if p.Action != "" {
		q = q.Where("action = ?", p.Action)
	}
	if p.Keyword != "" {
		kw := "%" + p.Keyword + "%"
		q = q.Where("path LIKE ? OR body LIKE ?", kw, kw)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []*model.AuditLog
	if err := q.Order("id DESC").
		Limit(p.Size).Offset((p.Page - 1) * p.Size).
		Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
