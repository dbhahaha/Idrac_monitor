package server

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/idrac/idrac-admin/internal/model"
	"github.com/idrac/idrac-admin/internal/pkg/crypto"
	"github.com/idrac/idrac-admin/internal/pkg/logger"
	"github.com/xuri/excelize/v2"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Service struct {
	db     *gorm.DB
	cipher *crypto.Cipher
}

func New(db *gorm.DB, cipher *crypto.Cipher) *Service {
	return &Service{db: db, cipher: cipher}
}

// CreateInput 创建参数
type CreateInput struct {
	TenantID    uint64
	Hostname    string
	BMCIP       string
	BMCPort     int
	BMCProtocol string
	Username    string
	Password    string
	Brand       string
	Model       string
	Datacenter  string
	Room        string
	Rack        string
	UPosition   string
	Tags        string
	Remark      string
	RackID      uint64
	UStart      int
	UHeight     int
}

// Create 创建服务器
func (s *Service) Create(in *CreateInput) (*model.Server, error) {
	t0 := time.Now()
	trace := func(phase string, fields ...zap.Field) {
		f := append([]zap.Field{
			zap.String("phase", phase),
			zap.String("bmc_ip", in.BMCIP),
			zap.Uint64("tenant_id", in.TenantID),
			zap.Int64("elapsed_ms", time.Since(t0).Milliseconds()),
		}, fields...)
		logger.L.Info("create_server_db", f...)
	}

	if in.BMCIP == "" {
		return nil, errors.New("BMC IP 不能为空")
	}
	if in.Username == "" || in.Password == "" {
		return nil, errors.New("BMC 账号密码不能为空")
	}
	if in.BMCProtocol == "" {
		in.BMCProtocol = model.ProtocolAuto
	}
	if in.BMCPort == 0 {
		if in.BMCProtocol == model.ProtocolIPMI {
			in.BMCPort = 623
		} else {
			in.BMCPort = 443
		}
	}
	trace("dup_check_start")
	var cnt int64
	if err := s.db.Model(&model.Server{}).Where("bmc_ip = ?", in.BMCIP).Count(&cnt).Error; err != nil {
		logger.L.Error("create_server_db", zap.String("phase", "dup_check_error"), zap.String("bmc_ip", in.BMCIP), zap.Error(err))
		return nil, err
	}
	trace("dup_check_done", zap.Int64("existing", cnt))
	if cnt > 0 {
		return nil, fmt.Errorf("BMC IP %s 已存在", in.BMCIP)
	}
	trace("encrypt_start")
	encPwd, err := s.cipher.Encrypt(in.Password)
	if err != nil {
		logger.L.Error("create_server_db", zap.String("phase", "encrypt_error"), zap.String("bmc_ip", in.BMCIP), zap.Error(err))
		return nil, err
	}
	trace("encrypt_done")
	srv := &model.Server{
		TenantID:       in.TenantID,
		Hostname:       in.Hostname,
		BMCIP:          in.BMCIP,
		BMCPort:        in.BMCPort,
		BMCProtocol:    in.BMCProtocol,
		BMCUsername:    in.Username,
		BMCPasswordEnc: encPwd,
		Brand:          in.Brand,
		Model:          in.Model,
		Datacenter:     in.Datacenter,
		Room:           in.Room,
		Rack:           in.Rack,
		UPosition:      in.UPosition,
		Tags:           in.Tags,
		Remark:         in.Remark,
		RackID:         in.RackID,
		UStart:         in.UStart,
		UHeight:        in.UHeight,
		ConnStatus:     model.ConnStatusUnknown,
		Health:         model.HealthUnknown,
	}
	if srv.UHeight == 0 {
		srv.UHeight = 1
	}
	trace("insert_start", zap.Uint64("rack_id", in.RackID))
	if err := s.db.Create(srv).Error; err != nil {
		logger.L.Error("create_server_db", zap.String("phase", "insert_error"), zap.String("bmc_ip", in.BMCIP), zap.Uint64("rack_id", in.RackID), zap.Error(err))
		return nil, err
	}
	trace("insert_done", zap.Uint64("id", srv.ID))
	return srv, nil
}

