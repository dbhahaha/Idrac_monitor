package v1

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/idrac/idrac-admin/internal/api/middleware"
	"github.com/idrac/idrac-admin/internal/api/response"
	"github.com/idrac/idrac-admin/internal/model"
	"github.com/idrac/idrac-admin/internal/pkg/auth"
	tenantsvc "github.com/idrac/idrac-admin/internal/service/tenant"
	usersvc "github.com/idrac/idrac-admin/internal/service/user"
)

type TenantHandler struct {
	svc     *tenantsvc.Service
	userSvc *usersvc.Service
	jm      *auth.JWTManager
}

func NewTenantHandler(svc *tenantsvc.Service) *TenantHandler {
	return &TenantHandler{svc: svc}
}

// 用一个补充方法注入额外依赖（保持构造函数签名干净）
func (h *TenantHandler) WithAuth(userSvc *usersvc.Service, jm *auth.JWTManager) *TenantHandler {
	h.userSvc = userSvc
	h.jm = jm
	return h
}

func (h *TenantHandler) List(c *gin.Context) {
	list, err := h.svc.List()
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list})
}

func (h *TenantHandler) Create(c *gin.Context) {
	var t model.Tenant
	if err := c.ShouldBindJSON(&t); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	t.ID = 0
	if err := h.svc.Save(&t); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, t)
}

func (h *TenantHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var t model.Tenant
	if err := c.ShouldBindJSON(&t); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	t.ID = id
	if err := h.svc.Save(&t); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, t)
}

func (h *TenantHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.svc.Delete(id); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

// MyTenants 当前用户可见租户
func (h *TenantHandler) MyTenants(c *gin.Context) {
	role, _ := c.Get(middleware.CtxRole)
	jwtTid, _ := c.Get(middleware.CtxTenantID)
	uid, _ := c.Get(middleware.CtxUserID)
	roleStr, _ := role.(string)
	activeTenant, _ := jwtTid.(uint64)
	uidU, _ := uid.(uint64)
	var homeTenant uint64
	if uidU > 0 && h.userSvc != nil {
		if u, err := h.userSvc.GetByID(uidU); err == nil {
			homeTenant = u.TenantID
		}
	}
	list, err := h.svc.AccessibleTenants(roleStr, homeTenant)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list, "current": activeTenant})
}

// Switch 切换当前操作的租户上下文，返回新的 access/refresh token
func (h *TenantHandler) Switch(c *gin.Context) {
	var req struct {
		TenantID uint64 `json:"tenant_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	role, _ := c.Get(middleware.CtxRole)
	uid, _ := c.Get(middleware.CtxUserID)
	uname, _ := c.Get(middleware.CtxUsername)
	roleStr, _ := role.(string)
	uidU, _ := uid.(uint64)
	unameStr, _ := uname.(string)
	if h.userSvc == nil {
		response.Internal(c, "依赖未注入")
		return
	}
	u, err := h.userSvc.GetByID(uidU)
	if err != nil {
		response.Internal(c, "用户不存在")
		return
	}
	if !h.svc.CanAccess(roleStr, u.TenantID, req.TenantID) {
		response.Forbidden(c, "无权访问目标租户")
		return
	}
	access, err := h.jm.GenerateAccessWithTenant(uidU, unameStr, roleStr, req.TenantID)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	refresh, err := h.jm.GenerateRefreshWithTenant(uidU, unameStr, roleStr, req.TenantID)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{
		"access_token":  access,
		"refresh_token": refresh,
		"tenant_id":     req.TenantID,
	})
}
