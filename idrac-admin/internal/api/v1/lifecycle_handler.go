package v1

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/idrac/idrac-admin/internal/api/middleware"
	"github.com/idrac/idrac-admin/internal/api/response"
	lcsvc "github.com/idrac/idrac-admin/internal/service/lifecycle"
)

type LifecycleHandler struct {
	svc *lcsvc.Service
}

func NewLifecycleHandler(svc *lcsvc.Service) *LifecycleHandler {
	return &LifecycleHandler{svc: svc}
}

func (h *LifecycleHandler) ListTickets(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	srvID, _ := strconv.ParseUint(c.Query("server_id"), 10, 64)
	list, total, err := h.svc.List(&lcsvc.ListParams{
		Page:     page,
		Size:     size,
		Status:   c.Query("status"),
		Type:     c.Query("type"),
		ServerID: srvID,
		Role:     ctxRole(c),
		TenantID: ctxTenant(c),
	})
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list, "total": total})
}

func (h *LifecycleHandler) GetTicket(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	t, err := h.svc.Get(id)
	if err != nil {
		response.NotFound(c)
		return
	}
	response.OK(c, t)
}

func (h *LifecycleHandler) CreateTicket(c *gin.Context) {
	var req struct {
		ServerID      uint64 `json:"server_id" binding:"required"`
		Type          string `json:"type" binding:"required"`
		TargetRackID  uint64 `json:"target_rack_id"`
		TargetUStart  int    `json:"target_u_start"`
		TargetUHeight int    `json:"target_u_height"`
		Reason        string `json:"reason"`
		Remark        string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	uname, _ := c.Get(middleware.CtxUsername)
	t, err := h.svc.Create(&lcsvc.CreateInput{
		ServerID:      req.ServerID,
		Type:          req.Type,
		TargetRackID:  req.TargetRackID,
		TargetUStart:  req.TargetUStart,
		TargetUHeight: req.TargetUHeight,
		Reason:        req.Reason,
		Remark:        req.Remark,
		RequesterID:   ctxUserID(c),
		RequesterName: castStr(uname),
	})
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, t)
}

func (h *LifecycleHandler) CancelTicket(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.svc.Cancel(id, ctxUserID(c), ctxRole(c)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *LifecycleHandler) ApproveTicket(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	uname, _ := c.Get(middleware.CtxUsername)
	if err := h.svc.Approve(id, ctxUserID(c), castStr(uname)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *LifecycleHandler) RejectTicket(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&req)
	uname, _ := c.Get(middleware.CtxUsername)
	if err := h.svc.Reject(id, ctxUserID(c), castStr(uname), req.Reason); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *LifecycleHandler) ExecuteTicket(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	uname, _ := c.Get(middleware.CtxUsername)
	if err := h.svc.Execute(id, ctxUserID(c), castStr(uname)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func castStr(v interface{}) string {
	s, _ := v.(string)
	return s
}