// UpdateInput 更新参数
type UpdateInput struct {
	Hostname    string
	BMCPort     int
	BMCProtocol string
	Username    string
	Password    string
	Brand       string
	Model       string
	Datacenter  string
	Room        string
	Rack        string
	UPosition   string
	Tags        string
	Remark      string
	RackID      uint64
	UStart      int
	UHeight     int
}

// Update 更新（不可更新 BMC IP）
func (s *Service) Update(id uint64, in *UpdateInput) error {
	fields := map[string]interface{}{}
	if in.Hostname != "" {
		fields["hostname"] = in.Hostname
	}
	if in.BMCPort > 0 {
		fields["bmc_port"] = in.BMCPort
	}
	if in.BMCProtocol != "" {
		fields["bmc_protocol"] = in.BMCProtocol
	}
	if in.Username != "" {
		fields["bmc_username"] = in.Username
	}
	if in.Password != "" {
		enc, err := s.cipher.Encrypt(in.Password)
		if err != nil {
			return err
		}
		fields["bmc_password_enc"] = enc
	}
	if in.Brand != "" {
		fields["brand"] = in.Brand
	}
	if in.Model != "" {
		fields["model"] = in.Model
	}
	fields["datacenter"] = in.Datacenter
	fields["room"] = in.Room
	fields["rack"] = in.Rack
	fields["u_position"] = in.UPosition
	fields["tags"] = in.Tags
	fields["remark"] = in.Remark
	fields["rack_id"] = in.RackID
	if in.UStart > 0 {
		fields["u_start"] = in.UStart
	}
	if in.UHeight > 0 {
		fields["u_height"] = in.UHeight
	}
	return s.db.Model(&model.Server{}).Where("id = ?", id).Updates(fields).Error
}

// ListAll 取全部启用服务器（用于巡检调度）
func (s *Service) ListAll() ([]*model.Server, error) {
	var list []*model.Server
	err := s.db.Order("id ASC").Find(&list).Error
	return list, err
}

// GetByID 获取
func (s *Service) GetByID(id uint64) (*model.Server, error) {
	var srv model.Server
	if err := s.db.First(&srv, id).Error; err != nil {
		return nil, err
	}
	return &srv, nil
}

// GetByIP 按 BMC IP 查找
func (s *Service) GetByIP(ip string) (*model.Server, error) {
	var srv model.Server
	if err := s.db.Where("bmc_ip = ?", ip).First(&srv).Error; err != nil {
		return nil, err
	}
	return &srv, nil
}

// Delete 删除
func (s *Service) Delete(id uint64) error {
	return s.db.Delete(&model.Server{}, id).Error
}

// applyTenantScope 应用租户过滤；super_admin / auditor 在 tenant_id=0 时返回全部
func applyTenantScope(q *gorm.DB, role string, tenantID uint64) *gorm.DB {
	if (role == model.RoleSuperAdmin || role == model.RoleAuditor) && tenantID == 0 {
		return q
	}
	return q.Where("tenant_id = ?", tenantID)
}

// ListParams 列表参数
type ListParams struct {
	Page       int
	Size       int
	Keyword    string
	Role       string // 当前用户角色（用于租户范围）
	TenantID   uint64 // 当前用户租户上下文
	Brand      string
	Health     string
	ConnStatus string
}

