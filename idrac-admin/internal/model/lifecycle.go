package model

import "time"

// 资产生命周期阶段
const (
	ServerStageNew         = "new"          // 未上架
	ServerStageOnline      = "online"       // 在用（默认）
	ServerStageMaintenance = "maintenance"  // 维护中
	ServerStageDecommis    = "decommission" // 待下架
	ServerStageArchived    = "archived"     // 已下架/归档
)

// 工单类型
const (
	TicketTypeOnline  = "online"       // 上架
	TicketTypeOffline = "offline"      // 下架
	TicketTypeMaint   = "maintenance"  // 报修/维护
)

// 工单状态
const (
	TicketStatusPending  = "pending"   // 待审批
	TicketStatusApproved = "approved"  // 已审批，待执行
	TicketStatusExecuted = "executed"  // 已执行（完成）
	TicketStatusRejected = "rejected"  // 已驳回
	TicketStatusCanceled = "canceled"  // 已撤销
)

// LifecycleTicket 资产生命周期工单
type LifecycleTicket struct {
	BaseModel
	TenantID    uint64    `gorm:"index;default:0" json:"tenant_id"`
	ServerID    uint64    `gorm:"index;not null" json:"server_id"`
	Type        string    `gorm:"size:16;not null;index" json:"type"`
	Status      string    `gorm:"size:16;not null;default:'pending';index" json:"status"`

	// 申请人
	RequesterID   uint64 `gorm:"index" json:"requester_id"`
	RequesterName string `gorm:"size:64" json:"requester_name"`

	// 审批人
	ApproverID   uint64     `gorm:"index" json:"approver_id"`
	ApproverName string     `gorm:"size:64" json:"approver_name"`
	ApprovedAt   *time.Time `json:"approved_at"`
	RejectReason string     `gorm:"size:512" json:"reject_reason"`

	// 执行人
	ExecutorID   uint64     `gorm:"index" json:"executor_id"`
	ExecutorName string     `gorm:"size:64" json:"executor_name"`
	ExecutedAt   *time.Time `json:"executed_at"`

	// 目标 U 位（上架）/ 备注
	TargetRackID uint64 `gorm:"index" json:"target_rack_id"`
	TargetUStart int    `json:"target_u_start"`
	TargetU      int    `json:"target_u_height"`

	Reason string `gorm:"size:512" json:"reason"`
	Remark string `gorm:"size:512" json:"remark"`
}

func (LifecycleTicket) TableName() string { return "lifecycle_tickets" }
