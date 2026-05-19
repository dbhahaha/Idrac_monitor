package collector

import (
	"context"
	"time"
)

// ConnectInfo 采集器连接信息
type ConnectInfo struct {
	Host        string        // BMC IP
	Port        int           // 默认 443 (Redfish) 或 623 (IPMI)
	Username    string
	Password    string
	Insecure    bool          // 跳过 TLS 证书校验，默认 true
	Timeout     time.Duration // 单次请求超时
}

// PowerState 电源状态
type PowerState string

const (
	PowerOn      PowerState = "on"
	PowerOff     PowerState = "off"
	PowerUnknown PowerState = "unknown"
)

// SystemInfo 整机信息
type SystemInfo struct {
	Manufacturer string     `json:"manufacturer"`
	Model        string     `json:"model"`
	SerialNumber string     `json:"serial_number"`
	AssetTag     string     `json:"asset_tag"`
	Hostname     string     `json:"hostname"`
	PowerState   PowerState `json:"power_state"`
	Health       string     `json:"health"`
	BIOSVersion  string     `json:"bios_version"`
	BMCVersion   string     `json:"bmc_version"`
	UUID         string     `json:"uuid"`
}

// Sensor 传感器读数
type Sensor struct {
	Name    string  `json:"name"`
	Type    string  `json:"type"`   // Temperature/Fan/Voltage/...
	Reading float64 `json:"reading"`
	Unit    string  `json:"unit"`
	Status  string  `json:"status"`
}

// PowerInfo 功耗
type PowerInfo struct {
	Watts        float64  `json:"watts"`
	Supplies     []PSU    `json:"supplies"`
}

type PSU struct {
	Name         string  `json:"name"`
	Manufacturer string  `json:"manufacturer"`
	Model        string  `json:"model"`
	SerialNumber string  `json:"serial_number"`
	Status       string  `json:"status"`
	PowerWatts   float64 `json:"power_watts"`
}

// Event 硬件事件
type Event struct {
	ID        string    `json:"id"`
	Severity  string    `json:"severity"`
	Message   string    `json:"message"`
	Source    string    `json:"source"`
	Created   time.Time `json:"created"`
	Raw       any       `json:"raw,omitempty"`
}

// Processor CPU 信息
type Processor struct {
	Socket       string  `json:"socket"`
	Model        string  `json:"model"`
	Manufacturer string  `json:"manufacturer"`
	Cores        int     `json:"cores"`
	Threads      int     `json:"threads"`
	MaxSpeedMHz  int     `json:"max_speed_mhz"`
	Status       string  `json:"status"`
}

// MemoryModule 内存条
type MemoryModule struct {
	Slot         string  `json:"slot"`
	Manufacturer string  `json:"manufacturer"`
	PartNumber   string  `json:"part_number"`
	SerialNumber string  `json:"serial_number"`
	CapacityMiB  int     `json:"capacity_mib"`
	SpeedMHz     int     `json:"speed_mhz"`
	Type         string  `json:"type"`
	Status       string  `json:"status"`
}

// StorageDevice 磁盘
type StorageDevice struct {
	Name         string  `json:"name"`
	Manufacturer string  `json:"manufacturer"`
	Model        string  `json:"model"`
	SerialNumber string  `json:"serial_number"`
	MediaType    string  `json:"media_type"` // SSD / HDD / NVMe
	Protocol     string  `json:"protocol"`   // SAS / SATA / NVMe
	CapacityBytes int64  `json:"capacity_bytes"`
	Status       string  `json:"status"`
}

// NetworkInterface 网卡 / 端口
type NetworkInterface struct {
	Name         string `json:"name"`
	Manufacturer string `json:"manufacturer"`
	Model        string `json:"model"`
	MAC          string `json:"mac"`
	SpeedMbps    int    `json:"speed_mbps"`
	LinkStatus   string `json:"link_status"`
	Status       string `json:"status"`
}

// StorageController RAID/HBA 控制器
type StorageController struct {
	Name              string   `json:"name"`
	Manufacturer      string   `json:"manufacturer"`
	Model             string   `json:"model"`
	FirmwareVersion   string   `json:"firmware_version"`
	SerialNumber      string   `json:"serial_number"`
	SupportedRAIDTypes []string `json:"supported_raid_types"`
	CacheMiB          int      `json:"cache_mib"`
	BBUStatus         string   `json:"bbu_status"`
	Status            string   `json:"status"`
}

// Volume 虚拟磁盘 / 卷
type Volume struct {
	Name           string `json:"name"`
	RAIDType       string `json:"raid_type"`
	CapacityBytes  int64  `json:"capacity_bytes"`
	BlockSizeBytes int    `json:"block_size_bytes"`
	Status         string `json:"status"`
	ControllerName string `json:"controller_name"`
}

// HardwareInventory 整机硬件配置清单
type HardwareInventory struct {
	Processors  []Processor         `json:"processors"`
	Memory      []MemoryModule      `json:"memory"`
	Storage     []StorageDevice     `json:"storage"`
	Networks    []NetworkInterface  `json:"networks"`
	Controllers []StorageController `json:"controllers"`
	Volumes     []Volume            `json:"volumes"`
}

// Collector 采集器统一接口
type Collector interface {
	Protocol() string
	TestConnection(ctx context.Context) error
	GetSystemInfo(ctx context.Context) (*SystemInfo, error)
	GetSensors(ctx context.Context) ([]Sensor, error)
	GetPower(ctx context.Context) (*PowerInfo, error)
	GetEvents(ctx context.Context, since time.Time) ([]Event, error)
	// GetInventory 采集 CPU/内存/磁盘/网卡 等硬件清单（一次性聚合）
	GetInventory(ctx context.Context) (*HardwareInventory, error)
	// 电源操作（可选实现，未实现可返回 ErrNotImplemented）
	PowerControl(ctx context.Context, action string) error
	Close() error
}
