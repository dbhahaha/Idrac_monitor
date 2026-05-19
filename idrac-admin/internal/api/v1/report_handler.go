package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/idrac/idrac-admin/internal/api/response"
	reportsvc "github.com/idrac/idrac-admin/internal/service/report"
)

type ReportHandler struct {
	svc *reportsvc.Service
}

func NewReportHandler(svc *reportsvc.Service) *ReportHandler {
	return &ReportHandler{svc: svc}
}

func (h *ReportHandler) Servers(c *gin.Context) {
	data, err := h.svc.ExportServers()
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	c.Header("Content-Disposition", `attachment; filename="servers.xlsx"`)
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

func (h *ReportHandler) Alerts(c *gin.Context) {
	data, err := h.svc.ExportAlerts(c.Query("status"), c.Query("severity"))
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	c.Header("Content-Disposition", `attachment; filename="alerts.xlsx"`)
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}
