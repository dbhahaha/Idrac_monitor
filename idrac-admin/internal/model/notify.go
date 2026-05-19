package model

import "time"

// 通道类型
const (
	ChannelTypeEmail    = "email"
	ChannelTypeDingTalk = "dingtalk"
	ChannelTypeWecom    = "wecom"   // 企业微信机器人
	ChannelTypeFeishu   = "feishu"
	ChannelTypeWebhook  = "webhook"
	ChannelTypeSMS      = "sms"
	ChannelTypeVoice    = "voice"
)

// NotifyChannel 通知通道
type NotifyChannel struct {
	BaseModel
	TenantID uint64 `gorm:"index;default:0" json:"tenant_id"`
	Name     string `gorm:"size:64;not null;index" json:"name"`
	Type    string `gorm:"size:16;not null;index" json:"type"`
	Enabled bool   `gorm:"default:true;index" json:"enabled"`
	// 接收最低级别：info / warning / critical（>= 该级别才会发）
	MinSeverity string `gorm:"size:16;default:'warning'" json:"min_severity"`
	// 不同通道的配置以 JSON 存储
	Config string `gorm:"type:text" json:"config"`
	Remark string `gorm:"size:256" json:"remark"`
}

func (NotifyChannel) TableName() string { return "notify_channels" }

// 发送状态
const (
	SendStatusOK   = "ok"
	SendStatusFail = "fail"
)

// NotifyRecord 发送记录
type NotifyRecord struct {
	BaseModel
	AlertID   uint64    `gorm:"index" json:"alert_id"`
	ChannelID uint64    `gorm:"index" json:"channel_id"`
	Channel   string    `gorm:"size:64" json:"channel"`
	Type      string    `gorm:"size:16" json:"type"`
	Status    string    `gorm:"size:16;index" json:"status"`
	Error     string    `gorm:"size:512" json:"error"`
	Payload   string    `gorm:"type:text" json:"payload"`
	SentAt    time.Time `gorm:"index" json:"sent_at"`
}

func (NotifyRecord) TableName() string { return "notify_records" }
