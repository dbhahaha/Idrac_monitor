package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/idrac/idrac-admin/internal/api/response"
	settingsvc "github.com/idrac/idrac-admin/internal/service/setting"
)

type SettingHandler struct {
	svc *settingsvc.Service
}

func NewSettingHandler(svc *settingsvc.Service) *SettingHandler {
	return &SettingHandler{svc: svc}
}

// GetCollect 返回当前内嵌采集设置
func (h *SettingHandler) GetCollect(c *gin.Context) {
	response.OK(c, gin.H{
		"collect_interval_minutes": h.svc.CollectInterval(),
	})
}

// UpdateCollect 更新内嵌采集间隔（分钟）
func (h *SettingHandler) UpdateCollect(c *gin.Context) {
	var req struct {
		IntervalMinutes int `json:"collect_interval_minutes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.svc.SetCollectInterval(req.IntervalMinutes); err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{
		"collect_interval_minutes": h.svc.CollectInterval(),
	})
}
