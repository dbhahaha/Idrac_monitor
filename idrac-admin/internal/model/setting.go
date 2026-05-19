package model

// AppSetting 通用 key/value 系统设置表。
// 目前用于动态调整内嵌采集间隔等，后续可以承载其他在线可配置项。
type AppSetting struct {
	BaseModel
	Key    string `gorm:"uniqueIndex;size:64;not null" json:"key"`
	Value  string `gorm:"size:512" json:"value"`
	Remark string `gorm:"size:256" json:"remark"`
}

func (AppSetting) TableName() string { return "app_settings" }

// 已知 setting key：集中管理，避免散落各处
const (
	SettingKeyCollectInterval = "collect_interval_minutes"
)
