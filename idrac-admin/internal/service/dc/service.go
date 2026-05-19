package dc

import (
	"errors"
	"fmt"

	"github.com/idrac/idrac-admin/internal/model"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Service { return &Service{db: db} }

// =============== DataCenter ===============

func (s *Service) ListDC() ([]*model.DataCenter, error) {
	var list []*model.DataCenter
	err := s.db.Order("id ASC").Find(&list).Error
	return list, err
}

func (s *Service) CreateDC(in *model.DataCenter) error {
	if in.Name == "" {
		return errors.New("名称不能为空")
	}
	return s.db.Create(in).Error
}

func (s *Service) UpdateDC(id uint64, in *model.DataCenter) error {
	return s.db.Model(&model.DataCenter{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"name":   in.Name,
			"code":   in.Code,
			"region": in.Region,
			"remark": in.Remark,
		}).Error
}

func (s *Service) DeleteDC(id uint64) error {
	var cnt int64
	if err := s.db.Model(&model.Room{}).Where("dc_id = ?", id).Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		return errors.New("该数据中心下还有机房，不能删除")
	}
	return s.db.Delete(&model.DataCenter{}, id).Error
}

// =============== Room ===============

func (s *Service) ListRoom(dcID uint64) ([]*model.Room, error) {
	var list []*model.Room
	q := s.db.Order("id ASC")
	if dcID > 0 {
		q = q.Where("dc_id = ?", dcID)
	}
	err := q.Find(&list).Error
	return list, err
}

func (s *Service) CreateRoom(in *model.Room) error {
	if in.Name == "" || in.DCID == 0 {
		return errors.New("名称与所属数据中心不能为空")
	}
	return s.db.Create(in).Error
}

func (s *Service) UpdateRoom(id uint64, in *model.Room) error {
	return s.db.Model(&model.Room{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"name":   in.Name,
			"code":   in.Code,
			"remark": in.Remark,
		}).Error
}

func (s *Service) DeleteRoom(id uint64) error {
	var cnt int64
	if err := s.db.Model(&model.Rack{}).Where("room_id = ?", id).Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		return errors.New("该机房下还有机柜，不能删除")
	}
	return s.db.Delete(&model.Room{}, id).Error
}

// =============== Rack ===============

func (s *Service) ListRack(roomID uint64) ([]*model.Rack, error) {
	var list []*model.Rack
	q := s.db.Order("row_idx ASC, col_idx ASC, id ASC")
	if roomID > 0 {
		q = q.Where("room_id = ?", roomID)
	}
	err := q.Find(&list).Error
	return list, err
}

func (s *Service) GetRack(id uint64) (*model.Rack, error) {
	var r model.Rack
	if err := s.db.First(&r, id).Error; err != nil {
		return nil, err
	}
	return &r, nil
}

func normalizeRackRotation(deg int) int {
	deg = ((deg % 360) + 360) % 360
	switch {
	case deg <= 45 || deg > 315:
		return 0
	case deg <= 135:
		return 90
	case deg <= 225:
		return 180
	default:
		return 270
	}
}

func (s *Service) CreateRack(in *model.Rack) error {
	if in.Name == "" || in.RoomID == 0 {
		return errors.New("名称与所属机房不能为空")
	}
	if in.UnitCount <= 0 {
		in.UnitCount = 42
	}
	in.Rotation = normalizeRackRotation(in.Rotation)
	return s.db.Create(in).Error
}

func (s *Service) UpdateRack(id uint64, in *model.Rack) error {
	return s.db.Model(&model.Rack{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"name":       in.Name,
			"code":       in.Code,
			"unit_count": in.UnitCount,
			"row_idx":    in.RowIdx,
			"col_idx":    in.ColIdx,
			"rotation":   normalizeRackRotation(in.Rotation),
			"remark":     in.Remark,
		}).Error
}

func (s *Service) DeleteRack(id uint64) error {
	var cnt int64
	if err := s.db.Model(&model.Server{}).Where("rack_id = ?", id).Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		return errors.New("该机柜下还有服务器，不能删除")
	}
	return s.db.Delete(&model.Rack{}, id).Error
}

// =============== RoomDecoration ===============

var allowedDecorationKinds = map[string]bool{
	"pillar": true,
	"ac":     true,
	"pdu":    true,
	"wall":   true,
	"door":   true,
	"label":  true,
}

