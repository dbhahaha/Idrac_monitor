package redfish

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/idrac/idrac-admin/internal/collector"
	"github.com/idrac/idrac-admin/internal/pkg/logger"
	"go.uber.org/zap"
)

func jsonUnmarshal(raw []byte, out interface{}) error {
	return json.Unmarshal(raw, out)
}

// TestConnection 探测 /redfish/v1/ 是否可达且认证成功
func (c *Client) TestConnection(ctx context.Context) error {
	var root struct {
		ID   string `json:"Id"`
		Name string `json:"Name"`
	}
	return c.doGet(ctx, "/redfish/v1/", &root)
}

type rfMember struct {
	OdataID string `json:"@odata.id"`
}

type rfCollection struct {
	Members []rfMember `json:"Members"`
}

type rfStatus struct {
	State        string `json:"State"`
	Health       string `json:"Health"`
	HealthRollup string `json:"HealthRollup"`
}

type rfSystem struct {
	ID           string   `json:"Id"`
	Manufacturer string   `json:"Manufacturer"`
	Model        string   `json:"Model"`
	PartNumber   string   `json:"PartNumber"`
	SerialNumber string   `json:"SerialNumber"`
	SKU          string   `json:"SKU"`
	AssetTag     string   `json:"AssetTag"`
	HostName     string   `json:"HostName"`
	UUID         string   `json:"UUID"`
	BiosVersion  string   `json:"BiosVersion"`
	PowerState   string   `json:"PowerState"`
	Status       rfStatus `json:"Status"`
}

type rfManager struct {
	ID              string   `json:"Id"`
	Manufacturer    string   `json:"Manufacturer"`
	Model           string   `json:"Model"`
	SerialNumber    string   `json:"SerialNumber"`
	FirmwareVersion string   `json:"FirmwareVersion"`
	Status          rfStatus `json:"Status"`
}

// GetSystemInfo 获取整机信息
func (c *Client) GetSystemInfo(ctx context.Context) (*collector.SystemInfo, error) {
	sysPath, err := c.firstSystem(ctx)
	if err != nil {
		// 极旧 iDRAC：ComputerSystem 全不可用，但 Manager 仍有厂商/型号/服务标签
		if info, mgrErr := c.systemInfoFromManager(ctx); mgrErr == nil {
			return info, nil
		}
		return nil, err
	}
	var sys rfSystem
	if err := c.doGet(ctx, sysPath, &sys); err != nil {
		return nil, err
	}

	model := strings.TrimSpace(sys.Model)
	if model == "" {
		model = strings.TrimSpace(sys.PartNumber)
	}
	info := &collector.SystemInfo{
		Manufacturer: sys.Manufacturer,
		Model:        model,
		SerialNumber: pickSerialNumber(sys.SerialNumber, sys.SKU, sys.Manufacturer),
		AssetTag:     sys.AssetTag,
		Hostname:     sys.HostName,
		UUID:         sys.UUID,
		BIOSVersion:  sys.BiosVersion,
		Health:       toHealth(sys.Status.HealthRollup, sys.Status.Health),
		PowerState:   toPower(sys.PowerState),
	}

	// 获取 BMC 固件版本（Managers 集合 500 时用直连 Manager 兜底）
	if mgrPath, err := c.firstManager(ctx); err == nil {
		var mgr rfManager
		if err := c.doGet(ctx, mgrPath, &mgr); err == nil {
			info.BMCVersion = mgr.FirmwareVersion
		}
	}
	return info, nil
}

type rfThermal struct {
	Temperatures []struct {
		Name                   string   `json:"Name"`
		ReadingCelsius         float64  `json:"ReadingCelsius"`
		Status                 rfStatus `json:"Status"`
		UpperThresholdCritical float64  `json:"UpperThresholdCritical"`
	} `json:"Temperatures"`
	Fans []struct {
		Name         string   `json:"Name"`
		Reading      float64  `json:"Reading"`
		ReadingUnits string   `json:"ReadingUnits"`
		Status       rfStatus `json:"Status"`
	} `json:"Fans"`
}

