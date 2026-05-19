package model

import "time"

// 告警级别
const (
	SeverityInfo     = "info"
	SeverityWarning  = "warning"
	SeverityCritical = "critical"
)

// 告警状态
const (
	AlertStatusFiring   = "firing"   // 触发中
	AlertStatusAcked    = "acked"    // 已确认
	AlertStatusResolved = "resolved" // 已解除
)

// 告警来源
const (
	AlertSourceConn   = "conn"    // BMC 连通性
	AlertSourceHealth = "health"  // 硬件健康
	AlertSourceSensor = "sensor"  // 传感器阈值
	AlertSourceEvent  = "event"   // SEL/事件日志
)

// Alert 告警
type Alert struct {
	BaseModel
	TenantID    uint64     `gorm:"index;default:0" json:"tenant_id"`
	ServerID    uint64     `gorm:"index" json:"server_id"`
	BMCIP       string     `gorm:"size:64;index" json:"bmc_ip"`
	Hostname    string     `gorm:"size:128" json:"hostname"`
	Source      string     `gorm:"size:16;index" json:"source"`
	Severity    string     `gorm:"size:16;index" json:"severity"`
	Fingerprint string     `gorm:"size:128;index" json:"fingerprint"`
	Title       string     `gorm:"size:255" json:"title"`
	Message     string     `gorm:"size:1024" json:"message"`
	Status      string     `gorm:"size:16;default:'firing';index" json:"status"`
	FirstAt     time.Time  `gorm:"index" json:"first_at"`
	LastAt      time.Time  `gorm:"index" json:"last_at"`
	Count       int        `gorm:"default:1" json:"count"`
	AckBy       string     `gorm:"size:64" json:"ack_by"`
	AckAt       *time.Time `json:"ack_at"`
	ResolvedAt  *time.Time `json:"resolved_at"`
	RawData     string     `gorm:"type:text" json:"raw_data"`
}

func (Alert) TableName() string { return "alerts" }
