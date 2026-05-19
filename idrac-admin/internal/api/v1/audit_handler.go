package v1

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/idrac/idrac-admin/internal/api/response"
	auditsvc "github.com/idrac/idrac-admin/internal/service/audit"
)

type AuditHandler struct {
	svc *auditsvc.Service
}

func NewAuditHandler(svc *auditsvc.Service) *AuditHandler {
	return &AuditHandler{svc: svc}
}

func (h *AuditHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	list, total, err := h.svc.List(&auditsvc.ListParams{
		Page:     page,
		Size:     size,
		Keyword:  c.Query("keyword"),
		Username: c.Query("username"),
		Action:   c.Query("action"),
	})
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list, "total": total})
}