// List 列表
func (s *Service) List(p *ListParams) ([]*model.Server, int64, error) {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Size <= 0 || p.Size > 200 {
		p.Size = 20
	}
	q := s.db.Model(&model.Server{})
	q = applyTenantScope(q, p.Role, p.TenantID)
	if p.Keyword != "" {
		like := "%" + p.Keyword + "%"
		q = q.Where("hostname LIKE ? OR sn LIKE ? OR bmc_ip LIKE ? OR asset_tag LIKE ?", like, like, like, like)
	}
	if p.Brand != "" {
		q = q.Where("brand = ?", p.Brand)
	}
	if p.Health != "" {
		q = q.Where("health = ?", p.Health)
	}
	if p.ConnStatus != "" {
		q = q.Where("conn_status = ?", p.ConnStatus)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []*model.Server
	if err := q.Order("id DESC").
		Limit(p.Size).Offset((p.Page - 1) * p.Size).
		Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// DecryptPassword 解密 BMC 密码
func (s *Service) DecryptPassword(srv *model.Server) (string, error) {
	if srv.BMCPasswordEnc == "" {
		return "", errors.New("BMC 密码为空")
	}
	return s.cipher.Decrypt(srv.BMCPasswordEnc)
}

// maxConnErrorLen 与 model.Server.ConnError 的 gorm size 一致，写入前截断避免 MySQL 1406。
const maxConnErrorLen = 1024

func truncateConnError(msg string) string {
	if msg == "" {
		return ""
	}
	runes := []rune(msg)
	if len(runes) <= maxConnErrorLen {
		return msg
	}
	const suffix = "…"
	return string(runes[:maxConnErrorLen-len([]rune(suffix))]) + suffix
}

// UpdateConnStatus 更新连通性结果
func (s *Service) UpdateConnStatus(id uint64, status, errMsg, protocol string, sysHealth string) error {
	now := time.Now()
	fields := map[string]interface{}{
		"conn_status":     status,
		"conn_error":      truncateConnError(errMsg),
		"conn_checked_at": &now,
	}
	if protocol != "" {
		fields["bmc_protocol"] = protocol
	}
	if sysHealth != "" {
		fields["health"] = sysHealth
	}
	return s.db.Model(&model.Server{}).Where("id = ?", id).Updates(fields).Error
}

// UpdateBasicInfo 采集到的基础信息回写
func (s *Service) UpdateBasicInfo(id uint64, fields map[string]interface{}) error {
	now := time.Now()
	fields["last_collect_at"] = &now
	return s.db.Model(&model.Server{}).Where("id = ?", id).Updates(fields).Error
}

// Stats 仪表盘统计
type Stats struct {
	Total    int64 `json:"total"`
	Online   int64 `json:"online"`
	Offline  int64 `json:"offline"`
	Warning  int64 `json:"warning"`
	Critical int64 `json:"critical"`
}

func (s *Service) Stats() (*Stats, error) {
	return s.StatsWithTenant("", 0)
}

// StatsWithTenant 在租户范围内统计
func (s *Service) StatsWithTenant(role string, tenantID uint64) (*Stats, error) {
	st := &Stats{}
	base := func() *gorm.DB { return applyTenantScope(s.db.Model(&model.Server{}), role, tenantID) }
	if err := base().Count(&st.Total).Error; err != nil {
		return nil, err
	}
	if err := base().Where("conn_status = ?", model.ConnStatusOK).Count(&st.Online).Error; err != nil {
		return nil, err
	}
	if err := base().Where("conn_status = ?", model.ConnStatusFail).Count(&st.Offline).Error; err != nil {
		return nil, err
	}
	if err := base().Where("health = ?", model.HealthWarning).Count(&st.Warning).Error; err != nil {
		return nil, err
	}
	if err := base().Where("health = ?", model.HealthCritical).Count(&st.Critical).Error; err != nil {
		return nil, err
	}
	return st, nil
}

// ImportRow Excel 导入的一行
type ImportRow struct {
	Row      int    `json:"row"`
	Hostname string `json:"hostname"`
	BMCIP    string `json:"bmc_ip"`
	BMCPort  int    `json:"bmc_port"`
	Protocol string `json:"protocol"`
	Username string `json:"username"`
	Password string `json:"password"`
	Brand    string `json:"brand"`
	Model    string `json:"model"`
	Remark   string `json:"remark"`

	Datacenter string `json:"datacenter"`
	Room       string `json:"room"`
	Rack       string `json:"rack"`
	UPosition  string `json:"u_position"`
	UStart     int    `json:"u_start"`
	UHeight    int    `json:"u_height"`
	Tags       string `json:"tags"`

	Error string `json:"error"`
}

// ImportResult 导入结果
type ImportResult struct {
	Total      int          `json:"total"`
	Success    int          `json:"success"`
	Failed     int          `json:"failed"`
	CreatedIDs []uint64     `json:"created_ids"`
	Failures   []*ImportRow `json:"failures"`
}

// ExportTemplate 生成 Excel 导入模板（含表头与示例行）
func (s *Service) ExportTemplate() ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	sheet := "servers"
	idx, err := f.NewSheet(sheet)
	if err != nil {
		return nil, err
	}
	f.SetActiveSheet(idx)
	_ = f.DeleteSheet("Sheet1")

	headers := []string{
		"hostname", "bmc_ip", "bmc_port", "protocol",
		"username", "password", "brand", "model",
		"datacenter", "room", "rack", "u_start", "u_height",
		"u_position", "tags", "remark",
	}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
	}
	// 示例两行
	examples := [][]interface{}{
		{
			"web-01", "10.0.0.10", 443, "auto",
			"admin", "P@ssw0rd", "Dell", "R740",
			"上海联通", "A机房", "A-01", 5, 1,
			"U5", "prod,web", "线上 web 节点",
		},
		{
			"db-01", "10.0.0.11", 443, "redfish",
			"admin", "P@ssw0rd", "HPE", "DL380 Gen10",
			"上海联通", "A机房", "A-01", 10, 2,
			"U10-U11", "prod,db", "MySQL 主库",
		},
	}
	for r, row := range examples {
		for c, v := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+2)
			_ = f.SetCellValue(sheet, cell, v)
		}
	}

	// 表头加粗
	style, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"#E8F4FE"}},
	})
	endCol, _ := excelize.CoordinatesToCellName(len(headers), 1)
	_ = f.SetCellStyle(sheet, "A1", endCol, style)

	// 列宽
	for i := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		_ = f.SetColWidth(sheet, col, col, 16)
	}

	buf := bytes.NewBuffer(nil)
	if err := f.Write(buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ImportExcel 解析 Excel 并批量导入
//
// 表头（不区分大小写、中英文兼容；以下为推荐英文表头）：
//   hostname | bmc_ip | bmc_port | protocol | username | password
//   brand | model | datacenter | room | rack | u_start | u_height
//   u_position | tags | remark
//
// 数据中心 / 机房 / 机柜：如果填写了名称且数据库中没有，会自动创建。
func (s *Service) ImportExcel(data []byte) (*ImportResult, error) {
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("解析 Excel 失败: %w", err)
	}
	defer f.Close()
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, errors.New("Excel 中没有工作表")
	}
	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, err
	}
	if len(rows) <= 1 {
		return nil, errors.New("Excel 为空或仅有表头")
	}
	header := normalizeHeader(rows[0])
	idx := func(keys ...string) int {
		for _, key := range keys {
			for i, h := range header {
				if h == key {
					return i
				}
			}
		}
		return -1
	}
	get := func(row []string, i int) string {
		if i < 0 || i >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[i])
	}

	// 缓存名称→ID
	dcCache := map[string]uint64{}
	roomCache := map[string]uint64{} // key: dcID|name
	rackCache := map[string]uint64{} // key: roomID|name

	colHostname := idx("hostname", "主机名")
	colIP := idx("bmc_ip", "ip", "bmc")
	colPort := idx("bmc_port", "port", "端口")
	colProto := idx("protocol", "bmc_protocol", "协议")
	colUser := idx("username", "user", "账号")
	colPwd := idx("password", "passwd", "密码")
	colBrand := idx("brand", "品牌")
	colModel := idx("model", "型号")
	colRemark := idx("remark", "备注")
	colDC := idx("datacenter", "dc", "数据中心")
	colRoom := idx("room", "机房")
	colRack := idx("rack", "机柜")
	colUStart := idx("u_start", "u位起始", "u起始")
	colUHeight := idx("u_height", "u高度", "占u")
	colUPos := idx("u_position", "u位", "u")
	colTags := idx("tags", "标签")

	result := &ImportResult{}
	for i, row := range rows[1:] {
		r := &ImportRow{
			Row:        i + 2,
			Hostname:   get(row, colHostname),
			BMCIP:      get(row, colIP),
			Protocol:   get(row, colProto),
			Username:   get(row, colUser),
			Password:   get(row, colPwd),
			Brand:      get(row, colBrand),
			Model:      get(row, colModel),
			Remark:     get(row, colRemark),
			Datacenter: get(row, colDC),
			Room:       get(row, colRoom),
			Rack:       get(row, colRack),
			UPosition:  get(row, colUPos),
			Tags:       get(row, colTags),
		}
		if pStr := get(row, colPort); pStr != "" {
			r.BMCPort, _ = strconv.Atoi(pStr)
		}
		if v := get(row, colUStart); v != "" {
			r.UStart, _ = strconv.Atoi(v)
		}
		if v := get(row, colUHeight); v != "" {
			r.UHeight, _ = strconv.Atoi(v)
		}
		if r.UHeight <= 0 {
			r.UHeight = 1
		}

		// 跳过全空行
		if r.BMCIP == "" && r.Hostname == "" {
			continue
		}

		result.Total++

		// 自动建数据中心/机房/机柜（仅当三者都有有效名称时才建机柜并绑定）
		rackID, err := s.ensureLocation(r, dcCache, roomCache, rackCache)
		if err != nil {
			r.Error = err.Error()
			result.Failures = append(result.Failures, r)
			result.Failed++
			continue
		}

		srv, err := s.Create(&CreateInput{
			Hostname:    r.Hostname,
			BMCIP:       r.BMCIP,
			BMCPort:     r.BMCPort,
			BMCProtocol: r.Protocol,
			Username:    r.Username,
			Password:    r.Password,
			Brand:       r.Brand,
			Model:       r.Model,
			Datacenter:  r.Datacenter,
			Room:        r.Room,
			Rack:        r.Rack,
			UPosition:   r.UPosition,
			Tags:        r.Tags,
			Remark:      r.Remark,
			RackID:      rackID,
			UStart:      r.UStart,
			UHeight:     r.UHeight,
		})
		if err != nil {
			r.Error = err.Error()
			result.Failures = append(result.Failures, r)
			result.Failed++
			continue
		}
		result.Success++
		result.CreatedIDs = append(result.CreatedIDs, srv.ID)
	}
	return result, nil
}

