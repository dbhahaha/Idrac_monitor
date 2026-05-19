package redfish

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/idrac/idrac-admin/internal/collector"
)

// 常见 Dell / 旧 iDRAC 上的 System 实例路径（集合 GET 500 时逐项探测）
var staticSystemProbePaths = []string{
	"/redfish/v1/Systems/System.Embedded.1",
	"/redfish/v1/Systems/System.Embedded.0",
	"/redfish/v1/Systems/System",
	"/redfish/v1/Systems/1",
	"/redfish/v1/Systems/0",
}

var odataIDPattern = regexp.MustCompile(`"@odata\.id"\s*:\s*"([^"]+)"`)

// extractODataPaths 从任意 Redfish JSON 中提取 @odata.id，可按子串过滤（如 "/Systems/"）。
func extractODataPaths(body []byte, mustContain string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, m := range odataIDPattern.FindAllSubmatch(body, -1) {
		p := normalizeRedfishPath(string(m[1]))
		if p == "" {
			continue
		}
		if mustContain != "" && !strings.Contains(p, mustContain) {
			continue
		}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	return out
}

// discoverSystemCandidates 从服务根、Chassis、Manager 等资源中解析 System 链接，再合并静态探测路径。
func (c *Client) discoverSystemCandidates(ctx context.Context) []string {
	seen := map[string]struct{}{}
	var out []string
	add := func(p string) {
		p = normalizeRedfishPath(p)
		if p == "" || !strings.Contains(p, "/Systems/") {
			return
		}
		if _, ok := seen[p]; ok {
			return
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}

	for _, p := range staticSystemProbePaths {
		add(p)
	}

	// 服务根可能直接引用 System 实例
	if raw, status, _ := c.doGetRaw(ctx, "/redfish/v1/"); status == 200 {
		for _, p := range extractODataPaths(raw, "/Systems/") {
			add(p)
		}
	}

	// Systems 集合偶发 500，但若返回 200 则解析 Members
	if raw, status, _ := c.doGetRaw(ctx, "/redfish/v1/Systems"); status == 200 {
		for _, p := range extractODataPaths(raw, "/Systems/") {
			add(p)
		}
	}

	for _, base := range c.chassisCandidatePaths(ctx) {
		if raw, status, _ := c.doGetRaw(ctx, base); status == 200 {
			for _, p := range extractODataPaths(raw, "/Systems/") {
				add(p)
			}
		}
	}
	for _, base := range c.managerCandidatePaths(ctx) {
		if raw, status, _ := c.doGetRaw(ctx, base); status == 200 {
			for _, p := range extractODataPaths(raw, "/Systems/") {
				add(p)
			}
		}
	}
	return out
}

func (c *Client) chassisCandidatePaths(ctx context.Context) []string {
	return c.discoverResourceCandidates(ctx, "/redfish/v1/Chassis", staticChassisProbePaths)
}

func (c *Client) managerCandidatePaths(ctx context.Context) []string {
	return c.discoverResourceCandidates(ctx, "/redfish/v1/Managers", staticManagerProbePaths)
}

var staticChassisProbePaths = []string{
	"/redfish/v1/Chassis/System.Embedded.1",
	"/redfish/v1/Chassis/System.Embedded.0",
	"/redfish/v1/Chassis/1",
}

var staticManagerProbePaths = []string{
	"/redfish/v1/Managers/iDRAC.Embedded.1",
	"/redfish/v1/Managers/System.Embedded.1",
	"/redfish/v1/Managers/1",
}

// discoverResourceCandidates 集合枚举 + 静态直连 + JSON 内嵌 @odata.id。
func (c *Client) discoverResourceCandidates(ctx context.Context, collectionPath string, static []string) []string {
	seen := map[string]struct{}{}
	var out []string
	add := func(p string) {
		p = normalizeRedfishPath(p)
		if p == "" {
			return
		}
		if _, ok := seen[p]; ok {
			return
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	for _, p := range static {
		add(p)
	}
	if raw, status, _ := c.doGetRaw(ctx, collectionPath); status == 200 {
		prefix := collectionPath + "/"
		for _, p := range extractODataPaths(raw, "") {
			if strings.HasPrefix(p, prefix) {
				add(p)
			}
		}
		var coll rfCollection
		if json.Unmarshal(raw, &coll) == nil {
			for _, m := range coll.Members {
				add(m.OdataID)
			}
		}
	}
	return out
}

func rfSystemUsable(s *rfSystem) bool {
	if s == nil {
		return false
	}
	if rfSystemHasIdentity(s) {
		return true
	}
	return strings.TrimSpace(s.ID) != "" ||
		strings.TrimSpace(s.UUID) != "" ||
		strings.TrimSpace(s.PowerState) != "" ||
		strings.TrimSpace(s.BiosVersion) != "" ||
		strings.TrimSpace(s.AssetTag) != ""
}

func (c *Client) probeDirectSystemPaths(ctx context.Context) (string, error) {
	paths := c.discoverSystemCandidates(ctx)
	var attempts []string
	var lastErr error
	for _, p := range paths {
		var probe rfSystem
		if err := c.doGet(ctx, p, &probe); err != nil {
			lastErr = err
			attempts = append(attempts, fmt.Sprintf("%s: %v", p, err))
			continue
		}
		if rfSystemUsable(&probe) {
			return p, nil
		}
		attempts = append(attempts, fmt.Sprintf("%s: 200 但无可用字段", p))
	}
	if len(attempts) > 0 {
		return "", fmt.Errorf("已尝试 %d 条路径: %s", len(attempts), strings.Join(attempts, "; "))
	}
	if lastErr != nil {
		return "", lastErr
	}
	return "", fmt.Errorf("未发现可用 System 路径")
}

// systemInfoFromManager 在 System 资源不可用时，用 iDRAC Manager 提供连通性检测所需的基础字段。
func (c *Client) systemInfoFromManager(ctx context.Context) (*collector.SystemInfo, error) {
	mgrPath, err := c.firstManager(ctx)
	if err != nil {
		return nil, err
	}
	var mgr rfManager
	if err := c.doGet(ctx, mgrPath, &mgr); err != nil {
		return nil, err
	}
	if strings.TrimSpace(mgr.ID) == "" && mgr.Manufacturer == "" && mgr.Model == "" &&
		mgr.SerialNumber == "" && mgr.FirmwareVersion == "" {
		return nil, fmt.Errorf("Manager %s 无可用字段", mgrPath)
	}
	return &collector.SystemInfo{
		Manufacturer: mgr.Manufacturer,
		Model:        mgr.Model,
		SerialNumber: mgr.SerialNumber,
		BMCVersion:   mgr.FirmwareVersion,
		Health:       toHealth(mgr.Status.HealthRollup, mgr.Status.Health),
	}, nil
}
