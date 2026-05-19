package model

import "time"

// 用户角色
const (
	RoleSuperAdmin = "super_admin" // 超级管理员（全部权限）
	RoleOpsAdmin   = "ops_admin"   // 运维管理员（除用户与审计外全部权限）
	RoleOperator   = "operator"    // 运维操作员（资产/采集/告警操作）
	RoleViewer     = "viewer"      // 只读用户
	RoleAuditor    = "auditor"     // 审计员（只读 + 审计日志）
)

// 用户状态
const (
	UserStatusEnabled  = 1
	UserStatusDisabled = 0
)

// User 平台用户
type User struct {
	BaseModel
	Username      string     `gorm:"size:64;uniqueIndex;not null" json:"username"`
	PasswordHash  string     `gorm:"size:128;not null" json:"-"`
	Nickname      string     `gorm:"size:64" json:"nickname"`
	Email         string     `gorm:"size:128" json:"email"`
	Phone         string     `gorm:"size:32" json:"phone"`
	Role          string     `gorm:"size:32;not null;default:'viewer'" json:"role"`
	Status        int        `gorm:"not null;default:1" json:"status"` // 1 启用 0 禁用
	MustChangePwd bool       `gorm:"not null;default:false" json:"must_change_pwd"`
	LastLoginAt   *time.Time `json:"last_login_at"`
	LastLoginIP   string     `gorm:"size:64" json:"last_login_ip"`
	Remark        string     `gorm:"size:256" json:"remark"`

	// 外部认证关联（local/ldap/oidc）
	AuthSource string `gorm:"size:16;not null;default:'local';index" json:"auth_source"`
	// 在外部源中的稳定标识（LDAP DN / OIDC sub）
	ExternalID   string `gorm:"size:255;index" json:"external_id"`
	SSOProvider  uint64 `gorm:"index" json:"sso_provider"`
	TenantID     uint64 `gorm:"index;default:0" json:"tenant_id"`
}

func (User) TableName() string { return "users" }
