package report

import (
	"bytes"

	"github.com/idrac/idrac-admin/internal/model"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Service { return &Service{db: db} }

// ExportServers 导出全部服务器为 xlsx（UTF-8 表头，与下方数据列顺序一致）
func (s *Service) ExportServers() ([]byte, error) {
	var rows []*model.Server
	if err := s.db.Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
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
		"ID", "主机名", "BMC IP", "BMC 端口", "管理协议", "品牌", "型号", "序列号",
		"连通状态", "健康状态", "维保厂商", "维保等级", "保修开始", "保修结束",
		"数据中心", "机房", "机柜", "起始 U", "设备 U 高", "U 位文本",
		"标签", "最近连通检测", "最近采集时间", "备注",
	}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
	}
	style, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"#E8F4FE"}},
	})
	endCol, _ := excelize.CoordinatesToCellName(len(headers), 1)
	_ = f.SetCellStyle(sheet, "A1", endCol, style)

	for r, srv := range rows {
		row := []interface{}{
			srv.ID, srv.Hostname, srv.BMCIP, srv.BMCPort, srv.BMCProtocol,
			srv.Brand, srv.Model, srv.SN,
			srv.ConnStatus, srv.Health, srv.Vendor, srv.WarrantyLevel,
			fmtDate(srv.WarrantyStart), fmtDate(srv.WarrantyEnd),
			srv.Datacenter, srv.Room, srv.Rack,
			srv.UStart, srv.UHeight, srv.UPosition,
			srv.Tags, fmtTime(srv.ConnCheckedAt), fmtTime(srv.LastCollectAt),
			srv.Remark,
		}
		for c, v := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+2)
			_ = f.SetCellValue(sheet, cell, v)
		}
	}
	for i := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		_ = f.SetColWidth(sheet, col, col, 14)
	}
	buf := bytes.NewBuffer(nil)
	if err := f.Write(buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ExportAlerts 按条件导出告警列表
func (s *Service) ExportAlerts(status string, severity string) ([]byte, error) {
	q := s.db.Model(&model.Alert{}).Order("last_at DESC")
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if severity != "" {
		q = q.Where("severity = ?", severity)
	}
	var rows []*model.Alert
	if err := q.Limit(50000).Find(&rows).Error; err != nil {
		return nil, err
	}
	f := excelize.NewFile()
	defer f.Close()
	sheet := "alerts"
	idx, err := f.NewSheet(sheet)
	if err != nil {
		return nil, err
	}
	f.SetActiveSheet(idx)
	_ = f.DeleteSheet("Sheet1")
	headers := []string{
		"ID", "级别", "状态", "来源", "主机名", "BMC IP",
		"标题", "内容", "首次时间", "最近时间", "次数",
		"确认人", "确认时间", "恢复时间", "指纹",
	}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
	}
	style, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"#FDE2E2"}},
	})
	endCol, _ := excelize.CoordinatesToCellName(len(headers), 1)
	_ = f.SetCellStyle(sheet, "A1", endCol, style)

	for r, a := range rows {
		row := []interface{}{
			a.ID, a.Severity, a.Status, a.Source, a.Hostname, a.BMCIP,
			a.Title, a.Message, fmtTime(&a.FirstAt), fmtTime(&a.LastAt),
			a.Count, a.AckBy, fmtTime(a.AckAt), fmtTime(a.ResolvedAt), a.Fingerprint,
		}
		for c, v := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+2)
			_ = f.SetCellValue(sheet, cell, v)
		}
	}
	for i := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		_ = f.SetColWidth(sheet, col, col, 18)
	}
	buf := bytes.NewBuffer(nil)
	if err := f.Write(buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