// GetSensors 获取温度与风扇
func (c *Client) GetSensors(ctx context.Context) ([]collector.Sensor, error) {
	chassis, err := c.firstChassis(ctx)
	if err != nil {
		return nil, err
	}
	var thermal rfThermal
	if err := c.doGet(ctx, chassis+"/Thermal", &thermal); err != nil {
		return nil, err
	}
	out := make([]collector.Sensor, 0, len(thermal.Temperatures)+len(thermal.Fans))
	for _, t := range thermal.Temperatures {
		out = append(out, collector.Sensor{
			Name:    t.Name,
			Type:    "Temperature",
			Reading: t.ReadingCelsius,
			Unit:    "Celsius",
			Status:  toHealth(t.Status.Health, t.Status.HealthRollup),
		})
	}
	for _, f := range thermal.Fans {
		unit := f.ReadingUnits
		if unit == "" {
			unit = "RPM"
		}
		out = append(out, collector.Sensor{
			Name:    f.Name,
			Type:    "Fan",
			Reading: f.Reading,
			Unit:    unit,
			Status:  toHealth(f.Status.Health, f.Status.HealthRollup),
		})
	}
	return out, nil
}

type rfPower struct {
	PowerControl []struct {
		Name               string  `json:"Name"`
		PowerConsumedWatts float64 `json:"PowerConsumedWatts"`
	} `json:"PowerControl"`
	PowerSupplies []struct {
		Name                 string   `json:"Name"`
		Manufacturer         string   `json:"Manufacturer"`
		Model                string   `json:"Model"`
		SerialNumber         string   `json:"SerialNumber"`
		PowerOutputWatts     float64  `json:"PowerOutputWatts"`
		LastPowerOutputWatts float64  `json:"LastPowerOutputWatts"`
		Status               rfStatus `json:"Status"`
	} `json:"PowerSupplies"`
}

// GetPower 功耗信息
func (c *Client) GetPower(ctx context.Context) (*collector.PowerInfo, error) {
	chassis, err := c.firstChassis(ctx)
	if err != nil {
		return nil, err
	}
	var p rfPower
	if err := c.doGet(ctx, chassis+"/Power", &p); err != nil {
		return nil, err
	}
	info := &collector.PowerInfo{}
	for _, pc := range p.PowerControl {
		info.Watts += pc.PowerConsumedWatts
	}
	for _, psu := range p.PowerSupplies {
		watts := psu.PowerOutputWatts
		if watts == 0 {
			watts = psu.LastPowerOutputWatts
		}
		info.Supplies = append(info.Supplies, collector.PSU{
			Name:         psu.Name,
			Manufacturer: psu.Manufacturer,
			Model:        psu.Model,
			SerialNumber: psu.SerialNumber,
			Status:       toHealth(psu.Status.Health, psu.Status.HealthRollup),
			PowerWatts:   watts,
		})
	}
	return info, nil
}

type rfLogEntry struct {
	ID         string `json:"Id"`
	Name       string `json:"Name"`
	Severity   string `json:"Severity"`
	Message    string `json:"Message"`
	MessageID  string `json:"MessageId"`
	Created    string `json:"Created"`
	EntryType  string `json:"EntryType"`
	EntryCode  string `json:"EntryCode"`
	SensorType string `json:"SensorType"`
}

// rfLogService 单个日志服务对象。Entries 子集合的实际路径由 BMC 自己提供，
// 不能硬编码 `<service>/Entries` —— 某些 Dell 机型实际路径是 `<service>/Entries`
// 但带不同大小写或额外段。
type rfLogService struct {
	ID      string `json:"Id"`
	Name    string `json:"Name"`
	Entries struct {
		OdataID string `json:"@odata.id"`
	} `json:"Entries"`
}

type rfLogEntries struct {
	MembersCount     int          `json:"Members@odata.count"`
	NextLinkInline   string       `json:"Members@odata.nextLink"` // Redfish 规范字段
	NextLinkTopLevel string       `json:"@odata.nextLink"`        // 个别厂商按 OData 标准写在顶级
	Members          []rfLogEntry `json:"Members"`
}

func (p *rfLogEntries) nextLink() string {
	if p.NextLinkInline != "" {
		return p.NextLinkInline
	}
	return p.NextLinkTopLevel
}

// 单次采集每个日志服务最多拉取的条目数（防止 Dell LCL 上万条卡死）
const maxLogEntriesPerService = 500