func (s *Service) ListDecoration(roomID uint64) ([]*model.RoomDecoration, error) {
	if roomID == 0 {
		return []*model.RoomDecoration{}, nil
	}
	var list []*model.RoomDecoration
	err := s.db.Where("room_id = ?", roomID).Order("id ASC").Find(&list).Error
	return list, err
}

func (s *Service) CreateDecoration(in *model.RoomDecoration) error {
	if in.RoomID == 0 {
		return errors.New("机房不能为空")
	}
	if !allowedDecorationKinds[in.Kind] {
		return fmt.Errorf("不支持的装饰物类型：%s", in.Kind)
	}
	if in.Width <= 0 {
		in.Width = 1
	}
	if in.Height <= 0 {
		in.Height = 1
	}
	return s.db.Create(in).Error
}

func (s *Service) UpdateDecoration(id uint64, in *model.RoomDecoration) error {
	if in.Kind != "" && !allowedDecorationKinds[in.Kind] {
		return fmt.Errorf("不支持的装饰物类型：%s", in.Kind)
	}
	if in.Width <= 0 {
		in.Width = 1
	}
	if in.Height <= 0 {
		in.Height = 1
	}
	updates := map[string]interface{}{
		"label":    in.Label,
		"row_idx":  in.RowIdx,
		"col_idx":  in.ColIdx,
		"width":    in.Width,
		"height":   in.Height,
		"rotation": in.Rotation,
		"color":    in.Color,
		"remark":   in.Remark,
	}
	if in.Kind != "" {
		updates["kind"] = in.Kind
	}
	return s.db.Model(&model.RoomDecoration{}).Where("id = ?", id).Updates(updates).Error
}

func (s *Service) DeleteDecoration(id uint64) error {
	return s.db.Delete(&model.RoomDecoration{}, id).Error
}

// RackDetail 机柜详情（含其下的服务器，按 U 位排序）
type RackDetail struct {
	*model.Rack
	Servers []ServerInRack `json:"servers"`
}

type ServerInRack struct {
	ID         uint64 `json:"id"`
	Hostname   string `json:"hostname"`
	BMCIP      string `json:"bmc_ip"`
	Brand      string `json:"brand"`
	Model      string `json:"model"`
	UPosition  string `json:"u_position"` // 文本 U 位；u_start 为 0 时前端/3D 可回退解析
	UStart     int    `json:"u_start"`
	UHeight    int    `json:"u_height"`
	Health     string `json:"health"`
	ConnStatus string `json:"conn_status"`
}

// AssignInput 将服务器分配到机柜 U 位
type AssignInput struct {
	ServerID uint64
	RackID   uint64 // 0 表示解绑（从机柜移出）
	UStart   int    // 0 表示不指定具体 U 位
	UHeight  int    // 默认 1
}

// AssignServer 把一台服务器分配到某机柜 U 位（支持解绑）
func (s *Service) AssignServer(in AssignInput) error {
	if in.ServerID == 0 {
		return errors.New("server_id 不能为空")
	}
	if in.RackID == 0 {
		return s.db.Model(&model.Server{}).Where("id = ?", in.ServerID).
			Updates(map[string]interface{}{
				"rack_id":  0,
				"u_start":  0,
				"u_height": 1,
			}).Error
	}
	if in.UHeight <= 0 {
		in.UHeight = 1
	}
	rack, err := s.GetRack(in.RackID)
	if err != nil {
		return err
	}
	if in.UStart > 0 {
		if in.UStart+in.UHeight-1 > rack.UnitCount {
			return fmt.Errorf("U 位超出机柜范围（共 %d U）", rack.UnitCount)
		}
		// 检查冲突
		if conflict, err := s.checkUConflict(rack.ID, in.ServerID, in.UStart, in.UHeight); err != nil {
			return err
		} else if conflict != "" {
			return fmt.Errorf("U 位与 %s 冲突", conflict)
		}
	}
	return s.db.Model(&model.Server{}).Where("id = ?", in.ServerID).
		Updates(map[string]interface{}{
			"rack_id":  in.RackID,
			"u_start":  in.UStart,
			"u_height": in.UHeight,
		}).Error
}

// BatchAssign 批量分配
type BatchAssignItem struct {
	ServerID uint64 `json:"server_id"`
	UStart   int    `json:"u_start"`
	UHeight  int    `json:"u_height"`
}

// MoveItem 跨机柜搬迁的一项
type MoveItem struct {
	ServerID uint64 `json:"server_id"`
	UStart   int    `json:"u_start"`  // 在目标机柜的起始 U（0 表示不指定，仅入柜不占位）
	UHeight  int    `json:"u_height"` // 默认沿用原值或 1
}

