package wecom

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

// Config 企业微信机器人配置
type Config struct {
	Webhook         string   `json:"webhook"`
	MentionedMobile []string `json:"mentioned_mobile"`
	MentionedAll    bool     `json:"mentioned_all"`
}

type Sender struct {
	cfg  *Config
	http *http.Client
}

func New(cfg *Config) *Sender {
	return &Sender{cfg: cfg, http: &http.Client{Timeout: 10 * time.Second}}
}

type body struct {
	MsgType  string `json:"msgtype"`
	Markdown struct {
		Content string `json:"content"`
	} `json:"markdown"`
}

func (s *Sender) Send(msg *notify.Message) error {
	if s.cfg == nil || s.cfg.Webhook == "" {
		return errors.New("企业微信 webhook 未配置")
	}
	color := map[string]string{
		"critical": "warning", "warning": "comment", "info": "info",
	}[strings.ToLower(msg.Severity)]
	if color == "" {
		color = "info"
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "## <font color=\"%s\">[%s] %s</font>\n\n", color, strings.ToUpper(msg.Severity), msg.Title)
	fmt.Fprintf(&sb, "**主机**：%s\n", coalesce(msg.Hostname, "-"))
	fmt.Fprintf(&sb, "**BMC**：%s\n", msg.BMCIP)
	fmt.Fprintf(&sb, "**时间**：%s\n\n", msg.OccurAt.Format("2006-01-02 15:04:05"))
	sb.WriteString("> " + strings.ReplaceAll(msg.Message, "\n", "\n> "))
	if s.cfg.MentionedAll {
		sb.WriteString("\n\n@all")
	} else {
		for _, m := range s.cfg.MentionedMobile {
			fmt.Fprintf(&sb, " @%s", m)
		}
	}

	b := &body{MsgType: "markdown"}
	b.Markdown.Content = sb.String()
	raw, _ := json.Marshal(b)
	resp, err := s.http.Post(s.cfg.Webhook, "application/json", bytes.NewReader(raw))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return fmt.Errorf("wecom %d: %s", resp.StatusCode, string(data))
	}
	var parsed struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(data, &parsed); err == nil && parsed.ErrCode != 0 {
		return fmt.Errorf("wecom errcode=%d msg=%s", parsed.ErrCode, parsed.ErrMsg)
	}
	return nil
}

func coalesce(s, fb string) string {
	if s == "" {
		return fb
	}
	return s
}
