package model

// Tenant 租户（部门 / 业务单元）
type Tenant struct {
	BaseModel
	Name    string `gorm:"size:64;not null;uniqueIndex" json:"name"`
	Code    string `gorm:"size:32" json:"code"`
	Status  int    `gorm:"not null;default:1" json:"status"` // 1 启用 0 禁用
	Remark  string `gorm:"size:255" json:"remark"`
}

func (Tenant) TableName() string { return "tenants" }

// 0 表示「默认/公共」租户，所有 super_admin 默认可见
const DefaultTenantID uint64 = 0
