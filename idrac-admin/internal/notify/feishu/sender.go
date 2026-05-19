package feishu

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/idrac/idrac-admin/internal/notify"
)

// Config 飞书自定义机器人
type Config struct {
	Webhook string `json:"webhook"`
	Secret  string `json:"secret"`
}

type Sender struct {
	cfg  *Config
	http *http.Client
}

func New(cfg *Config) *Sender {
	return &Sender{cfg: cfg, http: &http.Client{Timeout: 10 * time.Second}}
}

type cardBody struct {
	MsgType   string `json:"msg_type"`
	Timestamp string `json:"timestamp,omitempty"`
	Sign      string `json:"sign,omitempty"`
	Card      struct {
		Config struct {
			WideScreenMode bool `json:"wide_screen_mode"`
		} `json:"config"`
		Header struct {
			Template string `json:"template"`
			Title    struct {
				Content string `json:"content"`
				Tag     string `json:"tag"`
			} `json:"title"`
		} `json:"header"`
		Elements []map[string]interface{} `json:"elements"`
	} `json:"card"`
}

func (s *Sender) Send(msg *notify.Message) error {
	if s.cfg == nil || s.cfg.Webhook == "" {
		return errors.New("飞书 webhook 未配置")
	}
	template := map[string]string{
		"critical": "red", "warning": "orange", "info": "blue",
	}[strings.ToLower(msg.Severity)]
	if template == "" {
		template = "grey"
	}

	b := &cardBody{MsgType: "interactive"}
	b.Card.Config.WideScreenMode = true
	b.Card.Header.Template = template
	b.Card.Header.Title.Tag = "plain_text"
	b.Card.Header.Title.Content = fmt.Sprintf("[%s] %s",
		strings.ToUpper(msg.Severity), msg.Title)

	field := func(name, val string) map[string]interface{} {
		return map[string]interface{}{
			"is_short": true,
			"text": map[string]string{
				"tag":     "lark_md",
				"content": fmt.Sprintf("**%s**\n%s", name, val),
			},
		}
	}
	b.Card.Elements = append(b.Card.Elements,
		map[string]interface{}{
			"tag": "div",
			"fields": []map[string]interface{}{
				field("主机", coalesce(msg.Hostname, "-")),
				field("BMC", msg.BMCIP),
				field("时间", msg.OccurAt.Format("2006-01-02 15:04:05")),
				field("级别", strings.ToUpper(msg.Severity)),
			},
		},
		map[string]interface{}{
			"tag": "hr",
		},
		map[string]interface{}{
			"tag": "div",
			"text": map[string]string{
				"tag":     "lark_md",
				"content": msg.Message,
			},
		})

	if s.cfg.Secret != "" {
		ts := strconv.FormatInt(time.Now().Unix(), 10)
		b.Timestamp = ts
		b.Sign = sign(ts, s.cfg.Secret)
	}
	raw, _ := json.Marshal(b)
	resp, err := s.http.Post(s.cfg.Webhook, "application/json", bytes.NewReader(raw))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return fmt.Errorf("feishu %d: %s", resp.StatusCode, string(data))
	}
	var parsed struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
	}
	if err := json.Unmarshal(data, &parsed); err == nil && parsed.Code != 0 {
		return fmt.Errorf("feishu code=%d msg=%s", parsed.Code, parsed.Msg)
	}
	return nil
}

func sign(ts, secret string) string {
	stringToSign := ts + "\n" + secret
	h := hmac.New(sha256.New, []byte(stringToSign))
	_, _ = h.Write([]byte(""))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func coalesce(s, fb string) string {
	if s == "" {
		return fb
	}
	return s
}
