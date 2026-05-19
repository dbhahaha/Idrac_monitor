package connchecker

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/idrac/idrac-admin/internal/collector"
	"github.com/idrac/idrac-admin/internal/collector/factory"
	"github.com/idrac/idrac-admin/internal/model"
	srvsvc "github.com/idrac/idrac-admin/internal/service/server"
)

type Service struct {
	srvSvc *srvsvc.Service
}

func New(srvSvc *srvsvc.Service) *Service {
	return &Service{srvSvc: srvSvc}
}

// Result 检查结果
type Result struct {
	Reachable    bool   `json:"reachable"`
	Authed       bool   `json:"authed"`
	Protocol     string `json:"protocol"`
	Health       string `json:"health"`
	Manufacturer string `json:"manufacturer"`
	Model        string `json:"model"`
	SerialNumber string `json:"serial_number"`
	Hostname     string `json:"hostname"`
	BIOSVersion  string `json:"bios_version"`
	BMCVersion   string `json:"bmc_version"`
	Power        string `json:"power"`
	Error        string `json:"error"`
}

// Check 三步检测：
//  1. TCP 网络可达
//  2. 协议探测（Redfish 优先 / IPMI 兜底）
//  3. 认证 + 取一次系统信息
func (s *Service) Check(ctx context.Context, srv *model.Server) (*Result, error) {
	pwd, err := s.srvSvc.DecryptPassword(srv)
	if err != nil {
		return nil, fmt.Errorf("解密 BMC 密码失败: %w", err)
	}

	res := &Result{}

	// 1. 先做 TCP 端口连通性
	if err := pingTCP(srv.BMCIP, srv.BMCPort, 3*time.Second); err != nil {
		// Redfish 端口不通也尝试 IPMI UDP
		if udpErr := pingUDP(srv.BMCIP, 623, 2*time.Second); udpErr != nil {
			res.Error = fmt.Sprintf("网络不通: TCP %d / UDP 623 均不可达", srv.BMCPort)
			return res, nil
		}
	}
	res.Reachable = true

	// 2/3. 用工厂选择协议并请求一次 SystemInfo
	dialCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	c, protocol, err := factory.Build(dialCtx, srv.BMCProtocol, collector.ConnectInfo{
		Host:     srv.BMCIP,
		Port:     srv.BMCPort,
		Username: srv.BMCUsername,
		Password: pwd,
		Insecure: true,
		Timeout:  15 * time.Second,
	})
	if err != nil {
		switch {
		case errors.Is(err, collector.ErrUnauthorized):
			res.Error = "认证失败：用户名或密码错误"
		case errors.Is(err, collector.ErrTimeout):
			res.Error = "连接超时"
		case errors.Is(err, collector.ErrUnsupported):
			res.Error = "协议不支持或 BMC 未启用 Redfish/IPMI"
		default:
			res.Error = err.Error()
		}
		return res, nil
	}
	defer c.Close()
	res.Protocol = protocol

	// 尝试取一次基础信息（IPMI 占位会返回 NotImplemented，跳过）
	info, infoErr := c.GetSystemInfo(dialCtx)
	if infoErr == nil && info != nil {
		res.Authed = true
		res.Manufacturer = info.Manufacturer
		res.Model = info.Model
		res.SerialNumber = info.SerialNumber
		res.Hostname = info.Hostname
		res.BIOSVersion = info.BIOSVersion
		res.BMCVersion = info.BMCVersion
		res.Health = info.Health
		res.Power = string(info.PowerState)
		return res, nil
	}
	if errors.Is(infoErr, collector.ErrNotImplemented) {
		// IPMI 占位场景：能 UDP 通就视为可达，但未认证
		res.Authed = false
		return res, nil
	}
	if errors.Is(infoErr, collector.ErrUnauthorized) {
		res.Error = "认证失败：用户名或密码错误"
		return res, nil
	}
	res.Error = infoErr.Error()
	return res, nil
}

// CheckAndPersist 检查并回写到 servers 表
func (s *Service) CheckAndPersist(ctx context.Context, id uint64) (*Result, error) {
	srv, err := s.srvSvc.GetByID(id)
	if err != nil {
		return nil, err
	}
	// 先标记为 testing，便于前端实时显示
	_ = s.srvSvc.UpdateConnStatus(id, model.ConnStatusTesting, "", "", "")

	res, err := s.Check(ctx, srv)
	if err != nil {
		_ = s.srvSvc.UpdateConnStatus(id, model.ConnStatusFail, err.Error(), "", "")
		return nil, err
	}

	status := model.ConnStatusFail
	if res.Reachable && (res.Authed || res.Protocol == "ipmi") && res.Error == "" {
		status = model.ConnStatusOK
	}
	if err := s.srvSvc.UpdateConnStatus(id, status, res.Error, res.Protocol, res.Health); err != nil {
		return res, err
	}
	// 若是认证成功的 Redfish，把基础信息也写入
	if res.Authed {
		fields := map[string]interface{}{}
		if res.Manufacturer != "" {
			fields["brand"] = mapBrand(res.Manufacturer)
		}
		if res.Model != "" {
			fields["model"] = res.Model
		}
		if res.SerialNumber != "" {
			fields["sn"] = res.SerialNumber
		}
		if res.Hostname != "" && srv.Hostname == "" {
			fields["hostname"] = res.Hostname
		}
		if len(fields) > 0 {
			_ = s.srvSvc.UpdateBasicInfo(id, fields)
		}
	}
	return res, nil
}

func pingTCP(host string, port int, timeout time.Duration) error {
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	d := net.Dialer{Timeout: timeout}
	conn, err := d.Dial("tcp", addr)
	if err != nil {
		return err
	}
	_ = conn.Close()
	return nil
}

func pingUDP(host string, port int, timeout time.Duration) error {
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	d := net.Dialer{Timeout: timeout}
	conn, err := d.Dial("udp", addr)
	if err != nil {
		return err
	}
	_ = conn.SetWriteDeadline(time.Now().Add(timeout))
	if _, err := conn.Write([]byte{0x00}); err != nil {
		_ = conn.Close()
		return err
	}
	_ = conn.Close()
	return nil
}

// mapBrand 把厂商名归一为内部品牌标识
func mapBrand(m string) string {
	switch {
	case contains(m, "dell"):
		return "Dell"
	case contains(m, "hpe"), contains(m, "hewlett"):
		return "HPE"
	case contains(m, "huawei"):
		return "Huawei"
	case contains(m, "lenovo"):
		return "Lenovo"
	case contains(m, "inspur"), contains(m, "浪潮"):
		return "Inspur"
	case contains(m, "supermicro"):
		return "Supermicro"
	case contains(m, "h3c"):
		return "H3C"
	case contains(m, "sugon"), contains(m, "曙光"):
		return "Sugon"
	default:
		return m
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || (len(s) > 0 && (indexFold(s, sub) >= 0)))
}

func indexFold(s, sub string) int {
	// 不引入 strings.EqualFold 的循环开销，简单大写比对
	S := upper(s)
	Sub := upper(sub)
	for i := 0; i+len(Sub) <= len(S); i++ {
		if S[i:i+len(Sub)] == Sub {
			return i
		}
	}
	return -1
}

func upper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 32
		}
	}
	return string(b)
}
