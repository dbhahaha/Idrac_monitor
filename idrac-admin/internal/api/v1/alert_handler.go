package v1

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/idrac/idrac-admin/internal/api/middleware"
	"github.com/idrac/idrac-admin/internal/api/response"
	alertsvc "github.com/idrac/idrac-admin/internal/service/alert"
)

type AlertHandler struct {
	svc *alertsvc.Service
}

func NewAlertHandler(svc *alertsvc.Service) *AlertHandler {
	return &AlertHandler{svc: svc}
}

func (h *AlertHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	serverID, _ := strconv.ParseUint(c.Query("server_id"), 10, 64)
	list, total, err := h.svc.List(&alertsvc.ListParams{
		Page:     page,
		Size:     size,
		Status:   c.Query("status"),
		Severity: c.Query("severity"),
		ServerID: serverID,
		Keyword:  c.Query("keyword"),
		Role:     ctxRole(c),
		TenantID: ctxTenant(c),
	})
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list, "total": total})
}

func (h *AlertHandler) Stats(c *gin.Context) {
	st, err := h.svc.StatsWithTenant(ctxRole(c), ctxTenant(c))
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, st)
}

func (h *AlertHandler) Ack(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	uname, _ := c.Get(middleware.CtxUsername)
	user, _ := uname.(string)
	if err := h.svc.Ack(id, user); err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *AlertHandler) Resolve(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.svc.Resolve(id); err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, nil)
}
