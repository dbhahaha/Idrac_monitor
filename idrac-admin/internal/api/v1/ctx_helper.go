package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/idrac/idrac-admin/internal/api/middleware"
)

func ctxRole(c *gin.Context) string {
	v, _ := c.Get(middleware.CtxRole)
	s, _ := v.(string)
	return s
}

func ctxTenant(c *gin.Context) uint64 {
	v, _ := c.Get(middleware.CtxTenantID)
	id, _ := v.(uint64)
	return id
}

func ctxUserID(c *gin.Context) uint64 {
	v, _ := c.Get(middleware.CtxUserID)
	id, _ := v.(uint64)
	return id
}
