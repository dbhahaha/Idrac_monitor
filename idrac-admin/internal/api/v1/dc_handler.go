package v1

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/idrac/idrac-admin/internal/api/response"
	"github.com/idrac/idrac-admin/internal/model"
	dcsvc "github.com/idrac/idrac-admin/internal/service/dc"
)

type DCHandler struct {
	svc *dcsvc.Service
}

func NewDCHandler(svc *dcsvc.Service) *DCHandler {
	return &DCHandler{svc: svc}
}

func (h *DCHandler) ListDC(c *gin.Context) {
	list, err := h.svc.ListDC()
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list})
}

func (h *DCHandler) CreateDC(c *gin.Context) {
	var in model.DataCenter
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.svc.CreateDC(&in); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, gin.H{"id": in.ID})
}

func (h *DCHandler) UpdateDC(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var in model.DataCenter
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.svc.UpdateDC(id, &in); err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *DCHandler) DeleteDC(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.svc.DeleteDC(id); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

// ===== Room =====

func (h *DCHandler) ListRoom(c *gin.Context) {
	dcID, _ := strconv.ParseUint(c.Query("dc_id"), 10, 64)
	list, err := h.svc.ListRoom(dcID)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list})
}

func (h *DCHandler) CreateRoom(c *gin.Context) {
	var in model.Room
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.svc.CreateRoom(&in); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, gin.H{"id": in.ID})
}

func (h *DCHandler) UpdateRoom(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var in model.Room
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.svc.UpdateRoom(id, &in); err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *DCHandler) DeleteRoom(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.svc.DeleteRoom(id); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

// ===== Rack =====

func (h *DCHandler) ListRack(c *gin.Context) {
	roomID, _ := strconv.ParseUint(c.Query("room_id"), 10, 64)
	list, err := h.svc.ListRack(roomID)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list})
}

func (h *DCHandler) RackDetail(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	d, err := h.svc.RackDetailWith(id)
	if err != nil {
		response.NotFound(c)
		return
	}
	response.OK(c, d)
}

func (h *DCHandler) CreateRack(c *gin.Context) {
	var in model.Rack
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.svc.CreateRack(&in); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, gin.H{"id": in.ID})
}

func (h *DCHandler) UpdateRack(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var in model.Rack
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.svc.UpdateRack(id, &in); err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *DCHandler) DeleteRack(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.svc.DeleteRack(id); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

// ===== RoomDecoration =====

func (h *DCHandler) ListDecoration(c *gin.Context) {
	roomID, _ := strconv.ParseUint(c.Query("room_id"), 10, 64)
	list, err := h.svc.ListDecoration(roomID)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list})
}

func (h *DCHandler) CreateDecoration(c *gin.Context) {
	var in model.RoomDecoration
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.svc.CreateDecoration(&in); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, gin.H{"id": in.ID})
}

func (h *DCHandler) UpdateDecoration(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var in model.RoomDecoration
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.svc.UpdateDecoration(id, &in); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *DCHandler) DeleteDecoration(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.svc.DeleteDecoration(id); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

// AssignServer 分配单台服务器到机柜 U 位
func (h *DCHandler) AssignServer(c *gin.Context) {
	var req struct {
		ServerID uint64 `json:"server_id" binding:"required"`
		RackID   uint64 `json:"rack_id"`
		UStart   int    `json:"u_start"`
		UHeight  int    `json:"u_height"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.svc.AssignServer(dcsvc.AssignInput{
		ServerID: req.ServerID,
		RackID:   req.RackID,
		UStart:   req.UStart,
		UHeight:  req.UHeight,
	}); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

// BatchMoveServers 跨机柜批量搬迁
func (h *DCHandler) BatchMoveServers(c *gin.Context) {
	var req struct {
		TargetRackID uint64           `json:"target_rack_id" binding:"required"`
		Items        []dcsvc.MoveItem `json:"items" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.svc.BatchMove(req.TargetRackID, req.Items); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

// BatchAssignServers 批量分配（前端在机柜内做布局后一次性提交）
func (h *DCHandler) BatchAssignServers(c *gin.Context) {
	rackID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		Items []dcsvc.BatchAssignItem `json:"items" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.svc.BatchAssign(rackID, req.Items); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

// UnassignedServers 列出未分配机柜的服务器
func (h *DCHandler) UnassignedServers(c *gin.Context) {
	kw := c.Query("keyword")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "200"))
	list, err := h.svc.UnassignedServers(kw, limit)
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list})
}

// ExportTopology 导出拓扑（JSON 附件）
func (h *DCHandler) ExportTopology(c *gin.Context) {
	t, err := h.svc.ExportTopology()
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	c.Header("Content-Disposition", `attachment; filename="topology.json"`)
	c.JSON(200, t)
}

// ImportTopology 导入拓扑
func (h *DCHandler) ImportTopology(c *gin.Context) {
	var in dcsvc.TopologyExport
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, "JSON 不合法："+err.Error())
		return
	}
	res, err := h.svc.ImportTopology(&in)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, res)
}

// Topology 整体拓扑
func (h *DCHandler) Topology(c *gin.Context) {
	t, err := h.svc.Topology()
	if err != nil {
		response.Internal(c, err.Error())
		return
	}
	response.OK(c, t)
}
