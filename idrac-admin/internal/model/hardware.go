package model

import "time"

// HardwareSensor 当前传感器读数（每台机器多条，按 Name 唯一）
type HardwareSensor struct {
	BaseModel
	ServerID uint64    `gorm:"index;not null" json:"server_id"`
	Name     string    `gorm:"size:128;not null;index:idx_srv_sensor,priority:2" json:"name"`
	Type     string    `gorm:"size:32;index" json:"type"`
	Reading  float64   `json:"reading"`
	Unit     string    `gorm:"size:16" json:"unit"`
	Status   string    `gorm:"size:16" json:"status"`
	UpdateAt time.Time `gorm:"index" json:"update_at"`
}

func (HardwareSensor) TableName() string { return "hardware_sensors" }

// PowerSupply 当前电源信息
type PowerSupply struct {
	BaseModel
	ServerID     uint64  `gorm:"index;not null" json:"server_id"`
	Name         string  `gorm:"size:64;not null" json:"name"`
	Manufacturer string  `gorm:"size:64" json:"manufacturer"`
	Model        string  `gorm:"size:64" json:"model"`
	SerialNumber string  `gorm:"size:64" json:"serial_number"`
	Status       string  `gorm:"size:16" json:"status"`
	PowerWatts   float64 `json:"power_watts"`
}

func (PowerSupply) TableName() string { return "power_supplies" }

// MetricSample 时序指标（一期写 MySQL，未来切 TSDB）
type MetricSample struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	ServerID  uint64    `gorm:"index:idx_srv_metric,priority:1" json:"server_id"`
	Metric    string    `gorm:"size:64;index:idx_srv_metric,priority:2" json:"metric"`
	Value     float64   `json:"value"`
	Timestamp time.Time `gorm:"index:idx_srv_metric,priority:3" json:"timestamp"`
}

func (MetricSample) TableName() string { return "metric_samples" }

// EventLog 设备事件日志（来自 BMC SEL / Redfish Event）
type EventLog struct {
	BaseModel
	ServerID uint64    `gorm:"index" json:"server_id"`
	BMCIP    string    `gorm:"size:64;index" json:"bmc_ip"`
	EventID  string    `gorm:"size:128;index:idx_srv_event,priority:2" json:"event_id"`
	ServerIDIdx uint64 `gorm:"index:idx_srv_event,priority:1" json:"-"`
	Severity string    `gorm:"size:16;index" json:"severity"`
	Source   string    `gorm:"size:32" json:"source"`
	Message  string    `gorm:"size:1024" json:"message"`
	OccurAt  time.Time `gorm:"index" json:"occur_at"`
}

func (EventLog) TableName() string { return "event_logs" }

// Processor CPU 配置（一台机器多条，按 socket 唯一）
type Processor struct {
	BaseModel
	ServerID     uint64 `gorm:"index:idx_proc_srv,priority:1;not null" json:"server_id"`
	Socket       string `gorm:"size:32;index:idx_proc_srv,priority:2" json:"socket"`
	Model        string `gorm:"size:128" json:"model"`
	Manufacturer string `gorm:"size:64" json:"manufacturer"`
	Cores        int    `json:"cores"`
	Threads      int    `json:"threads"`
	MaxSpeedMHz  int    `json:"max_speed_mhz"`
	Status       string `gorm:"size:16" json:"status"`
}

func (Processor) TableName() string { return "server_processors" }

// MemoryModule 内存条配置（一台机器多条，按 slot 唯一）
type MemoryModule struct {
	BaseModel
	ServerID     uint64 `gorm:"index:idx_mem_srv,priority:1;not null" json:"server_id"`
	Slot         string `gorm:"size:64;index:idx_mem_srv,priority:2" json:"slot"`
	Manufacturer string `gorm:"size:64" json:"manufacturer"`
	PartNumber   string `gorm:"size:64" json:"part_number"`
	SerialNumber string `gorm:"size:64" json:"serial_number"`
	CapacityMiB  int    `json:"capacity_mib"`
	SpeedMHz     int    `json:"speed_mhz"`
	Type         string `gorm:"size:32" json:"type"`
	Status       string `gorm:"size:16" json:"status"`
}

func (MemoryModule) TableName() string { return "server_memory" }

// StorageDevice 磁盘
type StorageDevice struct {
	BaseModel
	ServerID      uint64 `gorm:"index:idx_disk_srv,priority:1;not null" json:"server_id"`
	Name          string `gorm:"size:128;index:idx_disk_srv,priority:2" json:"name"`
	Manufacturer  string `gorm:"size:64" json:"manufacturer"`
	Model         string `gorm:"size:128" json:"model"`
	SerialNumber  string `gorm:"size:64" json:"serial_number"`
	MediaType     string `gorm:"size:16" json:"media_type"`
	Protocol      string `gorm:"size:16" json:"protocol"`
	CapacityBytes int64  `json:"capacity_bytes"`
	Status        string `gorm:"size:16" json:"status"`
}

func (StorageDevice) TableName() string { return "server_storage" }

// NetworkInterface 网卡 / 端口
type NetworkInterface struct {
	BaseModel
	ServerID     uint64 `gorm:"index:idx_nic_srv,priority:1;not null" json:"server_id"`
	Name         string `gorm:"size:128;index:idx_nic_srv,priority:2" json:"name"`
	Manufacturer string `gorm:"size:64" json:"manufacturer"`
	Model        string `gorm:"size:128" json:"model"`
	MAC          string `gorm:"size:32;index" json:"mac"`
	SpeedMbps    int    `json:"speed_mbps"`
	LinkStatus   string `gorm:"size:16" json:"link_status"`
	Status       string `gorm:"size:16" json:"status"`
}

func (NetworkInterface) TableName() string { return "server_networks" }

// StorageController RAID/HBA 控制器
type StorageController struct {
	BaseModel
	ServerID           uint64 `gorm:"index:idx_ctrl_srv,priority:1;not null" json:"server_id"`
	Name               string `gorm:"size:128;index:idx_ctrl_srv,priority:2" json:"name"`
	Manufacturer       string `gorm:"size:64" json:"manufacturer"`
	Model              string `gorm:"size:128" json:"model"`
	FirmwareVersion    string `gorm:"size:64" json:"firmware_version"`
	SerialNumber       string `gorm:"size:64" json:"serial_number"`
	SupportedRAIDTypes string `gorm:"size:256" json:"supported_raid_types"`
	CacheMiB           int    `json:"cache_mib"`
	BBUStatus          string `gorm:"size:32" json:"bbu_status"`
	Status             string `gorm:"size:16" json:"status"`
}

func (StorageController) TableName() string { return "server_controllers" }

// Volume 虚拟卷 / RAID 阵列
type Volume struct {
	BaseModel
	ServerID       uint64 `gorm:"index:idx_vol_srv,priority:1;not null" json:"server_id"`
	Name           string `gorm:"size:128;index:idx_vol_srv,priority:2" json:"name"`
	RAIDType       string `gorm:"size:32" json:"raid_type"`
	CapacityBytes  int64  `json:"capacity_bytes"`
	BlockSizeBytes int    `json:"block_size_bytes"`
	Status         string `gorm:"size:16" json:"status"`
	ControllerName string `gorm:"size:128" json:"controller_name"`
}

func (Volume) TableName() string { return "server_volumes" }