// GetEvents 拉取硬件事件
//
// Dell iDRAC9 通常有 SEL（系统事件）+ Lclog（生命周期日志）两个集合。
// since 为零值时全量拉取（首次采集场景）；非零时仅返回 Created > since 的条目。
func (c *Client) GetEvents(ctx context.Context, since time.Time) ([]collector.Event, error) {
	mgrPath, err := c.firstManager(ctx)
	if err != nil {
		logger.L.Warn("redfish_events firstManager_err", zap.Error(err))
		return nil, err
	}
	var logs rfCollection
	if err := c.doGet(ctx, mgrPath+"/LogServices", &logs); err != nil {
		logger.L.Warn("redfish_events list_logservices_err",
			zap.String("path", mgrPath+"/LogServices"), zap.Error(err))
		return nil, err
	}
	logger.L.Info("redfish_events services_found",
		zap.Int("count", len(logs.Members)),
		zap.String("manager", mgrPath))

	out := make([]collector.Event, 0)
	for _, m := range logs.Members {
		// 先把 LogService 自身拉一下，从中拿到正确的 Entries 路径
		// （Dell 上 LogServices 自带 Entries.@odata.id，硬拼 `/Entries` 会 404）
		var svc rfLogService
		rawSvc, status, _ := c.doGetRaw(ctx, m.OdataID)
		if status == 200 {
			_ = unmarshalIgnoreErr(rawSvc, &svc)
		}
		logger.L.Info("redfish_events service_meta",
			zap.String("path", m.OdataID),
			zap.Int("status", status),
			zap.String("entries_link", svc.Entries.OdataID),
			zap.String("raw_head", truncate(string(rawSvc), 300)))

		entriesPath := svc.Entries.OdataID
		if entriesPath == "" {
			entriesPath = m.OdataID + "/Entries"
		}
		entries := c.fetchLogEntries(ctx, entriesPath)
		serviceName := svc.Name
		if serviceName == "" {
			serviceName = lastPathSeg(m.OdataID)
		}
		kept, skipped := 0, 0
		for _, e := range entries {
			t, ok := parseLogTime(e.Created)
			if !ok {
				t = time.Now()
			}
			if !since.IsZero() && t.Before(since) {
				skipped++
				continue
			}
			source := firstNonEmptyStr(e.EntryType, e.SensorType, serviceName)
			// 事件 ID 兜底链：Id → MessageId → <service>-<created>-<msg hash>
			// 这样即使 BMC 没给 Id 也不会丢条目（saveEvents 会按 EventID 去重）
			id := firstNonEmptyStr(e.ID, e.MessageID)
			if id == "" {
				id = fmt.Sprintf("%s-%s-%d", serviceName, e.Created,
					hashString(firstNonEmptyStr(e.Message, e.Name)))
			}
			out = append(out, collector.Event{
				ID:       id,
				Severity: strings.ToLower(e.Severity),
				Message:  firstNonEmptyStr(e.Message, e.Name),
				Source:   source,
				Created:  t,
			})
			kept++
		}
		logger.L.Info("redfish_events service_done",
			zap.String("service", serviceName),
			zap.Int("entries", len(entries)),
			zap.Int("kept", kept),
			zap.Int("skipped_old", skipped),
			zap.Time("since", since))
	}
	logger.L.Info("redfish_events done", zap.Int("total_kept", len(out)))
	return out, nil
}

// hashString 简单字符串 hash（FNV-1a 32 位），仅用于事件 ID 兜底，避免引入外部依赖
func hashString(s string) uint32 {
	const offset = 2166136261
	const prime = 16777619
	h := uint32(offset)
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= prime
	}
	return h
}

