package v1

import (
	"context"
	"io"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
	"github.com/idrac/idrac-admin/internal/api/response"
	"github.com/idrac/idrac-admin/internal/pkg/logger"
	alertsvc "github.com/idrac/idrac-admin/internal/service/alert"
	connsvc "github.com/idrac/idrac-admin/internal/service/connchecker"
	hwsvc "github.com/idrac/idrac-admin/internal/service/hardware"
	maintsvc "github.com/idrac/idrac-admin/internal/service/maint"
	srvsvc "github.com/idrac/idrac-admin/internal/service/server"
	"github.com/idrac/idrac-admin/internal/task"
	"go.uber.org/zap"
)

type ServerHandler struct {
	svc      *srvsvc.Service
	connSvc  *connsvc.Service
	hwSvc    *hwsvc.Service
	alertSvc *alertsvc.Service
	maintSvc *maintsvc.Service
	asynqCli *asynq.Client
}

func NewServerHandler(
	svc *srvsvc.Service,
	connSvc *connsvc.Service,
	hwSvc *hwsvc.Service,
	alertSvc *alertsvc.Service,
	maintSvc *maintsvc.Service,
	asynqCli *asynq.Client,
) *ServerHandler {
	return &ServerHandler{
		svc:      svc,
		connSvc:  connSvc,
		hwSvc:    hwSvc,
		alertSvc: alertSvc,
		maintSvc: maintSvc,
		asynqCli: asynqCli,
	}
}

func (h *ServerHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	list, total, err := h.svc.List(&srvsvc.ListParams{
		Page:       page,
		Size:       size,
		Keyword:    c.Query("keyword"),
		Brand:      c.Query("brand"),
		Health:     c.Query("health"),
		ConnStatus: c.Query("conn_status"),
		Role:       ctxRole(c),
		TenantID:   ctxTenant(c),
	})
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list, "total": total})
}

func (h *ServerHandler) Get(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	srv, err := h.svc.GetByID(id)
	if err != nil {
		response.NotFound(c)
		return
	}
	response.OK(c, srv)
}

type createServerReq struct {
	Hostname    string `json:"hostname"`
	BMCIP       string `json:"bmc_ip" binding:"required"`
	BMCPort     int    `json:"bmc_port"`
	BMCProtocol string `json:"bmc_protocol"`
	Username    string `json:"username" binding:"required"`
	Password    string `json:"password" binding:"required"`
	Brand       string `json:"brand"`
	Model       string `json:"model"`
	Datacenter  string `json:"datacenter"`
	Room        string `json:"room"`
	Rack        string `json:"rack"`
	UPosition   string `json:"u_position"`
	Tags        string `json:"tags"`
	Remark      string `json:"remark"`
	RackID      uint64 `json:"rack_id"`
	UStart      int    `json:"u_start"`
	UHeight     int    `json:"u_height"`
}

func (h *ServerHandler) Create(c *gin.Context) {
	start := time.Now()
	var req createServerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.L.Warn("create_server bad_request",
			zap.Error(err),
			zap.Duration("elapsed", time.Since(start)))
		response.BadRequest(c, "参数错误")
		return
	}
	tenantID := ctxTenant(c)
	logger.L.Info("create_server begin",
		zap.Uint64("tenant_id", tenantID),
		zap.String("bmc_ip", req.BMCIP),
		zap.Int("bmc_port", req.BMCPort),
		zap.String("hostname", req.Hostname),
		zap.Uint64("rack_id", req.RackID))

	srv, err := h.svc.Create(&srvsvc.CreateInput{
		TenantID:    tenantID,
		Hostname:    req.Hostname,
		BMCIP:       req.BMCIP,
		BMCPort:     req.BMCPort,
		BMCProtocol: req.BMCProtocol,
		Username:    req.Username,
		Password:    req.Password,
		Brand:       req.Brand,
		Model:       req.Model,
		Datacenter:  req.Datacenter,
		Room:        req.Room,
		Rack:        req.Rack,
		UPosition:   req.UPosition,
		Tags:        req.Tags,
		Remark:      req.Remark,
		RackID:      req.RackID,
		UStart:      req.UStart,
		UHeight:     req.UHeight,
	})
	if err != nil {
		logger.L.Warn("create_server svc_error",
			zap.Error(err),
			zap.String("bmc_ip", req.BMCIP),
			zap.Duration("elapsed", time.Since(start)))
		response.BadRequest(c, err.Error())
		return
	}
	logger.L.Info("create_server svc_ok",
		zap.Uint64("id", srv.ID),
		zap.String("bmc_ip", srv.BMCIP),
		zap.Duration("elapsed", time.Since(start)))

	h.enqueueCheck(srv.ID)
	response.OK(c, gin.H{"id": srv.ID})
	logger.L.Info("create_server response_sent",
		zap.Uint64("id", srv.ID),
		zap.Duration("elapsed", time.Since(start)))
}

