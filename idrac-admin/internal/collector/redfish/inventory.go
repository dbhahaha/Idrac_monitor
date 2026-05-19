package redfish

import (
	"context"
	"strings"

	"github.com/idrac/idrac-admin/internal/collector"
)

// GetInventory 采集 CPU / 内存 / 磁盘 / 网卡 / RAID 控制器与卷 等硬件清单
//
// 该方法尽可能容忍部分项失败：单一项目获取失败不会让整个调用失败，
// 调用方仍可拿到能采集到的部分。
func (c *Client) GetInventory(ctx context.Context) (*collector.HardwareInventory, error) {
	inv := &collector.HardwareInventory{}

	sysPath, err := c.firstSystem(ctx)
	if err != nil {
		return inv, err
	}

	if procs, err := c.getProcessors(ctx, sysPath); err == nil {
		inv.Processors = procs
	}
	if mem, err := c.getMemory(ctx, sysPath); err == nil {
		inv.Memory = mem
	}
	if disks, ctrls, vols, err := c.getStorageAndRAID(ctx, sysPath); err == nil {
		inv.Storage = disks
		inv.Controllers = ctrls
		inv.Volumes = vols
	}
	if nics, err := c.getNetworks(ctx, sysPath); err == nil {
		inv.Networks = nics
	}
	return inv, nil
}

// ---------- CPU ----------

type rfProcessor struct {
	ID                string   `json:"Id"`
	Name              string   `json:"Name"`
	Socket            string   `json:"Socket"`
	Manufacturer      string   `json:"Manufacturer"`
	Model             string   `json:"Model"`
	TotalCores        int      `json:"TotalCores"`
	TotalThreads      int      `json:"TotalThreads"`
	MaxSpeedMHz       int      `json:"MaxSpeedMHz"`
	OperatingSpeedMHz int      `json:"OperatingSpeedMHz"`
	Status            rfStatus `json:"Status"`
}

func (c *Client) getProcessors(ctx context.Context, sysPath string) ([]collector.Processor, error) {
	var coll rfCollection
	if err := c.doGet(ctx, sysPath+"/Processors", &coll); err != nil {
		return nil, err
	}
	out := make([]collector.Processor, 0, len(coll.Members))
	for _, m := range coll.Members {
		var p rfProcessor
		if err := c.doGet(ctx, m.OdataID, &p); err != nil {
			continue
		}
		socket := p.Socket
		if socket == "" {
			socket = p.Name
		}
		if socket == "" {
			socket = p.ID
		}
		out = append(out, collector.Processor{
			Socket:       socket,
			Model:        strings.TrimSpace(p.Model),
			Manufacturer: strings.TrimSpace(p.Manufacturer),
			Cores:        p.TotalCores,
			Threads:      p.TotalThreads,
			MaxSpeedMHz:  p.MaxSpeedMHz,
			Status:       toHealth(p.Status.HealthRollup, p.Status.Health),
		})
	}
	return out, nil
}

// ---------- Memory ----------

type rfMemory struct {
	ID                string   `json:"Id"`
	Name              string   `json:"Name"`
	DeviceLocator     string   `json:"DeviceLocator"`
	Manufacturer      string   `json:"Manufacturer"`
	PartNumber        string   `json:"PartNumber"`
	SerialNumber      string   `json:"SerialNumber"`
	CapacityMiB       int      `json:"CapacityMiB"`
	MemoryType        string   `json:"MemoryType"`
	MemoryDeviceType  string   `json:"MemoryDeviceType"`
	OperatingSpeedMhz int      `json:"OperatingSpeedMhz"`
	AllowedSpeedsMHz  []int    `json:"AllowedSpeedsMHz"`
	Status            rfStatus `json:"Status"`
}

