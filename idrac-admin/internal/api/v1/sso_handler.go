package v1

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/idrac/idrac-admin/internal/api/response"
	"github.com/idrac/idrac-admin/internal/model"
	"github.com/idrac/idrac-admin/internal/pkg/auth"
	ssosvc "github.com/idrac/idrac-admin/internal/service/sso"
	usersvc "github.com/idrac/idrac-admin/internal/service/user"
)

type SSOHandler struct {
	svc     *ssosvc.Service
	userSvc *usersvc.Service
	jm      *auth.JWTManager
}

func NewSSOHandler(svc *ssosvc.Service, userSvc *usersvc.Service, jm *auth.JWTManager) *SSOHandler {
	return &SSOHandler{svc: svc, userSvc: userSvc, jm: jm}
}

// Providers 登录页拉取可用 SSO 列表（公开）
func (h *SSOHandler) Providers(c *gin.Context) {
	list, err := h.svc.ListEnabled()
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	out := make([]gin.H, 0, len(list))
	for _, p := range list {
		out = append(out, gin.H{
			"id":   p.ID,
			"name": p.Name,
			"type": p.Type,
		})
	}
	response.OK(c, out)
}

// LDAPLogin 用 LDAP 凭据登录（公开）
func (h *SSOHandler) LDAPLogin(c *gin.Context) {
	var req struct {
		ProviderID uint64 `json:"provider_id" binding:"required"`
		Username   string `json:"username" binding:"required"`
		Password   string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	u, err := h.svc.LoginLDAP(c.Request.Context(), req.ProviderID, req.Username, req.Password)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if u.Status != model.UserStatusEnabled {
		response.Forbidden(c, "用户已禁用")
		return
	}
	access, err := h.jm.GenerateAccessWithTenant(u.ID, u.Username, u.Role, u.TenantID)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	refresh, err := h.jm.GenerateRefreshWithTenant(u.ID, u.Username, u.Role, u.TenantID)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	_ = h.userSvc.RecordLogin(u.ID, c.ClientIP())
	response.OK(c, gin.H{
		"access_token":  access,
		"refresh_token": refresh,
		"must_change_pwd": false,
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

// OIDCRedirect 重定向到 OIDC 登录页（公开）
//
//	GET /sso/redirect?provider=<id>&redirect=<前端路径>
func (h *SSOHandler) OIDCRedirect(c *gin.Context) {
	pid, err := strconv.ParseUint(c.Query("provider"), 10, 64)
	if err != nil || pid == 0 {
		response.BadRequest(c, "provider 参数缺失")
		return
	}
	front := c.Query("redirect")
	if front == "" {
		front = "/"
	}
	redirectURL, err := h.svc.PrepareOIDCRedirect(c.Request.Context(), pid, front)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	c.Redirect(http.StatusFound, redirectURL)
}

// OIDCCallback OIDC 回调（公开）
//
//	GET /sso/callback?state=&code=
func (h *SSOHandler) OIDCCallback(c *gin.Context) {
	state := c.Query("state")
	code := c.Query("code")
	if state == "" || code == "" {
		response.BadRequest(c, "缺少 state/code")
		return
	}
	u, frontRedirect, err := h.svc.HandleOIDCCallback(c.Request.Context(), state, code)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if u.Status != model.UserStatusEnabled {
		response.Forbidden(c, "用户已禁用")
		return
	}
	access, err := h.jm.GenerateAccessWithTenant(u.ID, u.Username, u.Role, u.TenantID)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	refresh, err := h.jm.GenerateRefreshWithTenant(u.ID, u.Username, u.Role, u.TenantID)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	_ = h.userSvc.RecordLogin(u.ID, c.ClientIP())
	q := url.Values{}
	q.Set("access_token", access)
	q.Set("refresh_token", refresh)
	q.Set("redirect", frontRedirect)
	target := "/#/sso/callback?" + q.Encode()
	c.Redirect(http.StatusFound, target)
}

// ---- 管理 API（superAdmin）----

func (h *SSOHandler) List(c *gin.Context) {
	list, err := h.svc.List()
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list})
}

func (h *SSOHandler) Create(c *gin.Context) {
	var p model.SSOProvider
	if err := c.ShouldBindJSON(&p); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	p.ID = 0
	if err := h.svc.Save(&p); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, p)
}

func (h *SSOHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var p model.SSOProvider
	if err := c.ShouldBindJSON(&p); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	p.ID = id
	if err := h.svc.Save(&p); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, p)
}

func (h *SSOHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.svc.Delete(id); err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, nil)
}
