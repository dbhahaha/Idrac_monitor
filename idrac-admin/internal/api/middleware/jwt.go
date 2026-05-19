package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/idrac/idrac-admin/internal/api/response"
	"github.com/idrac/idrac-admin/internal/pkg/auth"
)

const (
	CtxUserID   = "ctx_user_id"
	CtxUsername = "ctx_username"
	CtxRole     = "ctx_role"
	CtxTenantID = "ctx_tenant_id"
)

// JWTAuth JWT 鉴权中间件
func JWTAuth(jm *auth.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if h == "" {
			response.Unauthorized(c, "missing authorization header")
			c.Abort()
			return
		}
		parts := strings.SplitN(h, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			response.Unauthorized(c, "invalid authorization header")
			c.Abort()
			return
		}
		claims, err := jm.Parse(parts[1])
		if err != nil {
			response.Unauthorized(c, "invalid or expired token")
			c.Abort()
			return
		}
		c.Set(CtxUserID, claims.UserID)
		c.Set(CtxUsername, claims.Username)
		c.Set(CtxRole, claims.Role)
		c.Set(CtxTenantID, claims.TenantID)
		c.Next()
	}
}

// RequireRole 仅指定角色可访问
func RequireRole(roles ...string) gin.HandlerFunc {
	set := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		set[r] = struct{}{}
	}
	return func(c *gin.Context) {
		v, _ := c.Get(CtxRole)
		role, _ := v.(string)
		if _, ok := set[role]; !ok {
			response.Forbidden(c, "permission denied")
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireWriteRole 写权限：super_admin / ops_admin / operator 允许；viewer / auditor 拒绝
func RequireWriteRole() gin.HandlerFunc {
	return RequireRole("super_admin", "ops_admin", "operator")
}

// RequireAdminRole 管理类（机房机柜、告警规则、通知通道、维保、拓扑、批量导入等）
func RequireAdminRole() gin.HandlerFunc {
	return RequireRole("super_admin", "ops_admin")
}