func (c *Client) getMemory(ctx context.Context, sysPath string) ([]collector.MemoryModule, error) {
	var coll rfCollection
	if err := c.doGet(ctx, sysPath+"/Memory", &coll); err != nil {
		return nil, err
	}
	out := make([]collector.MemoryModule, 0, len(coll.Members))
	for _, m := range coll.Members {
		var mem rfMemory
		if err := c.doGet(ctx, m.OdataID, &mem); err != nil {
			continue
		}
		if mem.CapacityMiB == 0 {
			// 空槽位跳过
			continue
		}
		slot := mem.DeviceLocator
		if slot == "" {
			slot = mem.Name
		}
		if slot == "" {
			slot = mem.ID
		}
		speed := mem.OperatingSpeedMhz
		if speed == 0 && len(mem.AllowedSpeedsMHz) > 0 {
			speed = mem.AllowedSpeedsMHz[0]
		}
		t := mem.MemoryDeviceType
		if t == "" {
			t = mem.MemoryType
		}
		out = append(out, collector.MemoryModule{
			Slot:         slot,
			Manufacturer: strings.TrimSpace(mem.Manufacturer),
			PartNumber:   strings.TrimSpace(mem.PartNumber),
			SerialNumber: strings.TrimSpace(mem.SerialNumber),
			CapacityMiB:  mem.CapacityMiB,
			SpeedMHz:     speed,
			Type:         t,
			Status:       toHealth(mem.Status.HealthRollup, mem.Status.Health),
		})
	}
	return out, nil
}

// ---------- Storage / Drives / Controllers / Volumes ----------

type rfStorage struct {
	Name               string                `json:"Name"`
	Drives             []rfMember            `json:"Drives"`
	StorageControllers []rfStorageController `json:"StorageControllers"`
	Volumes            rfMember              `json:"Volumes"`
}

type rfStorageController struct {
	Name               string   `json:"Name"`
	Manufacturer       string   `json:"Manufacturer"`
	Model              string   `json:"Model"`
	FirmwareVersion    string   `json:"FirmwareVersion"`
	SerialNumber       string   `json:"SerialNumber"`
	SupportedRAIDTypes []string `json:"SupportedRAIDTypes"`
	CacheSummary       struct {
		TotalCacheSizeMiB int `json:"TotalCacheSizeMiB"`
	} `json:"CacheSummary"`
	Status rfStatus `json:"Status"`
}

type rfDrive struct {
	ID            string   `json:"Id"`
	Name          string   `json:"Name"`
	Manufacturer  string   `json:"Manufacturer"`
	Model         string   `json:"Model"`
	SerialNumber  string   `json:"SerialNumber"`
	MediaType     string   `json:"MediaType"`
	Protocol      string   `json:"Protocol"`
	CapacityBytes int64    `json:"CapacityBytes"`
	Status        rfStatus `json:"Status"`
}

type rfVolume struct {
	ID             string   `json:"Id"`
	Name           string   `json:"Name"`
	RAIDType       string   `json:"RAIDType"`
	VolumeType     string   `json:"VolumeType"`
	CapacityBytes  int64    `json:"CapacityBytes"`
	BlockSizeBytes int      `json:"BlockSizeBytes"`
	Status         rfStatus `json:"Status"`
}

// appendSimpleStorageDevices 旧 iDRAC 常只暴露 SimpleStorage；在 /Storage 失败或磁盘为空时调用。
func (c *Client) appendSimpleStorageDevices(ctx context.Context, sysPath string, disks *[]collector.StorageDevice) {
	var simple rfCollection
	if err := c.doGet(ctx, sysPath+"/SimpleStorage", &simple); err != nil {
		return
	}
	for _, m := range simple.Members {
		var s struct {
			Devices []struct {
				Name          string   `json:"Name"`
				Manufacturer  string   `json:"Manufacturer"`
				Model         string   `json:"Model"`
				CapacityBytes int64    `json:"CapacityBytes"`
				Status        rfStatus `json:"Status"`
			} `json:"Devices"`
		}
		if err := c.doGet(ctx, m.OdataID, &s); err != nil {
			continue
		}
		for _, d := range s.Devices {
			*disks = append(*disks, collector.StorageDevice{
				Name:          d.Name,
				Manufacturer:  d.Manufacturer,
				Model:         d.Model,
				CapacityBytes: d.CapacityBytes,
				Status:        toHealth(d.Status.HealthRollup, d.Status.Health),
			})
		}
	}
}