// fetchLogEntries 拉取一个日志服务下的所有条目（分页跟随），上限 maxLogEntriesPerService。
//
// Dell iDRAC9 对 OData query 参数支持很差，带 ?$top=100 会直接返回 501，
// 因此请求不加任何 query；分页完全依赖 BMC 自己返回的 NextLink。
// 入参直接就是 entries 集合的完整路径（由调用方从 LogService.Entries.@odata.id 取出）。
func (c *Client) fetchLogEntries(ctx context.Context, entriesPath string) []rfLogEntry {
	out := make([]rfLogEntry, 0)
	path := entriesPath
	for i := 0; i < 10; i++ {
		raw, status, err := c.doGetRaw(ctx, path)
		if err != nil || status >= 400 {
			logger.L.Warn("redfish_events fetch_err",
				zap.String("path", path),
				zap.Int("page_index", i),
				zap.Int("status", status),
				zap.String("body_head", truncate(string(raw), 300)),
				zap.Error(err))
			return out
		}
		var page rfLogEntries
		if jerr := unmarshalIgnoreErr(raw, &page); jerr != nil {
			logger.L.Warn("redfish_events decode_err",
				zap.String("path", path),
				zap.String("body_head", truncate(string(raw), 300)),
				zap.Error(jerr))
			return out
		}
		logger.L.Info("redfish_events page_ok",
			zap.String("path", path),
			zap.Int("page_index", i),
			zap.Int("page_members", len(page.Members)),
			zap.Int("members_count", page.MembersCount),
			zap.String("next", page.nextLink()),
			zap.String("body_head", truncate(string(raw), 300)))
		out = append(out, page.Members...)
		if len(out) >= maxLogEntriesPerService {
			return out[:maxLogEntriesPerService]
		}
		next := page.nextLink()
		if next == "" {
			return out
		}
		path = stripHostPrefix(next)
	}
	return out
}

// unmarshalIgnoreErr：把 JSON 解析到 out 中，吞掉 JSON 错误（保留底层 IO 错误）。
// 仅在 doGetRaw 路径上配合使用：因为我们已经能拿到原始 body。
func unmarshalIgnoreErr(raw []byte, out interface{}) error {
	if len(raw) == 0 {
		return nil
	}
	return jsonUnmarshal(raw, out)
}

// stripHostPrefix 把 "https://host:port/redfish/..." 这种绝对 URL 裁成 "/redfish/..."
func stripHostPrefix(u string) string {
	if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
		return u
	}
	// 跳过 scheme://
	rest := u[strings.Index(u, "//")+2:]
	if i := strings.Index(rest, "/"); i >= 0 {
		return rest[i:]
	}
	return "/"
}

func firstNonEmptyStr(vals ...string) string {
	for _, v := range vals {
		v = strings.TrimSpace(v)
		if v != "" {
			return v
		}
	}
	return ""
}

func lastPathSeg(p string) string {
	p = strings.TrimRight(p, "/")
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}

// parseLogTime 兼容 Dell/HPE/Huawei 等 BMC 返回的时间字符串差异。
// 优先严格 RFC3339，再依次尝试 RFC3339Nano、无时区的 ISO 等。
func parseLogTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil && !t.IsZero() {
			return t, true
		}
	}
	return time.Time{}, false
}

// PowerControl 电源控制
func (c *Client) PowerControl(ctx context.Context, action string) error {
	systems, err := c.firstSystem(ctx)
	if err != nil {
		return err
	}
	resetType := mapPowerAction(action)
	if resetType == "" {
		return collector.ErrUnsupported
	}
	return c.doPost(ctx, systems+"/Actions/ComputerSystem.Reset",
		map[string]interface{}{"ResetType": resetType})
}

// firstSystem 返回 System 资源的 URL 路径（以 / 开头，供 doGet/doPost 拼接 baseURL）。
// 部分 Dell iDRAC 对 GET /Systems 集合返回 HTTP 500（error code 12 internal error），
// 但直连 /Systems/System.Embedded.1 仍正常，故在此做兜底。
func (c *Client) firstSystem(ctx context.Context) (string, error) {
	var systems rfCollection
	errColl := c.doGet(ctx, "/redfish/v1/Systems", &systems)
	if errColl == nil && len(systems.Members) > 0 {
		return normalizeRedfishPath(systems.Members[0].OdataID), nil
	}
	p, errProbe := c.probeDirectSystemPaths(ctx)
	if errProbe == nil {
		return p, nil
	}
	if errColl != nil {
		return "", fmt.Errorf("Systems 枚举: %v; 直连 System 兜底: %v", errColl, errProbe)
	}
	return "", errProbe
}

