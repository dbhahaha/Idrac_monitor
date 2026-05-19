package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
	"github.com/idrac/idrac-admin/internal/api/middleware"
	v1 "github.com/idrac/idrac-admin/internal/api/v1"
	"github.com/idrac/idrac-admin/internal/model"
	"github.com/idrac/idrac-admin/internal/pkg/auth"
	"github.com/idrac/idrac-admin/internal/pkg/logger"
	alertsvc "github.com/idrac/idrac-admin/internal/service/alert"
	auditsvc "github.com/idrac/idrac-admin/internal/service/audit"
	connsvc "github.com/idrac/idrac-admin/internal/service/connchecker"
	dcsvc "github.com/idrac/idrac-admin/internal/service/dc"
	hwsvc "github.com/idrac/idrac-admin/internal/service/hardware"
	maintsvc "github.com/idrac/idrac-admin/internal/service/maint"
	notifysvc "github.com/idrac/idrac-admin/internal/service/notify"
	reportsvc "github.com/idrac/idrac-admin/internal/service/report"
	rulesvc "github.com/idrac/idrac-admin/internal/service/rule"
	srvsvc "github.com/idrac/idrac-admin/internal/service/server"
	settingsvc "github.com/idrac/idrac-admin/internal/service/setting"
	ssosvc "github.com/idrac/idrac-admin/internal/service/sso"
	tenantsvc "github.com/idrac/idrac-admin/internal/service/tenant"
	usersvc "github.com/idrac/idrac-admin/internal/service/user"
	lifecyclesvc "github.com/idrac/idrac-admin/internal/service/lifecycle"
	"go.uber.org/zap"
)

// Deps API 层依赖
type Deps struct {
	UserSvc   *usersvc.Service
	SrvSvc    *srvsvc.Service
	ConnSvc   *connsvc.Service
	HwSvc     *hwsvc.Service
	AlertSvc  *alertsvc.Service
	NotifySvc *notifysvc.Service
	DcSvc     *dcsvc.Service
	RuleSvc   *rulesvc.Service
	MaintSvc  *maintsvc.Service
	AuditSvc  *auditsvc.Service
	ReportSvc *reportsvc.Service
	SSOSvc    *ssosvc.Service
	TenantSvc  *tenantsvc.Service
	LCSvc      *lifecyclesvc.Service
	SettingSvc *settingsvc.Service
	JWT        *auth.JWTManager
	Asynq      *asynq.Client
}

