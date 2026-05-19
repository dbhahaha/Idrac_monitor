package lifecycle

import (
	"errors"
	"fmt"
	"time"

	"github.com/idrac/idrac-admin/internal/model"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Service { return &Service{db: db} }

// CreateInput 提交工单
type CreateInput struct {
	ServerID      uint64
	Type          string
	TargetRackID  uint64
	TargetUStart  int
	TargetUHeight int
	Reason        string
	Remark        string

	RequesterID   uint64
	RequesterName string
}

// Create 创建工单（状态机检查）
func (s *Service) Create(in *CreateInput) (*model.LifecycleTicket, error) {
	if in.ServerID == 0 || in.Type == "" {
		return nil, errors.New("server_id 或 type 不能为空")
	}
	var srv model.Server
	if err := s.db.First(&srv, in.ServerID).Error; err != nil {
		return nil, fmt.Errorf("服务器不存在: %w", err)
	}
	if err := s.checkTransitionAllowed(in.Type, &srv); err != nil {
		return nil, err
	}
	// 同一资产同一类型仅允许一个 pending 工单
	var cnt int64
	if err := s.db.Model(&model.LifecycleTicket{}).
		Where("server_id = ? AND type = ? AND status = ?", in.ServerID, in.Type, model.TicketStatusPending).
		Count(&cnt).Error; err != nil {
		return nil, err
	}
	if cnt > 0 {
		return nil, errors.New("已存在相同类型的待审批工单")
	}
	t := &model.LifecycleTicket{
		TenantID:      srv.TenantID,
		ServerID:      in.ServerID,
		Type:          in.Type,
		Status:        model.TicketStatusPending,
		RequesterID:   in.RequesterID,
		RequesterName: in.RequesterName,
		TargetRackID:  in.TargetRackID,
		TargetUStart:  in.TargetUStart,
		TargetU:       in.TargetUHeight,
		Reason:        in.Reason,
		Remark:        in.Remark,
	}
	if err := s.db.Create(t).Error; err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) checkTransitionAllowed(typ string, srv *model.Server) error {
	stage := srv.Stage
	if stage == "" {
		stage = model.ServerStageOnline
	}
	switch typ {
	case model.TicketTypeOnline:
		// 必须未上架或归档
		if stage != model.ServerStageNew && stage != model.ServerStageArchived {
			return fmt.Errorf("当前状态 %s 不允许上架", stage)
		}
	case model.TicketTypeOffline:
		// 必须在用或维护中
		if stage != model.ServerStageOnline && stage != model.ServerStageMaintenance {
			return fmt.Errorf("当前状态 %s 不允许下架", stage)
		}
	case model.TicketTypeMaint:
		if stage == model.ServerStageArchived {
			return fmt.Errorf("已归档资产不可发起维护")
		}
	default:
		return fmt.Errorf("不支持的工单类型: %s", typ)
	}
	return nil
}

// ListParams 列表参数
type ListParams struct {
	Page     int
	Size     int
	Status   string
	Type     string
	ServerID uint64
	Role     string
	TenantID uint64
}

func (s *Service) List(p *ListParams) ([]*model.LifecycleTicket, int64, error) {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Size <= 0 || p.Size > 200 {
		p.Size = 20
	}
	q := s.db.Model(&model.LifecycleTicket{})
	if !(p.Role == model.RoleSuperAdmin || p.Role == model.RoleAuditor) || p.TenantID != 0 {
		q = q.Where("tenant_id = ?", p.TenantID)
	}
	if p.Status != "" {
		q = q.Where("status = ?", p.Status)
	}
	if p.Type != "" {
		q = q.Where("type = ?", p.Type)
	}
	if p.ServerID > 0 {
		q = q.Where("server_id = ?", p.ServerID)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []*model.LifecycleTicket
	if err := q.Order("id DESC").
		Limit(p.Size).Offset((p.Page - 1) * p.Size).
		Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (s *Service) Get(id uint64) (*model.LifecycleTicket, error) {
	var t model.LifecycleTicket
	if err := s.db.First(&t, id).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

// Cancel 申请人或管理员撤销
func (s *Service) Cancel(id, userID uint64, role string) error {
	t, err := s.Get(id)
	if err != nil {
		return err
	}
	if t.Status != model.TicketStatusPending {
		return errors.New("仅待审批工单可撤销")
	}
	if t.RequesterID != userID && role != model.RoleSuperAdmin && role != model.RoleOpsAdmin {
		return errors.New("无权撤销该工单")
	}
	return s.db.Model(t).Update("status", model.TicketStatusCanceled).Error
}

// Approve 审批通过
func (s *Service) Approve(id, approverID uint64, approverName string) error {
	t, err := s.Get(id)
	if err != nil {
		return err
	}
	if t.Status != model.TicketStatusPending {
		return errors.New("当前状态不可审批")
	}
	now := time.Now()
	return s.db.Model(t).Updates(map[string]interface{}{
		"status":       model.TicketStatusApproved,
		"approver_id":  approverID,
		"approver_name": approverName,
		"approved_at":  &now,
	}).Error
}

// Reject 审批驳回
func (s *Service) Reject(id, approverID uint64, approverName, reason string) error {
	t, err := s.Get(id)
	if err != nil {
		return err
	}
	if t.Status != model.TicketStatusPending {
		return errors.New("当前状态不可审批")
	}
	now := time.Now()
	return s.db.Model(t).Updates(map[string]interface{}{
		"status":         model.TicketStatusRejected,
		"approver_id":    approverID,
		"approver_name":  approverName,
		"approved_at":    &now,
		"reject_reason":  reason,
	}).Error
}

// Execute 执行：上架 → 设置位置 + 状态 online；下架 → 状态 archived + 清空机柜位
func (s *Service) Execute(id, executorID uint64, executorName string) error {
	t, err := s.Get(id)
	if err != nil {
		return err
	}
	if t.Status != model.TicketStatusApproved {
		return errors.New("仅已审批工单可执行")
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		updates := map[string]interface{}{}
		switch t.Type {
		case model.TicketTypeOnline:
			updates["stage"] = model.ServerStageOnline
			if t.TargetRackID > 0 {
				updates["rack_id"] = t.TargetRackID
				updates["u_start"] = t.TargetUStart
				h := t.TargetU
				if h <= 0 {
					h = 1
				}
				updates["u_height"] = h
			}
		case model.TicketTypeOffline:
			updates["stage"] = model.ServerStageArchived
			updates["rack_id"] = 0
			updates["u_start"] = 0
			updates["u_height"] = 1
		case model.TicketTypeMaint:
			updates["stage"] = model.ServerStageMaintenance
		}
		if len(updates) > 0 {
			if err := tx.Model(&model.Server{}).Where("id = ?", t.ServerID).Updates(updates).Error; err != nil {
				return err
			}
		}
		now := time.Now()
		return tx.Model(t).Updates(map[string]interface{}{
			"status":         model.TicketStatusExecuted,
			"executor_id":    executorID,
			"executor_name":  executorName,
			"executed_at":    &now,
		}).Error
	})
}