func normalizeRedfishPath(odataID string) string {
	if odataID == "" {
		return ""
	}
	if strings.HasPrefix(odataID, "http://") || strings.HasPrefix(odataID, "https://") {
		if u, err := url.Parse(odataID); err == nil && u.Path != "" {
			return u.Path
		}
	}
	if !strings.HasPrefix(odataID, "/") {
		return "/" + odataID
	}
	return odataID
}

func rfSystemHasIdentity(s *rfSystem) bool {
	return s != nil && (s.Manufacturer != "" || s.Model != "" || s.PartNumber != "" ||
		s.SerialNumber != "" || s.SKU != "" || s.HostName != "")
}

func (c *Client) firstChassis(ctx context.Context) (string, error) {
	var ch rfCollection
	errColl := c.doGet(ctx, "/redfish/v1/Chassis", &ch)
	if errColl == nil && len(ch.Members) > 0 {
		return normalizeRedfishPath(ch.Members[0].OdataID), nil
	}
	p, errProbe := c.probeDirectChassisPaths(ctx)
	if errProbe == nil {
		return p, nil
	}
	if errColl != nil {
		return "", fmt.Errorf("Chassis 枚举: %v; 直连兜底: %v", errColl, errProbe)
	}
	return "", errProbe
}

func (c *Client) probeDirectChassisPaths(ctx context.Context) (string, error) {
	for _, p := range c.chassisCandidatePaths(ctx) {
		var probe struct {
			ID string `json:"Id"`
		}
		if err := c.doGet(ctx, p, &probe); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("直连 Chassis 路径均失败")
}

func (c *Client) firstManager(ctx context.Context) (string, error) {
	var mgr rfCollection
	errColl := c.doGet(ctx, "/redfish/v1/Managers", &mgr)
	if errColl == nil && len(mgr.Members) > 0 {
		return normalizeRedfishPath(mgr.Members[0].OdataID), nil
	}
	p, errProbe := c.probeDirectManagerPaths(ctx)
	if errProbe == nil {
		return p, nil
	}
	if errColl != nil {
		return "", fmt.Errorf("Managers 枚举: %v; 直连兜底: %v", errColl, errProbe)
	}
	return "", errProbe
}

func (c *Client) probeDirectManagerPaths(ctx context.Context) (string, error) {
	for _, p := range c.managerCandidatePaths(ctx) {
		var probe struct {
			ID string `json:"Id"`
		}
		if err := c.doGet(ctx, p, &probe); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("直连 Managers 路径均失败")
}

func toHealth(rollup, health string) string {
	val := rollup
	if val == "" {
		val = health
	}
	switch strings.ToLower(val) {
	case "ok":
		return "ok"
	case "warning":
		return "warning"
	case "critical":
		return "critical"
	default:
		return "unknown"
	}
}

func toPower(s string) collector.PowerState {
	switch strings.ToLower(s) {
	case "on":
		return collector.PowerOn
	case "off":
		return collector.PowerOff
	}
	return collector.PowerUnknown
}

// pickSerialNumber 选择更合适的"序列号"显示。
//
// Dell iDRAC 在 SerialNumber 字段返回机箱 PPID（长串），而真正的 7 位 Service Tag
// 在 SKU 字段里。其它厂商（HPE/Huawei/Lenovo 等）一般 SerialNumber 就是正确的产品 SN。
//
// 规则：
//   - 如果厂商是 Dell 且 SKU 不空 → 用 SKU
//   - 否则用 SerialNumber；SerialNumber 为空则回退到 SKU
func pickSerialNumber(sn, sku, manufacturer string) string {
	if isDellLike(manufacturer) && sku != "" {
		return sku
	}
	if sn != "" {
		return sn
	}
	return sku
}

func isDellLike(m string) bool {
	lm := strings.ToLower(m)
	return strings.Contains(lm, "dell")
}

func mapPowerAction(action string) string {
	switch strings.ToLower(action) {
	case "on", "poweron":
		return "On"
	case "off", "poweroff":
		return "ForceOff"
	case "graceful_off":
		return "GracefulShutdown"
	case "reboot", "restart":
		return "GracefulRestart"
	case "force_restart":
		return "ForceRestart"
	case "cycle":
		return "PowerCycle"
	}
	return ""
}