// BatchMove 跨机柜批量搬迁；目标机柜内会再做一次冲突检查
func (s *Service) BatchMove(targetRackID uint64, items []MoveItem) error {
	if len(items) == 0 {
		return nil
	}
	target, err := s.GetRack(targetRackID)
	if err != nil {
		return err
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		used := make([]uint64, target.UnitCount+1)
		// 目标机柜已有占用（剔除即将搬入的机器）
		var existing []struct {
			ID      uint64
			UStart  int
			UHeight int
		}
		if err := tx.Model(&model.Server{}).
			Select("id, u_start, u_height").
			Where("rack_id = ?", targetRackID).Scan(&existing).Error; err != nil {
			return err
		}
		updateSet := make(map[uint64]struct{}, len(items))
		for _, it := range items {
			updateSet[it.ServerID] = struct{}{}
		}
		for _, e := range existing {
			if _, ok := updateSet[e.ID]; ok {
				continue
			}
			h := e.UHeight
			if h <= 0 {
				h = 1
			}
			for u := e.UStart; u < e.UStart+h && u <= target.UnitCount; u++ {
				if u >= 1 {
					used[u] = e.ID
				}
			}
		}
		// 校验
		for _, it := range items {
			if it.UStart <= 0 {
				continue
			}
			h := it.UHeight
			if h <= 0 {
				h = 1
			}
			if it.UStart+h-1 > target.UnitCount {
				return fmt.Errorf("server %d 的 U 位超出目标机柜范围（%dU）",
					it.ServerID, target.UnitCount)
			}
			for u := it.UStart; u < it.UStart+h; u++ {
				if used[u] != 0 && used[u] != it.ServerID {
					return fmt.Errorf("server %d 在目标 U%d 与 server %d 冲突",
						it.ServerID, u, used[u])
				}
				used[u] = it.ServerID
			}
		}
		// 落库
		for _, it := range items {
			h := it.UHeight
			if h <= 0 {
				h = 1
			}
			if err := tx.Model(&model.Server{}).Where("id = ?", it.ServerID).
				Updates(map[string]interface{}{
					"rack_id":  targetRackID,
					"u_start":  it.UStart,
					"u_height": h,
				}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) BatchAssign(rackID uint64, items []BatchAssignItem) error {
	rack, err := s.GetRack(rackID)
	if err != nil {
		return err
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		// 先在内存中做一次完整碰撞检查
		used := make([]uint64, rack.UnitCount+1) // u -> serverID（0 表示空）
		// 已有的占用（排除即将更新的服务器）
		var existing []struct {
			ID      uint64
			UStart  int
			UHeight int
		}
		if err := tx.Model(&model.Server{}).
			Select("id, u_start, u_height").
			Where("rack_id = ?", rackID).Scan(&existing).Error; err != nil {
			return err
		}
		updateSet := make(map[uint64]struct{}, len(items))
		for _, it := range items {
			updateSet[it.ServerID] = struct{}{}
		}
		for _, e := range existing {
			if _, ok := updateSet[e.ID]; ok {
				continue
			}
			h := e.UHeight
			if h <= 0 {
				h = 1
			}
			for u := e.UStart; u < e.UStart+h && u <= rack.UnitCount; u++ {
				if u >= 1 {
					used[u] = e.ID
				}
			}
		}
		for _, it := range items {
			if it.UStart <= 0 {
				continue
			}
			h := it.UHeight
			if h <= 0 {
				h = 1
			}
			if it.UStart+h-1 > rack.UnitCount {
				return fmt.Errorf("server %d 的 U 位超出机柜范围", it.ServerID)
			}
			for u := it.UStart; u < it.UStart+h; u++ {
				if used[u] != 0 && used[u] != it.ServerID {
					return fmt.Errorf("server %d 在 U%d 与 server %d 冲突", it.ServerID, u, used[u])
				}
				used[u] = it.ServerID
			}
		}
		for _, it := range items {
			h := it.UHeight
			if h <= 0 {
				h = 1
			}
			if err := tx.Model(&model.Server{}).Where("id = ?", it.ServerID).
				Updates(map[string]interface{}{
					"rack_id":  rackID,
					"u_start":  it.UStart,
					"u_height": h,
				}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// checkUConflict 返回与 serverID 不同的占用机器名（hostname/bmc_ip），无冲突返回 ""
func (s *Service) checkUConflict(rackID, serverID uint64, uStart, uHeight int) (string, error) {
	type row struct {
		ID       uint64
		Hostname string
		BMCIP    string
		UStart   int
		UHeight  int
	}
	var existing []row
	if err := s.db.Model(&model.Server{}).
		Select("id, hostname, bmc_ip, u_start, u_height").
		Where("rack_id = ? AND id <> ?", rackID, serverID).
		Scan(&existing).Error; err != nil {
		return "", err
	}
	end := uStart + uHeight - 1
	for _, e := range existing {
		eh := e.UHeight
		if eh <= 0 {
			eh = 1
		}
		eEnd := e.UStart + eh - 1
		// 区间重叠
		if e.UStart > 0 && uStart <= eEnd && end >= e.UStart {
			if e.Hostname != "" {
				return e.Hostname, nil
			}
			return e.BMCIP, nil
		}
	}
	return "", nil
}

// UnassignedList 未分配到任何机柜的服务器（机柜内 U 位分配视图左侧池）
type UnassignedServer struct {
	ID       uint64 `json:"id"`
	Hostname string `json:"hostname"`
	BMCIP    string `json:"bmc_ip"`
	Brand    string `json:"brand"`
	Model    string `json:"model"`
	Health   string `json:"health"`
	UHeight  int    `json:"u_height"`
}

func (s *Service) UnassignedServers(keyword string, limit int) ([]UnassignedServer, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	q := s.db.Model(&model.Server{}).
		Select("id, hostname, bmc_ip, brand, model, health, u_height").
		Where("rack_id = 0 OR rack_id IS NULL")
	if keyword != "" {
		k := "%" + keyword + "%"
		q = q.Where("hostname LIKE ? OR bmc_ip LIKE ? OR sn LIKE ?", k, k, k)
	}
	var list []UnassignedServer
	if err := q.Order("id ASC").Limit(limit).Scan(&list).Error; err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].UHeight <= 0 {
			list[i].UHeight = 1
		}
	}
	return list, nil
}

// RackDetailWith 获取机柜详情（含服务器列表）
func (s *Service) RackDetailWith(id uint64) (*RackDetail, error) {
	r, err := s.GetRack(id)
	if err != nil {
		return nil, err
	}
	var servers []ServerInRack
	if err := s.db.Model(&model.Server{}).
		Select("id, hostname, bmc_ip, brand, model, u_position, u_start, u_height, health, conn_status").
		Where("rack_id = ?", id).
		Order("u_start ASC").Find(&servers).Error; err != nil {
		return nil, err
	}
	return &RackDetail{Rack: r, Servers: servers}, nil
}

// Topology 整个拓扑（DC -> Room -> Rack[+server stats]）
type Topology struct {
	DataCenters []DCNode `json:"datacenters"`
}

type DCNode struct {
	ID     uint64     `json:"id"`
	Name   string     `json:"name"`
	Region string     `json:"region"`
	Rooms  []RoomNode `json:"rooms"`
}

type RoomNode struct {
	ID    uint64     `json:"id"`
	Name  string     `json:"name"`
	Racks []RackNode `json:"racks"`
}

type RackNode struct {
	ID          uint64 `json:"id"`
	Name        string `json:"name"`
	UnitCount   int    `json:"unit_count"`
	RowIdx      int    `json:"row_idx"`
	ColIdx      int    `json:"col_idx"`
	ServerCount int64  `json:"server_count"`
	HealthCount struct {
		OK       int64 `json:"ok"`
		Warning  int64 `json:"warning"`
		Critical int64 `json:"critical"`
		Unknown  int64 `json:"unknown"`
	} `json:"health"`
}

// ============ 拓扑导出/导入 ============

// TopologyExport 拓扑导出结构
type TopologyExport struct {
	Datacenters []DCExport `json:"datacenters"`
}

type DCExport struct {
	Name   string       `json:"name"`
	Code   string       `json:"code,omitempty"`
	Region string       `json:"region,omitempty"`
	Remark string       `json:"remark,omitempty"`
	Rooms  []RoomExport `json:"rooms"`
}

type RoomExport struct {
	Name   string       `json:"name"`
	Code   string       `json:"code,omitempty"`
	Remark string       `json:"remark,omitempty"`
	Racks  []RackExport `json:"racks"`
}

type RackExport struct {
	Name      string             `json:"name"`
	Code      string             `json:"code,omitempty"`
	UnitCount int                `json:"unit_count"`
	RowIdx    int                `json:"row_idx"`
	ColIdx    int                `json:"col_idx"`
	Remark    string             `json:"remark,omitempty"`
	Servers   []ServerInRackExp  `json:"servers,omitempty"`
}

type ServerInRackExp struct {
	BMCIP    string `json:"bmc_ip"`
	Hostname string `json:"hostname,omitempty"`
	UStart   int    `json:"u_start"`
	UHeight  int    `json:"u_height"`
}

func (s *Service) ExportTopology() (*TopologyExport, error) {
	dcs := []*model.DataCenter{}
	rooms := []*model.Room{}
	racks := []*model.Rack{}
	if err := s.db.Order("id ASC").Find(&dcs).Error; err != nil {
		return nil, err
	}
	if err := s.db.Order("id ASC").Find(&rooms).Error; err != nil {
		return nil, err
	}
	if err := s.db.Order("row_idx ASC, col_idx ASC, id ASC").Find(&racks).Error; err != nil {
		return nil, err
	}
	// 服务器
	type srv struct {
		RackID   uint64
		BMCIP    string
		Hostname string
		UStart   int
		UHeight  int
	}
	var srvs []srv
	if err := s.db.Model(&model.Server{}).
		Select("rack_id, bmc_ip, hostname, u_start, u_height").
		Where("rack_id > 0").Scan(&srvs).Error; err != nil {
		return nil, err
	}
	srvByRack := make(map[uint64][]ServerInRackExp, len(racks))
	for _, x := range srvs {
		srvByRack[x.RackID] = append(srvByRack[x.RackID], ServerInRackExp{
			BMCIP: x.BMCIP, Hostname: x.Hostname,
			UStart: x.UStart, UHeight: x.UHeight,
		})
	}
	// 组装
	roomByDC := make(map[uint64][]RoomExport, len(dcs))
	rackByRoom := make(map[uint64][]RackExport, len(rooms))
	for _, rk := range racks {
		rackByRoom[rk.RoomID] = append(rackByRoom[rk.RoomID], RackExport{
			Name: rk.Name, Code: rk.Code, UnitCount: rk.UnitCount,
			RowIdx: rk.RowIdx, ColIdx: rk.ColIdx, Remark: rk.Remark,
			Servers: srvByRack[rk.ID],
		})
	}
	for _, room := range rooms {
		roomByDC[room.DCID] = append(roomByDC[room.DCID], RoomExport{
			Name: room.Name, Code: room.Code, Remark: room.Remark,
			Racks: rackByRoom[room.ID],
		})
	}
	out := &TopologyExport{}
	for _, dc := range dcs {
		out.Datacenters = append(out.Datacenters, DCExport{
			Name: dc.Name, Code: dc.Code, Region: dc.Region, Remark: dc.Remark,
			Rooms: roomByDC[dc.ID],
		})
	}
	return out, nil
}

// ImportTopologyResult 导入结果
type ImportTopologyResult struct {
	DCCreated    int `json:"dc_created"`
	RoomCreated  int `json:"room_created"`
	RackCreated  int `json:"rack_created"`
	ServerBound  int `json:"server_bound"`
	ServerMissed int `json:"server_missed"`
}

// ImportTopology 导入拓扑：DC/Room/Rack 名称唯一时复用；服务器按 bmc_ip 绑定
func (s *Service) ImportTopology(in *TopologyExport) (*ImportTopologyResult, error) {
	res := &ImportTopologyResult{}
	for _, dc := range in.Datacenters {
		var d model.DataCenter
		err := s.db.Where("name = ?", dc.Name).First(&d).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			d = model.DataCenter{Name: dc.Name, Code: dc.Code, Region: dc.Region, Remark: dc.Remark}
			if err := s.db.Create(&d).Error; err != nil {
				return nil, fmt.Errorf("创建数据中心 %s 失败: %w", dc.Name, err)
			}
			res.DCCreated++
		} else if err != nil {
			return nil, err
		}
		for _, room := range dc.Rooms {
			var r model.Room
			err := s.db.Where("dc_id = ? AND name = ?", d.ID, room.Name).First(&r).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				r = model.Room{DCID: d.ID, Name: room.Name, Code: room.Code, Remark: room.Remark}
				if err := s.db.Create(&r).Error; err != nil {
					return nil, fmt.Errorf("创建机房 %s 失败: %w", room.Name, err)
				}
				res.RoomCreated++
			} else if err != nil {
				return nil, err
			}
			for _, rk := range room.Racks {
				var rack model.Rack
				err := s.db.Where("room_id = ? AND name = ?", r.ID, rk.Name).First(&rack).Error
				if errors.Is(err, gorm.ErrRecordNotFound) {
					uc := rk.UnitCount
					if uc <= 0 {
						uc = 42
					}
					rack = model.Rack{
						RoomID: r.ID, Name: rk.Name, Code: rk.Code,
						UnitCount: uc, RowIdx: rk.RowIdx, ColIdx: rk.ColIdx,
						Remark: rk.Remark,
					}
					if err := s.db.Create(&rack).Error; err != nil {
						return nil, err
					}
					res.RackCreated++
				} else if err != nil {
					return nil, err
				}
				// 服务器绑定
				for _, srv := range rk.Servers {
					if srv.BMCIP == "" {
						continue
					}
					q := s.db.Model(&model.Server{}).Where("bmc_ip = ?", srv.BMCIP)
					var cnt int64
					if err := q.Count(&cnt).Error; err != nil {
						return nil, err
					}
					if cnt == 0 {
						res.ServerMissed++
						continue
					}
					h := srv.UHeight
					if h <= 0 {
						h = 1
					}
					if err := q.Updates(map[string]interface{}{
						"rack_id":  rack.ID,
						"u_start":  srv.UStart,
						"u_height": h,
					}).Error; err != nil {
						return nil, err
					}
					res.ServerBound++
				}
			}
		}
	}
	return res, nil
}

func (s *Service) Topology() (*Topology, error) {
	var dcs []*model.DataCenter
	if err := s.db.Order("id ASC").Find(&dcs).Error; err != nil {
		return nil, err
	}
	var rooms []*model.Room
	if err := s.db.Order("id ASC").Find(&rooms).Error; err != nil {
		return nil, err
	}
	var racks []*model.Rack
	if err := s.db.Order("row_idx ASC, col_idx ASC, id ASC").Find(&racks).Error; err != nil {
		return nil, err
	}

	// 统计每个机柜的服务器数量与健康分布
	type srvStat struct {
		RackID   uint64
		Health   string
		ConnStatus string
		Cnt      int64
	}
	var stats []srvStat
	s.db.Raw(`SELECT rack_id, health, conn_status, COUNT(*) as cnt
		FROM servers WHERE rack_id > 0 AND deleted_at IS NULL
		GROUP BY rack_id, health, conn_status`).Scan(&stats)

	rackNodes := make(map[uint64]*RackNode, len(racks))
	for _, r := range racks {
		node := &RackNode{
			ID:        r.ID,
			Name:      r.Name,
			UnitCount: r.UnitCount,
			RowIdx:    r.RowIdx,
			ColIdx:    r.ColIdx,
		}
		rackNodes[r.ID] = node
	}
	for _, st := range stats {
		node, ok := rackNodes[st.RackID]
		if !ok {
			continue
		}
		node.ServerCount += st.Cnt
		switch st.Health {
		case model.HealthOK:
			node.HealthCount.OK += st.Cnt
		case model.HealthWarning:
			node.HealthCount.Warning += st.Cnt
		case model.HealthCritical:
			node.HealthCount.Critical += st.Cnt
		default:
			node.HealthCount.Unknown += st.Cnt
		}
	}

	// 拼装 Room -> Racks
	roomNodes := make(map[uint64]*RoomNode, len(rooms))
	for _, r := range rooms {
		roomNodes[r.ID] = &RoomNode{ID: r.ID, Name: r.Name}
	}
	for _, r := range racks {
		room, ok := roomNodes[r.RoomID]
		node, ok2 := rackNodes[r.ID]
		if !ok || !ok2 {
			continue
		}
		room.Racks = append(room.Racks, *node)
	}

	// 拼装 DC -> Rooms
	topo := &Topology{DataCenters: make([]DCNode, 0, len(dcs))}
	dcMap := make(map[uint64]*DCNode, len(dcs))
	for _, d := range dcs {
		dn := DCNode{ID: d.ID, Name: d.Name, Region: d.Region}
		topo.DataCenters = append(topo.DataCenters, dn)
		dcMap[d.ID] = &topo.DataCenters[len(topo.DataCenters)-1]
	}
	for _, r := range rooms {
		dc, ok := dcMap[r.DCID]
		room, ok2 := roomNodes[r.ID]
		if !ok || !ok2 {
			continue
		}
		dc.Rooms = append(dc.Rooms, *room)
	}
	return topo, nil
}
