package email

import (
	"errors"
	"fmt"
	"strings"

	gomail "github.com/go-gomail/gomail"
	"github.com/idrac/idrac-admin/internal/notify"
)

// Config 邮件配置
type Config struct {
	Host      string   `json:"host"`
	Port      int      `json:"port"`
	Username  string   `json:"username"`
	Password  string   `json:"password"`
	From      string   `json:"from"`       // 发件人
	To        []string `json:"to"`         // 收件人列表
	UseTLS    bool     `json:"use_tls"`    // STARTTLS
	UseSSL    bool     `json:"use_ssl"`    // 465 SSL
}

type Sender struct {
	cfg *Config
}

func New(cfg *Config) *Sender { return &Sender{cfg: cfg} }

func (s *Sender) Send(msg *notify.Message) error {
	if s.cfg == nil {
		return errors.New("邮件配置为空")
	}
	if s.cfg.Host == "" || s.cfg.From == "" {
		return errors.New("邮件配置不完整：host/from 不能为空")
	}
	if len(s.cfg.To) == 0 {
		return errors.New("邮件配置不完整：收件人为空")
	}
	m := gomail.NewMessage()
	m.SetHeader("From", s.cfg.From)
	m.SetHeader("To", s.cfg.To...)
	subject := fmt.Sprintf("[iDRAC 监控][%s] %s", strings.ToUpper(msg.Severity), msg.Title)
	m.SetHeader("Subject", subject)
	body := buildBody(msg)
	m.SetBody("text/plain; charset=UTF-8", body)

	port := s.cfg.Port
	if port == 0 {
		if s.cfg.UseSSL {
			port = 465
		} else {
			port = 25
		}
	}
	d := gomail.NewDialer(s.cfg.Host, port, s.cfg.Username, s.cfg.Password)
	d.SSL = s.cfg.UseSSL
	return d.DialAndSend(m)
}

func buildBody(msg *notify.Message) string {
	var sb strings.Builder
	sb.WriteString("【iDRAC 服务器管理口监控告警】\n\n")
	fmt.Fprintf(&sb, "级别：%s\n", strings.ToUpper(msg.Severity))
	fmt.Fprintf(&sb, "主机：%s\n", msg.Hostname)
	fmt.Fprintf(&sb, "BMC：%s\n", msg.BMCIP)
	fmt.Fprintf(&sb, "标题：%s\n", msg.Title)
	fmt.Fprintf(&sb, "时间：%s\n", msg.OccurAt.Format("2006-01-02 15:04:05"))
	sb.WriteString("\n详情：\n")
	sb.WriteString(msg.Message)
	return sb.String()
}
