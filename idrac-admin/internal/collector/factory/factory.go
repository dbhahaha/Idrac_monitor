package factory

import (
	"context"
	"errors"
	"fmt"

	"github.com/idrac/idrac-admin/internal/collector"
	"github.com/idrac/idrac-admin/internal/collector/ipmi"
	"github.com/idrac/idrac-admin/internal/collector/redfish"
)

// Build 按协议创建对应的采集器。
// 当 protocol == "auto" 时，优先 Redfish，连不上则回退 IPMI。
func Build(ctx context.Context, protocol string, info collector.ConnectInfo) (collector.Collector, string, error) {
	switch protocol {
	case "redfish":
		c := redfish.New(info)
		return c, "redfish", nil
	case "ipmi":
		c := ipmi.New(info)
		return c, "ipmi", nil
	case "", "auto":
		return autoSelect(ctx, info)
	default:
		return nil, "", fmt.Errorf("unsupported protocol: %s", protocol)
	}
}

func autoSelect(ctx context.Context, info collector.ConnectInfo) (collector.Collector, string, error) {
	rfInfo := info
	if rfInfo.Port == 0 {
		rfInfo.Port = 443
	}
	rf := redfish.New(rfInfo)
	if err := rf.TestConnection(ctx); err == nil {
		return rf, "redfish", nil
	} else if errors.Is(err, collector.ErrUnauthorized) {
		return nil, "redfish", err
	}

	ipmiInfo := info
	ipmiInfo.Port = 623
	c := ipmi.New(ipmiInfo)
	if err := c.TestConnection(ctx); err == nil {
		return c, "ipmi", nil
	} else {
		return nil, "", err
	}
}
