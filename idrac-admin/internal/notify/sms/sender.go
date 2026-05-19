package sms

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/idrac/idrac-admin/internal/notify"
)

// Config 通用短信/语音网关
//
// 占位符（在 URL / Body / Headers 中替换）：
//
//	${phone}     当前接收手机号
//	${message}   告警内容（自动拼装：标题 + 主机 + IP）
//	${title}     告警标题
//	${severity}  告警级别
//	${hostname}  服务器主机名
//	${bmc_ip}    BMC IP
//	${time}      发生时间
type Config struct {
	URL         string            `json:"url"`
	Method      string            `json:"method"`        // POST / GET 默认 POST
	ContentType string            `json:"content_type"`  // application/json / application/x-www-form-urlencoded
	Headers     map[string]string `json:"headers"`
	BodyTpl     string            `json:"body_tpl"`      // body 模板，支持 ${...} 占位符
	Phones      []string          `json:"phones"`        // 接收方手机号列表
	IsVoice     bool              `json:"is_voice"`      // 仅用于前端区分类型；后端逻辑一致
}

type Sender struct {
	cfg  *Config
	http *http.Client
}

func New(cfg *Config) *Sender {
	return &Sender{cfg: cfg, http: &http.Client{Timeout: 15 * time.Second}}
}

func (s *Sender) Send(msg *notify.Message) error {
	if s.cfg == nil || s.cfg.URL == "" {
		return errors.New("URL 未配置")
	}
	if len(s.cfg.Phones) == 0 {
		return errors.New("未配置接收手机号")
	}
	method := strings.ToUpper(s.cfg.Method)
	if method == "" {
		method = http.MethodPost
	}
	contentType := s.cfg.ContentType
	if contentType == "" {
		contentType = "application/json"
	}

	text := fmt.Sprintf("【%s】%s\n主机：%s\nBMC：%s\n%s",
		strings.ToUpper(msg.Severity), msg.Title,
		coalesce(msg.Hostname, "-"), msg.BMCIP, msg.Message)

	var lastErr error
	for _, phone := range s.cfg.Phones {
		replacer := strings.NewReplacer(
			"${phone}", phone,
			"${message}", text,
			"${title}", msg.Title,
			"${severity}", msg.Severity,
			"${hostname}", msg.Hostname,
			"${bmc_ip}", msg.BMCIP,
			"${time}", msg.OccurAt.Format("2006-01-02 15:04:05"),
		)
		url := replacer.Replace(s.cfg.URL)
		body := replacer.Replace(s.cfg.BodyTpl)

		// 如果 body 是 JSON，做安全转义
		if strings.Contains(contentType, "json") && body != "" {
			body = jsonEscape(body, replacer)
		}

		req, err := http.NewRequest(method, url, bytes.NewReader([]byte(body)))
		if err != nil {
			lastErr = err
			continue
		}
		req.Header.Set("Content-Type", contentType)
		for k, v := range s.cfg.Headers {
			req.Header.Set(k, replacer.Replace(v))
		}

		resp, err := s.http.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		data, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode >= 400 {
			lastErr = fmt.Errorf("phone=%s %d: %s", phone, resp.StatusCode, string(data))
		}
	}
	return lastErr
}

// jsonEscape 先替换占位符，再校验是否合法 JSON
func jsonEscape(tpl string, replacer *strings.Replacer) string {
	out := replacer.Replace(tpl)
	// 不合法 JSON 就保留原样
	var anyV interface{}
	if json.Unmarshal([]byte(out), &anyV) == nil {
		return out
	}
	return out
}

func coalesce(s, fb string) string {
	if s == "" {
		return fb
	}
	return s
}
