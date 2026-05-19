package dingtalk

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
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/idrac/idrac-admin/internal/notify"
)

// Config 钉钉机器人配置
type Config struct {
	Webhook string   `json:"webhook"`
	Secret  string   `json:"secret"`
	AtMobiles []string `json:"at_mobiles"`
	AtAll     bool     `json:"at_all"`
}

type Sender struct {
	cfg  *Config
	http *http.Client
}

func New(cfg *Config) *Sender {
	return &Sender{
		cfg:  cfg,
		http: &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *Sender) Send(msg *notify.Message) error {
	if s.cfg == nil || s.cfg.Webhook == "" {
		return errors.New("钉钉 webhook 未配置")
	}
	endpoint := s.cfg.Webhook
	if s.cfg.Secret != "" {
		endpoint = signWebhook(endpoint, s.cfg.Secret)
	}
	body := buildMarkdown(msg, s.cfg.AtMobiles, s.cfg.AtAll)
	b, _ := json.Marshal(body)
	resp, err := s.http.Post(endpoint, "application/json", bytes.NewReader(b))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return fmt.Errorf("dingtalk %d: %s", resp.StatusCode, string(raw))
	}
	var parsed struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(raw, &parsed); err == nil && parsed.ErrCode != 0 {
		return fmt.Errorf("dingtalk errcode=%d msg=%s", parsed.ErrCode, parsed.ErrMsg)
	}
	return nil
}

func signWebhook(webhook, secret string) string {
	ts := strconv.FormatInt(time.Now().UnixMilli(), 10)
	stringToSign := ts + "\n" + secret
	h := hmac.New(sha256.New, []byte(secret))
	_, _ = h.Write([]byte(stringToSign))
	sign := url.QueryEscape(base64.StdEncoding.EncodeToString(h.Sum(nil)))
	sep := "?"
	if strings.Contains(webhook, "?") {
		sep = "&"
	}
	return fmt.Sprintf("%s%stimestamp=%s&sign=%s", webhook, sep, ts, sign)
}

type mdBody struct {
	MsgType  string `json:"msgtype"`
	Markdown struct {
		Title string `json:"title"`
		Text  string `json:"text"`
	} `json:"markdown"`
	At struct {
		AtMobiles []string `json:"atMobiles,omitempty"`
		IsAtAll   bool     `json:"isAtAll,omitempty"`
	} `json:"at,omitempty"`
}

func buildMarkdown(msg *notify.Message, ats []string, atAll bool) *mdBody {
	severityIcon := map[string]string{
		"critical": "🔴",
		"warning":  "🟡",
		"info":     "🔵",
	}[strings.ToLower(msg.Severity)]
	if severityIcon == "" {
		severityIcon = "⚪"
	}
	title := fmt.Sprintf("%s [%s] %s", severityIcon,
		strings.ToUpper(msg.Severity), msg.Title)

	var sb strings.Builder
	fmt.Fprintf(&sb, "### %s\n\n", title)
	fmt.Fprintf(&sb, "- **主机**：%s\n", coalesce(msg.Hostname, "-"))
	fmt.Fprintf(&sb, "- **BMC**：%s\n", msg.BMCIP)
	fmt.Fprintf(&sb, "- **时间**：%s\n", msg.OccurAt.Format("2006-01-02 15:04:05"))
	sb.WriteString("\n")
	sb.WriteString("> " + strings.ReplaceAll(msg.Message, "\n", "\n> "))
	if len(ats) > 0 {
		sb.WriteString("\n\n")
		for _, m := range ats {
			fmt.Fprintf(&sb, " @%s", m)
		}
	}

	b := &mdBody{MsgType: "markdown"}
	b.Markdown.Title = title
	b.Markdown.Text = sb.String()
	b.At.AtMobiles = ats
	b.At.IsAtAll = atAll
	return b
}

func coalesce(s, fb string) string {
	if s == "" {
		return fb
	}
	return s
}