// getStorageAndRAID 一次性返回：磁盘 / RAID 控制器 / 虚拟卷
func (c *Client) getStorageAndRAID(ctx context.Context, sysPath string) (
	[]collector.StorageDevice,
	[]collector.StorageController,
	[]collector.Volume,
	error,
) {
	var coll rfCollection
	storageErr := c.doGet(ctx, sysPath+"/Storage", &coll)
	disks := make([]collector.StorageDevice, 0)
	ctrls := make([]collector.StorageController, 0)
	vols := make([]collector.Volume, 0)
	seen := map[string]struct{}{}
	if storageErr == nil {
		for _, m := range coll.Members {
			var st rfStorage
			if err := c.doGet(ctx, m.OdataID, &st); err != nil {
				continue
			}
			// 控制器
			ctrlName := strings.TrimSpace(st.Name)
			for _, sc := range st.StorageControllers {
				n := firstNonEmpty(sc.Name, ctrlName, sc.Model)
				ctrls = append(ctrls, collector.StorageController{
					Name:               n,
					Manufacturer:       strings.TrimSpace(sc.Manufacturer),
					Model:              strings.TrimSpace(sc.Model),
					FirmwareVersion:    strings.TrimSpace(sc.FirmwareVersion),
					SerialNumber:       strings.TrimSpace(sc.SerialNumber),
					SupportedRAIDTypes: sc.SupportedRAIDTypes,
					CacheMiB:           sc.CacheSummary.TotalCacheSizeMiB,
					Status:             toHealth(sc.Status.HealthRollup, sc.Status.Health),
				})
			}
			// 磁盘
			for _, dm := range st.Drives {
				if _, ok := seen[dm.OdataID]; ok {
					continue
				}
				seen[dm.OdataID] = struct{}{}
				var d rfDrive
				if err := c.doGet(ctx, dm.OdataID, &d); err != nil {
					continue
				}
				name := d.Name
				if name == "" {
					name = d.ID
				}
				disks = append(disks, collector.StorageDevice{
					Name:          name,
					Manufacturer:  strings.TrimSpace(d.Manufacturer),
					Model:         strings.TrimSpace(d.Model),
					SerialNumber:  strings.TrimSpace(d.SerialNumber),
					MediaType:     d.MediaType,
					Protocol:      d.Protocol,
					CapacityBytes: d.CapacityBytes,
					Status:        toHealth(d.Status.HealthRollup, d.Status.Health),
				})
			}
			// 卷
			if st.Volumes.OdataID != "" {
				var vc rfCollection
				if err := c.doGet(ctx, st.Volumes.OdataID, &vc); err == nil {
					for _, vm := range vc.Members {
						var v rfVolume
						if err := c.doGet(ctx, vm.OdataID, &v); err != nil {
							continue
						}
						vols = append(vols, collector.Volume{
							Name:           firstNonEmpty(v.Name, v.ID),
							RAIDType:       normalizeRAID(firstNonEmpty(v.RAIDType, v.VolumeType)),
							CapacityBytes:  v.CapacityBytes,
							BlockSizeBytes: v.BlockSizeBytes,
							Status:         toHealth(v.Status.HealthRollup, v.Status.Health),
							ControllerName: ctrlName,
						})
					}
				}
			}
		}
	}

	// 兜底：/Storage 404/500、Members 为空，或仅有 SimpleStorage（旧 iDRAC）
	if len(disks) == 0 {
		c.appendSimpleStorageDevices(ctx, sysPath, &disks)
	}
	if len(disks) == 0 && len(ctrls) == 0 && len(vols) == 0 && storageErr != nil {
		return nil, nil, nil, storageErr
	}
	return disks, ctrls, vols, nil
}

// ---------- Network ----------

type rfEthernet struct {
	ID                  string   `json:"Id"`
	Name                string   `json:"Name"`
	MACAddress          string   `json:"MACAddress"`
	PermanentMACAddress string   `json:"PermanentMACAddress"`
	SpeedMbps           int      `json:"SpeedMbps"`
	LinkStatus          string   `json:"LinkStatus"`
	Status              rfStatus `json:"Status"`
}