func NewRouter(mode string, deps *Deps) *gin.Engine {
	gin.SetMode(mode)
	r := gin.New()
	// Gin 默认访问日志在请求结束后才打印；debug 下对写操作打「开始」便于区分代理/挂起问题
	if mode == gin.DebugMode {
		r.Use(debugRequestBegin())
	}
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	authH := v1.NewAuthHandler(deps.UserSvc, deps.JWT)
	userH := v1.NewUserHandler(deps.UserSvc)
	srvH := v1.NewServerHandler(deps.SrvSvc, deps.ConnSvc, deps.HwSvc, deps.AlertSvc, deps.MaintSvc, deps.Asynq)
	alertH := v1.NewAlertHandler(deps.AlertSvc)
	notifyH := v1.NewNotifyHandler(deps.NotifySvc)
	dcH := v1.NewDCHandler(deps.DcSvc)
	ruleH := v1.NewRuleHandler(deps.RuleSvc)
	maintH := v1.NewMaintHandler(deps.MaintSvc)
	auditH := v1.NewAuditHandler(deps.AuditSvc)
	screenH := v1.NewScreenHandler(deps.SrvSvc, deps.AlertSvc, deps.DcSvc)
	reportH := v1.NewReportHandler(deps.ReportSvc)
	ssoH := v1.NewSSOHandler(deps.SSOSvc, deps.UserSvc, deps.JWT)
	tenantH := v1.NewTenantHandler(deps.TenantSvc).WithAuth(deps.UserSvc, deps.JWT)
	lcH := v1.NewLifecycleHandler(deps.LCSvc)
	settingH := v1.NewSettingHandler(deps.SettingSvc)

	api := r.Group("/api/v1")
	{
		api.POST("/auth/login", authH.Login)
		// SSO 公开端点
		api.GET("/sso/providers", ssoH.Providers)
		api.POST("/sso/ldap-login", ssoH.LDAPLogin)
		api.GET("/sso/redirect", ssoH.OIDCRedirect)
		api.GET("/sso/callback", ssoH.OIDCCallback)

		auth := api.Group("")
		auth.Use(middleware.JWTAuth(deps.JWT))
		if deps.AuditSvc != nil {
			auth.Use(middleware.Audit(deps.AuditSvc))
		}
		{
			auth.GET("/auth/me", authH.Me)
			auth.POST("/auth/logout", authH.Logout)
			auth.POST("/auth/change-password", authH.ChangePassword)

			// 用户管理（仅超管）
			users := auth.Group("/users")
			users.Use(middleware.RequireRole(model.RoleSuperAdmin))
			{
				users.GET("", userH.List)
				users.POST("", userH.Create)
				users.PUT("/:id", userH.Update)
				users.POST("/:id/reset-password", userH.ResetPassword)
				users.DELETE("/:id", userH.Delete)
			}

			// 资产（所有登录角色可读；写操作需 operator 以上；导入/批量分配需 admin）
			servers := auth.Group("/servers")
			{
				servers.GET("", srvH.List)
				servers.GET("/stats", srvH.Stats)
				servers.GET("/:id", srvH.Get)
				servers.GET("/:id/detail", srvH.Detail)
				servers.GET("/:id/events", srvH.Events)
				servers.GET("/:id/metrics", srvH.Metrics)
				servers.GET("/import-template", srvH.ImportTemplate)
				servers.GET("/unassigned", dcH.UnassignedServers)
			}
			serversW := auth.Group("/servers")
			serversW.Use(middleware.RequireWriteRole())
			{
				serversW.POST("/:id/collect", srvH.CollectNow)
				serversW.POST("", srvH.Create)
				serversW.PUT("/:id", srvH.Update)
				serversW.DELETE("/:id", srvH.Delete)
				serversW.POST("/:id/check", srvH.CheckConn)
				serversW.POST("/:id/recheck", srvH.RecheckAsync)
				serversW.POST("/:id/power", srvH.PowerControl)
				serversW.POST("/assign", dcH.AssignServer)
			}
			serversAdmin := auth.Group("/servers")
			serversAdmin.Use(middleware.RequireAdminRole())
			{
				serversAdmin.POST("/import", srvH.Import)
			}

			// 告警（读所有人；处理操作需 operator）
			alerts := auth.Group("/alerts")
			{
				alerts.GET("", alertH.List)
				alerts.GET("/stats", alertH.Stats)
			}
			alertsW := auth.Group("/alerts")
			alertsW.Use(middleware.RequireWriteRole())
			{
				alertsW.POST("/:id/ack", alertH.Ack)
				alertsW.POST("/:id/resolve", alertH.Resolve)
			}

			// 告警规则（读所有人；增删改需 admin）
			rules := auth.Group("/alert-rules")
			{
				rules.GET("", ruleH.List)
			}
			rulesAdmin := auth.Group("/alert-rules")
			rulesAdmin.Use(middleware.RequireAdminRole())
			{
				rulesAdmin.POST("", ruleH.Create)
				rulesAdmin.PUT("/:id", ruleH.Update)
				rulesAdmin.DELETE("/:id", ruleH.Delete)
			}

			// 通知通道（读所有人；增删改需 admin）
			channels := auth.Group("/notify-channels")
			{
				channels.GET("", notifyH.List)
			}
			channelsAdmin := auth.Group("/notify-channels")
			channelsAdmin.Use(middleware.RequireAdminRole())
			{
				channelsAdmin.POST("", notifyH.Create)
				channelsAdmin.PUT("/:id", notifyH.Update)
				channelsAdmin.DELETE("/:id", notifyH.Delete)
				channelsAdmin.POST("/:id/test", notifyH.Test)
			}
			auth.GET("/notify-records", notifyH.Records)

			// 数据中心 / 机房 / 机柜
			auth.GET("/topology", dcH.Topology)
			auth.GET("/topology-export", dcH.ExportTopology)

			dc := auth.Group("/datacenters")
			dc.GET("", dcH.ListDC)
			dcAdmin := auth.Group("/datacenters")
			dcAdmin.Use(middleware.RequireAdminRole())
			{
				dcAdmin.POST("", dcH.CreateDC)
				dcAdmin.PUT("/:id", dcH.UpdateDC)
				dcAdmin.DELETE("/:id", dcH.DeleteDC)
			}

			room := auth.Group("/rooms")
			room.GET("", dcH.ListRoom)
			roomAdmin := auth.Group("/rooms")
			roomAdmin.Use(middleware.RequireAdminRole())
			{
				roomAdmin.POST("", dcH.CreateRoom)
				roomAdmin.PUT("/:id", dcH.UpdateRoom)
				roomAdmin.DELETE("/:id", dcH.DeleteRoom)
			}

			rack := auth.Group("/racks")
			{
				rack.GET("", dcH.ListRack)
				rack.GET("/:id", dcH.RackDetail)
			}
			rackAdmin := auth.Group("/racks")
			rackAdmin.Use(middleware.RequireAdminRole())
			{
				rackAdmin.POST("", dcH.CreateRack)
				rackAdmin.PUT("/:id", dcH.UpdateRack)
				rackAdmin.DELETE("/:id", dcH.DeleteRack)
				rackAdmin.POST("/:id/batch-assign", dcH.BatchAssignServers)
			}

			// 机房装饰物（柱子 / 空调 / PDU / 墙体 / 门 / 标签）
			deco := auth.Group("/room-decorations")
			{
				deco.GET("", dcH.ListDecoration)
			}
			decoAdmin := auth.Group("/room-decorations")
			decoAdmin.Use(middleware.RequireAdminRole())
			{
				decoAdmin.POST("", dcH.CreateDecoration)
				decoAdmin.PUT("/:id", dcH.UpdateDecoration)
				decoAdmin.DELETE("/:id", dcH.DeleteDecoration)
			}
			authAdmin := auth.Group("")
			authAdmin.Use(middleware.RequireAdminRole())
			{
				authAdmin.POST("/servers-move", dcH.BatchMoveServers)
				authAdmin.POST("/topology-import", dcH.ImportTopology)
			}

			// 系统设置（内嵌采集间隔等）
			settingsRO := auth.Group("/settings")
			{
				settingsRO.GET("/collect", settingH.GetCollect)
			}
			settingsAdmin := auth.Group("/settings")
			settingsAdmin.Use(middleware.RequireAdminRole())
			{
				settingsAdmin.PUT("/collect", settingH.UpdateCollect)
			}

			// 报表导出
			report := auth.Group("/reports")
			{
				report.GET("/servers", reportH.Servers)
				report.GET("/alerts", reportH.Alerts)
			}

			// 操作审计（超管 / 审计员可查）
			audit := auth.Group("/audit-logs")
			audit.Use(middleware.RequireRole(model.RoleSuperAdmin, model.RoleAuditor))
			audit.GET("", auditH.List)

			// SSO 管理（仅超管）
			ssoMgr := auth.Group("/sso-providers")
			ssoMgr.Use(middleware.RequireRole(model.RoleSuperAdmin))
			{
				ssoMgr.GET("", ssoH.List)
				ssoMgr.POST("", ssoH.Create)
				ssoMgr.PUT("/:id", ssoH.Update)
				ssoMgr.DELETE("/:id", ssoH.Delete)
			}

			// 租户管理（仅超管）
			tenants := auth.Group("/tenants")
			tenants.Use(middleware.RequireRole(model.RoleSuperAdmin))
			{
				tenants.GET("", tenantH.List)
				tenants.POST("", tenantH.Create)
				tenants.PUT("/:id", tenantH.Update)
				tenants.DELETE("/:id", tenantH.Delete)
			}
			// 当前可见租户列表（所有登录用户都需要拿到，以便顶栏显示）
			auth.GET("/my-tenants", tenantH.MyTenants)
			// 切换租户上下文（写入用户当前 tenant，并签发新 token）
			auth.POST("/switch-tenant", tenantH.Switch)

			// 生命周期工单
			lc := auth.Group("/lifecycle")
			{
				lc.GET("/tickets", lcH.ListTickets)
				lc.GET("/tickets/:id", lcH.GetTicket)
				lcW := lc.Group("")
				lcW.Use(middleware.RequireWriteRole())
				{
					lcW.POST("/tickets", lcH.CreateTicket)
					lcW.POST("/tickets/:id/cancel", lcH.CancelTicket)
				}
				lcAdmin := lc.Group("")
				lcAdmin.Use(middleware.RequireAdminRole())
				{
					lcAdmin.POST("/tickets/:id/approve", lcH.ApproveTicket)
					lcAdmin.POST("/tickets/:id/reject", lcH.RejectTicket)
					lcAdmin.POST("/tickets/:id/execute", lcH.ExecuteTicket)
				}
			}

			// 大屏
			auth.GET("/screen/overview", screenH.Overview)

			// 维保
			maint := auth.Group("/maint")
			{
				maint.GET("", maintH.List)
				maint.GET("/expiring", maintH.Expiring)
			}
			maintAdmin := auth.Group("/maint")
			maintAdmin.Use(middleware.RequireAdminRole())
			{
				maintAdmin.POST("", maintH.Create)
				maintAdmin.PUT("/:id", maintH.Update)
				maintAdmin.DELETE("/:id", maintH.Delete)
			}
		}
	}

	return r
}

// debugRequestBegin 在 debug 模式下于写类请求进入时立即打日志（Gin 默认行要等响应结束才出现）
func debugRequestBegin() gin.HandlerFunc {
	return func(c *gin.Context) {
		m := c.Request.Method
		if m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions {
			c.Next()
			return
		}
		p := c.Request.URL.Path
		if strings.HasPrefix(p, "/api/") {
			logger.L.Info("http_request_begin",
				zap.String("method", m),
				zap.String("path", p),
				zap.String("remote", c.ClientIP()),
			)
		}
		c.Next()
	}
}
