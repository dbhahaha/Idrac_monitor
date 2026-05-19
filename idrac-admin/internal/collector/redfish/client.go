package redfish

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/idrac/idrac-admin/internal/collector"
)

// Client Redfish HTTP 客户端
type Client struct {
	info    collector.ConnectInfo
	baseURL string
	http    *http.Client
	authHdr string
}

// doGetRaw 发起 GET，返回原始字节（用于 debug 或动态解析）
func (c *Client) doGetRaw(ctx context.Context, path string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", c.authHdr)
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, wrapNetErr(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return body, resp.StatusCode, nil
}

// New 创建 Redfish 客户端
func New(info collector.ConnectInfo) *Client {
	port := info.Port
	if port == 0 {
		port = 443
	}
	if info.Timeout == 0 {
		info.Timeout = 15 * time.Second
	}
	// iDRAC8（如 R430）固件较旧，仅支持 TLS 1.0/1.1 或旧 cipher；Go 默认最低 TLS 1.2 会导致 handshake failure。
	// iDRAC9（如 R440）一般无此问题。此处放宽到 TLS 1.0 以兼容旧卡。
	transport := &http.Transport{
		TLSClientConfig: idracTLSConfig(info.Insecure),
	}
	c := &Client{
		info:    info,
		baseURL: fmt.Sprintf("https://%s:%d", info.Host, port),
		http: &http.Client{
			Transport: transport,
			Timeout:   info.Timeout,
		},
		authHdr: "Basic " + base64.StdEncoding.EncodeToString(
			[]byte(info.Username+":"+info.Password)),
	}
	return c
}

func (c *Client) Protocol() string { return "redfish" }

func (c *Client) Close() error { return nil }

// doGet 发起 GET
func (c *Client) doGet(ctx context.Context, path string, out interface{}) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", c.authHdr)
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return wrapNetErr(err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode == http.StatusUnauthorized {
		return collector.ErrUnauthorized
	}
	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("redfish 404: %s", path)
	}
	if resp.StatusCode >= 400 {
		return redfishHTTPError(resp.StatusCode, path, body)
	}
	if out != nil {
		if err := json.Unmarshal(body, out); err != nil {
			return fmt.Errorf("decode redfish: %w", err)
		}
	}
	return nil
}

// doPost 发起 POST（用于 Action）
func (c *Client) doPost(ctx context.Context, path string, payload interface{}) error {
	var body io.Reader
	if payload != nil {
		b, _ := json.Marshal(payload)
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", c.authHdr)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return wrapNetErr(err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode == http.StatusUnauthorized {
		return collector.ErrUnauthorized
	}
	if resp.StatusCode >= 400 {
		return redfishHTTPError(resp.StatusCode, path, respBody)
	}
	return nil
}

func redfishHTTPError(status int, path string, body []byte) error {
	hint := parseRedfishExtendedError(body)
	raw := truncate(strings.TrimSpace(string(body)), 180)
	if hint != "" {
		return fmt.Errorf("redfish %d %s: %s（原始: %s）", status, path, hint, raw)
	}
	return fmt.Errorf("redfish %d %s: %s", status, path, raw)
}

// parseRedfishExtendedError 解析 Dell / DMTF 常见 error 结构，便于用户理解「internal error」等。
func parseRedfishExtendedError(body []byte) string {
	var root struct {
		Error *struct {
			Code    string          `json:"code"`
			Message json.RawMessage `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &root) != nil || root.Error == nil {
		return ""
	}
	code := strings.TrimSpace(root.Error.Code)
	// message 可能是字符串或 { "lang":"en-us", "value":"..." }
	var asString string
	if json.Unmarshal(root.Error.Message, &asString) == nil && asString != "" {
		return fmt.Sprintf("BMC 错误码=%s %s", code, truncate(asString, 120))
	}
	var asObj struct {
		Lang  string `json:"lang"`
		Value string `json:"value"`
	}
	if json.Unmarshal(root.Error.Message, &asObj) == nil {
		v := strings.TrimSpace(asObj.Value)
		if v != "" || code != "" {
			return fmt.Sprintf("BMC 错误码=%s %s", code, truncate(v, 120))
		}
	}
	if code != "" {
		return "BMC 错误码=" + code
	}
	return ""
}

func idracTLSConfig(insecure bool) *tls.Config {
	return &tls.Config{
		InsecureSkipVerify: insecure,
		MinVersion:         tls.VersionTLS10,
		MaxVersion:         tls.VersionTLS13,
		Renegotiation:      tls.RenegotiateOnceAsClient,
		// 部分 iDRAC8 仅支持 TLS1.0/1.1 + CBC 或 RSA 密钥交换；与仅支持 GCM 的新机并存。
		CipherSuites: idracCompatibleCipherSuites(),
	}
}

// idracCompatibleCipherSuites 兼顾新机（GCM）与旧 iDRAC8（CBC / RSA）。
func idracCompatibleCipherSuites() []uint16 {
	return []uint16{
		// TLS 1.2 优先
		tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
		tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
		tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
		tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
		tls.TLS_RSA_WITH_AES_128_GCM_SHA256,
		tls.TLS_RSA_WITH_AES_256_GCM_SHA384,
		// 旧 BMC 常见 CBC
		tls.TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA,
		tls.TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA,
		tls.TLS_RSA_WITH_AES_128_CBC_SHA,
		tls.TLS_RSA_WITH_AES_256_CBC_SHA,
	}
}

func wrapNetErr(err error) error {
	if err == nil {
		return nil
	}
	var netErr interface{ Timeout() bool }
	if errors.As(err, &netErr) && netErr.Timeout() {
		return collector.ErrTimeout
	}
	msg := err.Error()
	if strings.Contains(msg, "handshake failure") || strings.Contains(msg, "protocol version") {
		return fmt.Errorf(
			"%w: TLS 握手失败（旧版 iDRAC8 常见，请升级 iDRAC 固件或在 BMC 中启用 TLS 1.2）: %v",
			collector.ErrUnreachable,
			err,
		)
	}
	return fmt.Errorf("%w: %v", collector.ErrUnreachable, err)
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}
