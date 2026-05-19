package model

// SSO 类型
const (
	SSOTypeLDAP = "ldap"
	SSOTypeOIDC = "oidc"
)

// SSOProvider 外部认证源（LDAP / OIDC）
type SSOProvider struct {
	BaseModel
	Name    string `gorm:"size:64;not null;uniqueIndex" json:"name"`
	Type    string `gorm:"size:16;not null;index" json:"type"`
	Enabled bool   `gorm:"not null;default:true" json:"enabled"`
	// 默认分配角色
	DefaultRole string `gorm:"size:32;default:'viewer'" json:"default_role"`
	// 默认租户（多租户场景）
	DefaultTenantID uint64 `gorm:"default:0" json:"default_tenant_id"`
	// JSON 形式的提供方配置（LDAP/OIDC 不同字段）
	Config string `gorm:"type:text" json:"config"`
	Remark string `gorm:"size:255" json:"remark"`
}

func (SSOProvider) TableName() string { return "sso_providers" }
