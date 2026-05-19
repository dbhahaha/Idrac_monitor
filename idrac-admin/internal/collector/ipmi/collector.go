// Package ipmi 提供 IPMI 兜底采集占位实现。
// 当前仅检测 BMC IPMI 端口（默认 UDP/623）是否可达，作为 Redfish 不可用时的连通性判断。
// 一期不接入完整 IPMI 协议库（依赖 ipmitool 或 Go 1.23+ 的库），后续按需扩展。
package ipmi

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/idrac/idrac-admin/internal/collector"
)

type Collector struct {
	info collector.ConnectInfo
}

func New(info collector.ConnectInfo) *Collector {
	if info.Port == 0 {
		info.Port = 623
	}
	if info.Timeout == 0 {
		info.Timeout = 5 * time.Second
	}
	return &Collector{info: info}
}

func (c *Collector) Protocol() string { return "ipmi" }
func (c *Collector) Close() error     { return nil }

// TestConnection 仅检测 UDP/623 是否可达
func (c *Collector) TestConnection(ctx context.Context) error {
	addr := net.JoinHostPort(c.info.Host, strconv.Itoa(c.info.Port))
	dctx, cancel := context.WithTimeout(ctx, c.info.Timeout)
	defer cancel()

	d := net.Dialer{Timeout: c.info.Timeout}
	conn, err := d.DialContext(dctx, "udp", addr)
	if err != nil {
		return fmt.Errorf("%w: %v", collector.ErrUnreachable, err)
	}
	defer conn.Close()
	// 发送一个空包验证可写
	_ = conn.SetWriteDeadline(time.Now().Add(c.info.Timeout))
	if _, err := conn.Write([]byte{0x06, 0x00, 0xff, 0x07, 0x00}); err != nil {
		return fmt.Errorf("%w: %v", collector.ErrUnreachable, err)
	}
	return nil
}

func (c *Collector) GetSystemInfo(ctx context.Context) (*collector.SystemInfo, error) {
	return nil, collector.ErrNotImplemented
}
func (c *Collector) GetSensors(ctx context.Context) ([]collector.Sensor, error) {
	return nil, collector.ErrNotImplemented
}
func (c *Collector) GetPower(ctx context.Context) (*collector.PowerInfo, error) {
	return nil, collector.ErrNotImplemented
}
func (c *Collector) GetEvents(ctx context.Context, since time.Time) ([]collector.Event, error) {
	return nil, collector.ErrNotImplemented
}
func (c *Collector) GetInventory(ctx context.Context) (*collector.HardwareInventory, error) {
	return nil, collector.ErrNotImplemented
}
func (c *Collector) PowerControl(ctx context.Context, action string) error {
	return collector.ErrNotImplemented
}
