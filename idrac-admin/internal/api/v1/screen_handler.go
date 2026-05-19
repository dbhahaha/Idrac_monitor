package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/idrac/idrac-admin/internal/api/response"
	alertsvc "github.com/idrac/idrac-admin/internal/service/alert"
	dcsvc "github.com/idrac/idrac-admin/internal/service/dc"
	srvsvc "github.com/idrac/idrac-admin/internal/service/server"
)

type ScreenHandler struct {
	srvSvc   *srvsvc.Service
	alertSvc *alertsvc.Service
	dcSvc    *dcsvc.Service
}

func NewScreenHandler(
	srvSvc *srvsvc.Service,
	alertSvc *alertsvc.Service,
	dcSvc *dcsvc.Service,
) *ScreenHandler {
	return &ScreenHandler{srvSvc: srvSvc, alertSvc: alertSvc, dcSvc: dcSvc}
}

func (h *ScreenHandler) Overview(c *gin.Context) {
	srvStat, _ := h.srvSvc.Stats()
	alertStat, _ := h.alertSvc.Stats()
	topo, _ := h.dcSvc.Topology()
	alerts, _, _ := h.alertSvc.List(&alertsvc.ListParams{
		Page: 1, Size: 20, Status: "firing",
	})
	response.OK(c, gin.H{
		"server_stats": srvStat,
		"alert_stats":  alertStat,
		"topology":     topo,
		"firing_top":   alerts,
	})
}
