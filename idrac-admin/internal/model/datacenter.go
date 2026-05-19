package model

import "time"

// DataCenter 数据中心
type DataCenter struct {
	BaseModel
	TenantID uint64 `gorm:"index;default:0" json:"tenant_id"`
	Name     string `gorm:"size:64;not null;index" json:"name"`
	Code     string `gorm:"size:32;index" json:"code"`
	Region   string `gorm:"size:64" json:"region"`
	Remark   string `gorm:"size:256" json:"remark"`
}

func (DataCenter) TableName() string { return "datacenters" }

// Room 机房
type Room struct {
	BaseModel
	DCID   uint64 `gorm:"index;not null" json:"dc_id"`
	Name   string `gorm:"size:64;not null;index" json:"name"`
	Code   string `gorm:"size:32" json:"code"`
	Remark string `gorm:"size:256" json:"remark"`
}

func (Room) TableName() string { return "rooms" }

// Rack 机柜
type Rack struct {
	BaseModel
	RoomID uint64 `gorm:"index;not null" json:"room_id"`
	Name   string `gorm:"size:64;not null;index" json:"name"`
	Code   string `gorm:"size:32" json:"code"`
	// 总 U 数，默认 42U
	UnitCount int `gorm:"not null;default:42" json:"unit_count"`
	// 在 3D 视图中机柜的行列位置（行为 row，列为 col）
	RowIdx int `gorm:"default:0" json:"row_idx"`
	ColIdx int `gorm:"default:0" json:"col_idx"`
	// 机柜门朝向（绕 Y 轴），单位度，仅支持 0/90/180/270
	Rotation int `gorm:"default:0" json:"rotation"`
	Remark string `gorm:"size:256" json:"remark"`
}

func (Rack) TableName() string { return "racks" }

// MaintRecord 维保记录（一个服务器可关联多次维保合同）
type MaintRecord struct {
	BaseModel
	ServerID    uint64     `gorm:"index;not null" json:"server_id"`
	Vendor      string     `gorm:"size:128" json:"vendor"`
	Level       string     `gorm:"size:32" json:"level"`
	Contract    string     `gorm:"size:64" json:"contract"`
	StartAt     *time.Time `json:"start_at"`
	EndAt       *time.Time `json:"end_at"`
	Cost        float64    `json:"cost"`
	Attachments string     `gorm:"size:512" json:"attachments"`
	Remark      string     `gorm:"size:512" json:"remark"`
}

func (MaintRecord) TableName() string { return "maint_records" }

// RoomDecoration 机房装饰物：柱子 / 空调 / PDU / 墙体 / 门 / 文字标签
// 位置和尺寸都按"机柜网格"为单位，与 Rack.RowIdx/ColIdx 共用同一套坐标系
type RoomDecoration struct {
	BaseModel
	RoomID uint64 `gorm:"index;not null" json:"room_id"`
	// 类型：pillar/ac/pdu/wall/door/label
	Kind string `gorm:"size:16;not null;index" json:"kind"`
	// 显示文字（label 必填；其他类型可选，作为附注）
	Label string `gorm:"size:64" json:"label"`
	// 起点位置（左上角占据的格子）
	RowIdx int `gorm:"default:0" json:"row_idx"`
	ColIdx int `gorm:"default:0" json:"col_idx"`
	// 占据格子数（宽 = 横向格子数，高 = 纵向格子数）
	Width  int `gorm:"default:1" json:"width"`
	Height int `gorm:"default:1" json:"height"`
	// 装饰物的朝向 / 旋转，仅个别类型（如 door）使用，单位度
	Rotation int `gorm:"default:0" json:"rotation"`
	// 可选的自定义颜色，留空时按 kind 取默认色
	Color  string `gorm:"size:16" json:"color"`
	Remark string `gorm:"size:256" json:"remark"`
}

func (RoomDecoration) TableName() string { return "room_decorations" }