// ensureLocation 自动建 DC / Room / Rack（若名称不空且不存在）
func (s *Service) ensureLocation(
	r *ImportRow,
	dcCache, roomCache, rackCache map[string]uint64,
) (uint64, error) {
	if r.Rack == "" {
		return 0, nil
	}

	var dcID uint64
	if r.Datacenter != "" {
		if v, ok := dcCache[r.Datacenter]; ok {
			dcID = v
		} else {
			var dc model.DataCenter
			err := s.db.Where("name = ?", r.Datacenter).First(&dc).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				dc = model.DataCenter{Name: r.Datacenter}
				if err := s.db.Create(&dc).Error; err != nil {
					return 0, fmt.Errorf("创建数据中心 %s 失败: %w", r.Datacenter, err)
				}
			} else if err != nil {
				return 0, err
			}
			dcID = dc.ID
			dcCache[r.Datacenter] = dcID
		}
	}

	var roomID uint64
	if r.Room != "" {
		key := fmt.Sprintf("%d|%s", dcID, r.Room)
		if v, ok := roomCache[key]; ok {
			roomID = v
		} else {
			var room model.Room
			q := s.db.Where("name = ?", r.Room)
			if dcID > 0 {
				q = q.Where("dc_id = ?", dcID)
			}
			err := q.First(&room).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				if dcID == 0 {
					return 0, fmt.Errorf("第 %d 行：填写了机房 %s 但未指定数据中心", r.Row, r.Room)
				}
				room = model.Room{DCID: dcID, Name: r.Room}
				if err := s.db.Create(&room).Error; err != nil {
					return 0, err
				}
			} else if err != nil {
				return 0, err
			}
			roomID = room.ID
			roomCache[key] = roomID
		}
	}

	key := fmt.Sprintf("%d|%s", roomID, r.Rack)
	if v, ok := rackCache[key]; ok {
		return v, nil
	}
	var rack model.Rack
	q := s.db.Where("name = ?", r.Rack)
	if roomID > 0 {
		q = q.Where("room_id = ?", roomID)
	}
	err := q.First(&rack).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if roomID == 0 {
			return 0, fmt.Errorf("第 %d 行：填写了机柜 %s 但未指定数据中心/机房", r.Row, r.Rack)
		}
		rack = model.Rack{
			RoomID:    roomID,
			Name:      r.Rack,
			UnitCount: 42,
		}
		if err := s.db.Create(&rack).Error; err != nil {
			return 0, err
		}
	} else if err != nil {
		return 0, err
	}
	rackCache[key] = rack.ID
	return rack.ID, nil
}

func normalizeHeader(row []string) []string {
	out := make([]string, len(row))
	for i, v := range row {
		out[i] = strings.ToLower(strings.TrimSpace(v))
	}
	return out
}
