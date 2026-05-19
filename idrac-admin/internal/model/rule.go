package model

// 规则比较符
const (
	RuleOpGT  = "gt"  // >
	RuleOpGTE = "gte" // >=
	RuleOpLT  = "lt"  // <
	RuleOpLTE = "lte" // <=
	RuleOpEQ  = "eq"  // =
	RuleOpNE  = "ne"  // !=
)

// 规则目标
const (
	RuleTargetTemperature = "temperature"
	RuleTargetPower       = "power"
	RuleTargetFan         = "fan"
	RuleTargetHealth      = "health"
)

// AlertRule 告警规则
type AlertRule struct {
	BaseModel
	TenantID    uint64  `gorm:"index;default:0" json:"tenant_id"`
	Name        string  `gorm:"size:64;not null" json:"name"`
	Enabled     bool    `gorm:"default:true;index" json:"enabled"`
	Target      string  `gorm:"size:32;not null" json:"target"`        // temperature/power/fan/health
	SensorName  string  `gorm:"size:128" json:"sensor_name"`           // 可选，对指定传感器生效
	Op          string  `gorm:"size:8" json:"op"`                      // 比较符
	Threshold   float64 `json:"threshold"`                              // 阈值
	StatusEq    string  `gorm:"size:16" json:"status_eq"`              // 状态匹配（health 用）
	Severity    string  `gorm:"size:16;default:'warning'" json:"severity"`
	BrandFilter string  `gorm:"size:64" json:"brand_filter"`           // 仅对指定品牌生效，空=全部
	TagsFilter  string  `gorm:"size:256" json:"tags_filter"`           // 标签过滤（逗号分隔）
	Remark      string  `gorm:"size:256" json:"remark"`
}

func (AlertRule) TableName() string { return "alert_rules" }