type rfNetworkPort struct {
	ID                         string   `json:"Id"`
	Name                       string   `json:"Name"`
	AssociatedNetworkAddresses []string `json:"AssociatedNetworkAddresses"`
	LinkStatus                 string   `json:"LinkStatus"`
	CurrentLinkSpeedMbps       int      `json:"CurrentLinkSpeedMbps"`
	Status                     rfStatus `json:"Status"`
}

type rfNetworkAdapter struct {
	ID                     string   `json:"Id"`
	Name                   string   `json:"Name"`
	Manufacturer           string   `json:"Manufacturer"`
	Model                  string   `json:"Model"`
	NetworkPorts           rfMember `json:"NetworkPorts"`
	NetworkDeviceFunctions rfMember `json:"NetworkDeviceFunctions"`
	Status                 rfStatus `json:"Status"`
}

func (c *Client) getNetworks(ctx context.Context, sysPath string) ([]collector.NetworkInterface, error) {
	out := make([]collector.NetworkInterface, 0)

	// 优先：EthernetInterfaces（系统视角，含 MAC）
	var ifs rfCollection
	if err := c.doGet(ctx, sysPath+"/EthernetInterfaces", &ifs); err == nil {
		for _, m := range ifs.Members {
			var e rfEthernet
			if err := c.doGet(ctx, m.OdataID, &e); err != nil {
				continue
			}
			mac := e.MACAddress
			if mac == "" {
				mac = e.PermanentMACAddress
			}
			out = append(out, collector.NetworkInterface{
				Name:       firstNonEmpty(e.Name, e.ID),
				MAC:        mac,
				SpeedMbps:  e.SpeedMbps,
				LinkStatus: e.LinkStatus,
				Status:     toHealth(e.Status.HealthRollup, e.Status.Health),
			})
		}
	}

	// 补充：NetworkInterfaces -> NetworkAdapters，能拿到厂商/型号
	chassis, err := c.firstChassis(ctx)
	if err == nil {
		var adapters rfCollection
		if err := c.doGet(ctx, chassis+"/NetworkAdapters", &adapters); err == nil {
			for _, m := range adapters.Members {
				var a rfNetworkAdapter
				if err := c.doGet(ctx, m.OdataID, &a); err != nil {
					continue
				}
				// 合并：用 manufacturer/model 给已经匹配名称的项补全
				name := firstNonEmpty(a.Name, a.ID)
				matched := false
				for i := range out {
					if strings.EqualFold(out[i].Name, name) {
						if out[i].Manufacturer == "" {
							out[i].Manufacturer = a.Manufacturer
						}
						if out[i].Model == "" {
							out[i].Model = a.Model
						}
						matched = true
						break
					}
				}
				if !matched {
					out = append(out, collector.NetworkInterface{
						Name:         name,
						Manufacturer: a.Manufacturer,
						Model:        a.Model,
						Status:       toHealth(a.Status.HealthRollup, a.Status.Health),
					})
				}
			}
		}
	}
	return out, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		v = strings.TrimSpace(v)
		if v != "" {
			return v
		}
	}
	return ""
}

// normalizeRAID 把 Redfish 各版本的 RAID 类型枚举统一成 "RAID 0/1/5/6/10/50/60" 等可读字符串。
//
// 新版 (1.3+) 用 RAIDType: "RAID0/RAID1/..."
// 旧版用 VolumeType: "NonRedundant/Mirrored/StripedWithParity/..."
//
// 未匹配上的原样返回，避免吞掉新出现的枚举值。
func normalizeRAID(s string) string {
	if s == "" {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(s)) {
	// 新版枚举（去掉空格）
	case "raid0":
		return "RAID 0"
	case "raid1":
		return "RAID 1"
	case "raid5":
		return "RAID 5"
	case "raid6":
		return "RAID 6"
	case "raid10":
		return "RAID 10"
	case "raid50":
		return "RAID 50"
	case "raid60":
		return "RAID 60"
	case "raid01":
		return "RAID 01"
	// 旧版 VolumeType 枚举
	case "nonredundant":
		return "RAID 0"
	case "mirrored":
		return "RAID 1"
	case "stripedwithparity":
		return "RAID 5"
	case "spannedmirrors":
		return "RAID 10"
	case "spannedstripeswithparity":
		return "RAID 50"
	case "rawdevice":
		return "RAW"
	}
	return s
}
