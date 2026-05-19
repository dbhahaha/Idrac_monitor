package v1

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/idrac/idrac-admin/internal/api/response"
	notifysvc "github.com/idrac/idrac-admin/internal/service/notify"
)

type NotifyHandler struct {
	svc *notifysvc.Service
}

func NewNotifyHandler(svc *notifysvc.Service) *NotifyHandler {
	return &NotifyHandler{svc: svc}
}

func (h *NotifyHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	list, total, err := h.svc.List(page, size)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list, "total": total})
}

type createChannelReq struct {
	Name        string `json:"name" binding:"required"`
	Type        string `json:"type" binding:"required"`
	Enabled     bool   `json:"enabled"`
	MinSeverity string `json:"min_severity"`
	Config      string `json:"config" binding:"required"`
	Remark      string `json:"remark"`
}

func (h *NotifyHandler) Create(c *gin.Context) {
	var req createChannelReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	ch, err := h.svc.Create(&notifysvc.CreateInput{
		Name:        req.Name,
		Type:        req.Type,
		Enabled:     req.Enabled,
		MinSeverity: req.MinSeverity,
		Config:      req.Config,
		Remark:      req.Remark,
	})
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, gin.H{"id": ch.ID})
}

type updateChannelReq struct {
	Name        string `json:"name"`
	Enabled     *bool  `json:"enabled"`
	MinSeverity string `json:"min_severity"`
	Config      string `json:"config"`
	Remark      string `json:"remark"`
}

func (h *NotifyHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req updateChannelReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.svc.Update(id, &notifysvc.UpdateInput{
		Name:        req.Name,
		Enabled:     req.Enabled,
		MinSeverity: req.MinSeverity,
		Config:      req.Config,
		Remark:      req.Remark,
	}); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *NotifyHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.svc.Delete(id); err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *NotifyHandler) Test(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.svc.SendTest(id); err != nil {
		response.BadRequest(c, "测试发送失败："+err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *NotifyHandler) Records(c *gin.Context) {
	alertID, _ := strconv.ParseUint(c.Query("alert_id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	list, total, err := h.svc.ListRecords(alertID, page, size)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list, "total": total})
}
