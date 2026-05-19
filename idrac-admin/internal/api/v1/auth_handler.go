package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/idrac/idrac-admin/internal/api/middleware"
	"github.com/idrac/idrac-admin/internal/api/response"
	"github.com/idrac/idrac-admin/internal/pkg/auth"
	usersvc "github.com/idrac/idrac-admin/internal/service/user"
)

type AuthHandler struct {
	userSvc *usersvc.Service
	jwt     *auth.JWTManager
}

func NewAuthHandler(userSvc *usersvc.Service, jm *auth.JWTManager) *AuthHandler {
	return &AuthHandler{userSvc: userSvc, jwt: jm}
}

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Login 登录
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	u, err := h.userSvc.VerifyPassword(req.Username, req.Password)
	if err != nil {
		response.Unauthorized(c, err.Error())
		return
	}
	access, err := h.jwt.GenerateAccessWithTenant(u.ID, u.Username, u.Role, u.TenantID)
	if err != nil {
		response.Internal(c, "生成 token 失败")
		return
	}
	refresh, err := h.jwt.GenerateRefreshWithTenant(u.ID, u.Username, u.Role, u.TenantID)
	if err != nil {
		response.Internal(c, "生成 token 失败")
		return
	}
	_ = h.userSvc.UpdateLoginInfo(u.ID, c.ClientIP())

	response.OK(c, gin.H{
		"access_token":    access,
		"refresh_token":   refresh,
		"must_change_pwd": u.MustChangePwd,
		"user": gin.H{
			"id":         u.ID,
			"username":   u.Username,
			"nickname":   u.Nickname,
			"role":       u.Role,
			"email":      u.Email,
			"tenant_id":  u.TenantID,
		},
	})
}

// Me 当前用户
func (h *AuthHandler) Me(c *gin.Context) {
	uid, _ := c.Get(middleware.CtxUserID)
	id, _ := uid.(uint64)
	u, err := h.userSvc.GetByID(id)
	if err != nil {
		response.Unauthorized(c, "用户不存在")
		return
	}
	jwtTid, _ := c.Get(middleware.CtxTenantID)
	activeTenant, _ := jwtTid.(uint64)
	response.OK(c, gin.H{
		"id":                u.ID,
		"username":          u.Username,
		"nickname":          u.Nickname,
		"role":              u.Role,
		"email":             u.Email,
		"phone":             u.Phone,
		"must_change_pwd":   u.MustChangePwd,
		"tenant_id":         u.TenantID,
		"active_tenant_id":  activeTenant,
		"permissions":       PermissionsForRole(u.Role),
	})
}

// PermissionsForRole 返回角色对应的能力字符串列表（前端用于显示/隐藏按钮和菜单）
func PermissionsForRole(role string) []string {
	switch role {
	case "super_admin":
		return []string{
			"user.manage", "audit.read",
			"server.read", "server.write", "server.admin",
			"alert.read", "alert.handle", "alert.admin",
			"notify.read", "notify.admin",
			"dc.read", "dc.admin",
			"maint.read", "maint.admin",
			"report.read", "screen.read",
			"lifecycle.read", "lifecycle.write", "lifecycle.admin",
			"sso.admin", "tenant.admin",
		}
	case "ops_admin":
		return []string{
			"server.read", "server.write", "server.admin",
			"alert.read", "alert.handle", "alert.admin",
			"notify.read", "notify.admin",
			"dc.read", "dc.admin",
			"maint.read", "maint.admin",
			"report.read", "screen.read",
			"lifecycle.read", "lifecycle.write", "lifecycle.admin",
		}
	case "operator":
		return []string{
			"server.read", "server.write",
			"alert.read", "alert.handle",
			"notify.read",
			"dc.read",
			"maint.read",
			"report.read", "screen.read",
			"lifecycle.read", "lifecycle.write",
		}
	case "auditor":
		return []string{
			"server.read",
			"alert.read",
			"notify.read",
			"dc.read",
			"maint.read",
			"audit.read",
			"report.read", "screen.read",
			"lifecycle.read",
		}
	case "viewer":
		fallthrough
	default:
		return []string{
			"server.read",
			"alert.read",
			"notify.read",
			"dc.read",
			"maint.read",
			"report.read", "screen.read",
			"lifecycle.read",
		}
	}
}

type changePwdReq struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}

// ChangePassword 修改自己的密码
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req changePwdReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	uid, _ := c.Get(middleware.CtxUserID)
	id, _ := uid.(uint64)
	if err := h.userSvc.ChangePassword(id, req.OldPassword, req.NewPassword); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

// Logout 由前端清理 token；后端这里只是占位，未来可加黑名单
func (h *AuthHandler) Logout(c *gin.Context) {
	response.OK(c, nil)
}
