package model

import "time"

// BMC 协议
const (
	ProtocolRedfish = "redfish"
	ProtocolIPMI    = "ipmi"
	ProtocolAuto    = "auto"
)

// 连通性状态
const (
	ConnStatusUnknown = "unknown"
	ConnStatusOK      = "ok"
	ConnStatusFail    = "fail"
	ConnStatusTesting = "testing"
)

// 健康状态
const (
	HealthOK       = "ok"
	HealthWarning  = "warning"
	HealthCritical = "critical"
	HealthUnknown  = "unknown"
)

// Server 服务器（带外管理口纳管对象）
type Server struct {
	BaseModel
	TenantID    uint64 `gorm:"index;default:0" json:"tenant_id"`
	Stage       string `gorm:"size:16;index;default:'online'" json:"stage"`
	Hostname    string `gorm:"size:128;index" json:"hostname"`
	SN          string `gorm:"size:64;index" json:"sn"`
	AssetTag    string `gorm:"size:64" json:"asset_tag"`
	Brand       string `gorm:"size:32;index" json:"brand"`
	Model       string `gorm:"size:64" json:"model"`

	BMCIP            string `gorm:"size:64;uniqueIndex;not null" json:"bmc_ip"`
	BMCPort          int    `gorm:"not null;default:443" json:"bmc_port"`
	BMCProtocol      string `gorm:"size:16;not null;default:'auto'" json:"bmc_protocol"`
	BMCUsername      string `gorm:"size:64;not null" json:"bmc_username"`
	BMCPasswordEnc   string `gorm:"size:512;not null" json:"-"`

	Datacenter string `gorm:"size:64" json:"datacenter"`
	Room       string `gorm:"size:64" json:"room"`
	Rack       string `gorm:"size:64" json:"rack"`
	UPosition  string `gorm:"size:16" json:"u_position"`

	// 结构化位置（用于机柜 3D 视图与精确定位）
	RackID  uint64 `gorm:"index" json:"rack_id"`
	UStart  int    `gorm:"default:0" json:"u_start"`  // 起始 U 编号（1 ~ rack.UnitCount）
	UHeight int    `gorm:"default:1" json:"u_height"` // 占用 U 数

	WarrantyStart *time.Time `json:"warranty_start"`
	WarrantyEnd   *time.Time `json:"warranty_end"`
	WarrantyLevel string     `gorm:"size:32" json:"warranty_level"`
	Vendor        string     `gorm:"size:128" json:"vendor"`

	GroupID uint64 `gorm:"index" json:"group_id"`
	Tags    string `gorm:"size:512" json:"tags"`

	ConnStatus     string     `gorm:"size:16;default:'unknown';index" json:"conn_status"`
	ConnError      string     `gorm:"size:1024" json:"conn_error"`
	ConnCheckedAt  *time.Time `json:"conn_checked_at"`
	Health         string     `gorm:"size:16;default:'unknown';index" json:"health"`
	LastCollectAt  *time.Time `json:"last_collect_at"`

	// 从 Redfish 采集到的整机信息
	UUID         string `gorm:"size:64" json:"uuid"`
	BIOSVersion  string `gorm:"size:64" json:"bios_version"`
	BMCVersion   string `gorm:"size:64" json:"bmc_version"`
	PowerState   string `gorm:"size:16" json:"power_state"`

	Remark string `gorm:"size:512" json:"remark"`
}

func (Server) TableName() string { return "servers" }
