package v1

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/idrac/idrac-admin/internal/api/response"
	"github.com/idrac/idrac-admin/internal/model"
	maintsvc "github.com/idrac/idrac-admin/internal/service/maint"
)

type MaintHandler struct {
	svc *maintsvc.Service
}

func NewMaintHandler(svc *maintsvc.Service) *MaintHandler {
	return &MaintHandler{svc: svc}
}

func (h *MaintHandler) List(c *gin.Context) {
	serverID, _ := strconv.ParseUint(c.Query("server_id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	list, total, err := h.svc.List(serverID, page, size)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list, "total": total})
}

func (h *MaintHandler) Create(c *gin.Context) {
	var in model.MaintRecord
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.svc.Create(&in); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, gin.H{"id": in.ID})
}

func (h *MaintHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var in model.MaintRecord
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.svc.Update(id, &in); err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *MaintHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.svc.Delete(id); err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *MaintHandler) Expiring(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "90"))
	list, err := h.svc.Expiring(days)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list})
}