type updateServerReq struct {
	Hostname    string `json:"hostname"`
	BMCPort     int    `json:"bmc_port"`
	BMCProtocol string `json:"bmc_protocol"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	Brand       string `json:"brand"`
	Model       string `json:"model"`
	Datacenter  string `json:"datacenter"`
	Room        string `json:"room"`
	Rack        string `json:"rack"`
	UPosition   string `json:"u_position"`
	Tags        string `json:"tags"`
	Remark      string `json:"remark"`
	RackID      uint64 `json:"rack_id"`
	UStart      int    `json:"u_start"`
	UHeight     int    `json:"u_height"`
}

func (h *ServerHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req updateServerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.svc.Update(id, &srvsvc.UpdateInput{
		Hostname:    req.Hostname,
		BMCPort:     req.BMCPort,
		BMCProtocol: req.BMCProtocol,
		Username:    req.Username,
		Password:    req.Password,
		Brand:       req.Brand,
		Model:       req.Model,
		Datacenter:  req.Datacenter,
		Room:        req.Room,
		Rack:        req.Rack,
		UPosition:   req.UPosition,
		Tags:        req.Tags,
		Remark:      req.Remark,
		RackID:      req.RackID,
		UStart:      req.UStart,
		UHeight:     req.UHeight,
	}); err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *ServerHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.svc.Delete(id); err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, nil)
}

// CheckConn 同步触发一次连通性检查，立即返回结果
func (h *ServerHandler) CheckConn(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()
	res, err := h.connSvc.CheckAndPersist(ctx, id)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, res)
}

// RecheckAsync 异步重新检查（入队 Asynq）
func (h *ServerHandler) RecheckAsync(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	h.enqueueCheck(id)
	response.OK(c, nil)
}

// ImportTemplate 下载导入模板
func (h *ServerHandler) ImportTemplate(c *gin.Context) {
	data, err := h.svc.ExportTemplate()
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	c.Header("Content-Disposition", `attachment; filename="servers_template.xlsx"`)
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

// Import 导入 Excel
func (h *ServerHandler) Import(c *gin.Context) {
	file, _, err := c.Request.FormFile("file")
	if err != nil {
		response.BadRequest(c, "请选择文件")
		return
	}
	defer file.Close()
	buf, err := io.ReadAll(file)
	if err != nil {
		response.BadRequest(c, "读取文件失败")
		return
	}
	res, err := h.svc.ImportExcel(buf)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	for _, id := range res.CreatedIDs {
		h.enqueueCheck(id)
	}
	response.OK(c, res)
}

// Stats 资产统计（仪表盘用）
func (h *ServerHandler) Stats(c *gin.Context) {
	st, err := h.svc.StatsWithTenant(ctxRole(c), ctxTenant(c))
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, st)
}

// PowerControl 电源控制
func (h *ServerHandler) PowerControl(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	action := c.Query("action")
	if action == "" {
		response.BadRequest(c, "action 不能为空")
		return
	}
	srv, err := h.svc.GetByID(id)
	if err != nil {
		response.NotFound(c)
		return
	}
	pwd, err := h.svc.DecryptPassword(srv)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 20*time.Second)
	defer cancel()
	col, _, err := buildCollector(ctx, srv, pwd)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	defer col.Close()
	if err := col.PowerControl(ctx, action); err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *ServerHandler) enqueueCheck(id uint64) {
	if h.asynqCli == nil {
		logger.L.Info("create_server enqueue_skip", zap.Uint64("server_id", id), zap.String("reason", "asynq_client_nil"))
		return
	}
	// 异步入队：避免 Redis 不可达或网络慢时阻塞 HTTP（前端常见 15s 超时）
	go func(sid uint64) {
		t, err := task.NewConnCheck(sid)
		if err != nil {
			logger.L.Warn("create_server enqueue_task_build_failed", zap.Uint64("server_id", sid), zap.Error(err))
			return
		}
		info, err := h.asynqCli.Enqueue(t, asynq.MaxRetry(3))
		if err != nil {
			logger.L.Warn("create_server enqueue_failed", zap.Uint64("server_id", sid), zap.Error(err))
			return
		}
		logger.L.Info("create_server enqueue_ok", zap.Uint64("server_id", sid), zap.String("task_id", info.ID))
	}(id)
}

// Detail 服务器详情聚合：基础信息 + 当前传感器 + 电源 + 最近告警 + 硬件清单 + 维保记录
func (h *ServerHandler) Detail(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	srv, err := h.svc.GetByID(id)
	if err != nil {
		response.NotFound(c)
		return
	}
	sensors, _ := h.hwSvc.ListSensors(id)
	supplies, _ := h.hwSvc.ListPower(id)
	processors, _ := h.hwSvc.ListProcessors(id)
	memory, _ := h.hwSvc.ListMemory(id)
	storage, _ := h.hwSvc.ListStorage(id)
	networks, _ := h.hwSvc.ListNetworks(id)
	controllers, _ := h.hwSvc.ListControllers(id)
	volumes, _ := h.hwSvc.ListVolumes(id)
	alerts, _, _ := h.alertSvc.List(&alertsvc.ListParams{
		Page: 1, Size: 20, ServerID: id,
	})
	var maints interface{}
	if h.maintSvc != nil {
		list, _, _ := h.maintSvc.List(id, 1, 50)
		maints = list
	}
	response.OK(c, gin.H{
		"server":      srv,
		"sensors":     sensors,
		"supplies":    supplies,
		"processors":  processors,
		"memory":      memory,
		"storage":     storage,
		"networks":    networks,
		"controllers": controllers,
		"volumes":     volumes,
		"alerts":      alerts,
		"maints":      maints,
	})
}

// CollectNow 立即完整采集（同步）
func (h *ServerHandler) CollectNow(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
	defer cancel()
	res, err := h.hwSvc.Collect(ctx, id)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, res)
}

// Events 事件日志列表
func (h *ServerHandler) Events(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	list, total, err := h.hwSvc.ListEvents(id, page, size)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list, "total": total})
}

// Metrics 时序数据
func (h *ServerHandler) Metrics(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	metric := c.Query("metric")
	if metric == "" {
		response.BadRequest(c, "metric 不能为空")
		return
	}
	fromStr := c.Query("from")
	toStr := c.Query("to")
	to := time.Now()
	from := to.Add(-1 * time.Hour)
	if fromStr != "" {
		if v, err := strconv.ParseInt(fromStr, 10, 64); err == nil {
			from = time.UnixMilli(v)
		}
	}
	if toStr != "" {
		if v, err := strconv.ParseInt(toStr, 10, 64); err == nil {
			to = time.UnixMilli(v)
		}
	}
	// 前端可在长时间窗口下传更大的 limit；空时使用一个对 24h@1min 也够用的默认
	limit := 4000
	if v, err := strconv.Atoi(c.Query("limit")); err == nil && v > 0 {
		limit = v
	}
	pts, err := h.hwSvc.QueryMetrics(id, metric, from, to, limit)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"points": pts})
}
