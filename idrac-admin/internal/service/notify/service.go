package notify

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/idrac/idrac-admin/internal/model"
	"github.com/idrac/idrac-admin/internal/notify"
	"github.com/idrac/idrac-admin/internal/notify/dingtalk"
	"github.com/idrac/idrac-admin/internal/notify/email"
	"github.com/idrac/idrac-admin/internal/notify/feishu"
	"github.com/idrac/idrac-admin/internal/notify/sms"
	"github.com/idrac/idrac-admin/internal/notify/webhook"
	"github.com/idrac/idrac-admin/internal/notify/wecom"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Service {
	return &Service{db: db}
}

// CreateInput 创建通道
type CreateInput struct {
	Name        string
	Type        string
	Enabled     bool
	MinSeverity string
	Config      string
	Remark      string
}

func (s *Service) Create(in *CreateInput) (*model.NotifyChannel, error) {
	if in.Name == "" || in.Type == "" {
		return nil, errors.New("名称和类型不能为空")
	}
	if err := validateConfig(in.Type, in.Config); err != nil {
		return nil, err
	}
	if in.MinSeverity == "" {
		in.MinSeverity = model.SeverityWarning
	}
	ch := &model.NotifyChannel{
		Name:        in.Name,
		Type:        in.Type,
		Enabled:     in.Enabled,
		MinSeverity: in.MinSeverity,
		Config:      in.Config,
		Remark:      in.Remark,
	}
	if err := s.db.Create(ch).Error; err != nil {
		return nil, err
	}
	return ch, nil
}

// UpdateInput 更新参数
type UpdateInput struct {
	Name        string
	Enabled     *bool
	MinSeverity string
	Config      string
	Remark      string
}

func (s *Service) Update(id uint64, in *UpdateInput) error {
	fields := map[string]interface{}{}
	if in.Name != "" {
		fields["name"] = in.Name
	}
	if in.Enabled != nil {
		fields["enabled"] = *in.Enabled
	}
	if in.MinSeverity != "" {
		fields["min_severity"] = in.MinSeverity
	}
	if in.Config != "" {
		var ch model.NotifyChannel
		if err := s.db.First(&ch, id).Error; err != nil {
			return err
		}
		if err := validateConfig(ch.Type, in.Config); err != nil {
			return err
		}
		fields["config"] = in.Config
	}
	fields["remark"] = in.Remark
	if len(fields) == 0 {
		return nil
	}
	return s.db.Model(&model.NotifyChannel{}).Where("id = ?", id).Updates(fields).Error
}

func (s *Service) Delete(id uint64) error {
	return s.db.Delete(&model.NotifyChannel{}, id).Error
}

func (s *Service) GetByID(id uint64) (*model.NotifyChannel, error) {
	var ch model.NotifyChannel
	if err := s.db.First(&ch, id).Error; err != nil {
		return nil, err
	}
	return &ch, nil
}

// List 列表
func (s *Service) List(page, size int) ([]*model.NotifyChannel, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 200 {
		size = 20
	}
	var total int64
	if err := s.db.Model(&model.NotifyChannel{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []*model.NotifyChannel
	if err := s.db.Order("id DESC").Limit(size).Offset((page - 1) * size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// EnabledChannels 返回所有启用的通道
func (s *Service) EnabledChannels() ([]*model.NotifyChannel, error) {
	var list []*model.NotifyChannel
	err := s.db.Where("enabled = ?", true).Find(&list).Error
	return list, err
}

// SendTest 给指定通道发一条测试消息
func (s *Service) SendTest(id uint64) error {
	ch, err := s.GetByID(id)
	if err != nil {
		return err
	}
	msg := &notify.Message{
		Title:    "iDRAC 监控测试消息",
		Severity: "info",
		Hostname: "test-host",
		BMCIP:    "0.0.0.0",
		Message:  "这是一条测试通知，用于验证通道配置正确性。",
		OccurAt:  time.Now(),
	}
	sender, err := buildSender(ch)
	if err != nil {
		return err
	}
	if err := sender.Send(msg); err != nil {
		s.recordSend(0, ch, msg, model.SendStatusFail, err.Error())
		return err
	}
	s.recordSend(0, ch, msg, model.SendStatusOK, "")
	return nil
}

// Dispatch 给单条告警分发：遍历所有启用的通道并发发送（无配置则什么都不做）
func (s *Service) Dispatch(alert *model.Alert) {
	channels, err := s.EnabledChannels()
	if err != nil || len(channels) == 0 {
		return // 无配置 → 不发
	}
	msg := &notify.Message{
		AlertID:  alert.ID,
		Title:    alert.Title,
		Severity: alert.Severity,
		Hostname: alert.Hostname,
		BMCIP:    alert.BMCIP,
		Message:  alert.Message,
		OccurAt:  alert.FirstAt,
	}
	var wg sync.WaitGroup
	for _, ch := range channels {
		if !meetsSeverity(ch.MinSeverity, alert.Severity) {
			continue
		}
		wg.Add(1)
		go func(ch *model.NotifyChannel) {
			defer wg.Done()
			sender, err := buildSender(ch)
			if err != nil {
				s.recordSend(alert.ID, ch, msg, model.SendStatusFail, err.Error())
				return
			}
			if err := sender.Send(msg); err != nil {
				s.recordSend(alert.ID, ch, msg, model.SendStatusFail, err.Error())
				return
			}
			s.recordSend(alert.ID, ch, msg, model.SendStatusOK, "")
		}(ch)
	}
	wg.Wait()
}

// ListRecords 发送记录列表
func (s *Service) ListRecords(alertID uint64, page, size int) ([]*model.NotifyRecord, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	q := s.db.Model(&model.NotifyRecord{})
	if alertID > 0 {
		q = q.Where("alert_id = ?", alertID)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []*model.NotifyRecord
	if err := q.Order("id DESC").Limit(size).Offset((page - 1) * size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (s *Service) recordSend(alertID uint64, ch *model.NotifyChannel, msg *notify.Message, status, errMsg string) {
	payload, _ := json.Marshal(msg)
	rec := &model.NotifyRecord{
		AlertID:   alertID,
		ChannelID: ch.ID,
		Channel:   ch.Name,
		Type:      ch.Type,
		Status:    status,
		Error:     truncate(errMsg, 500),
		Payload:   string(payload),
		SentAt:    time.Now(),
	}
	_ = s.db.Create(rec).Error
}

func buildSender(ch *model.NotifyChannel) (notify.Sender, error) {
	switch ch.Type {
	case model.ChannelTypeEmail:
		cfg := &email.Config{}
		if err := json.Unmarshal([]byte(ch.Config), cfg); err != nil {
			return nil, fmt.Errorf("解析邮件配置失败: %w", err)
		}
		return email.New(cfg), nil
	case model.ChannelTypeDingTalk:
		cfg := &dingtalk.Config{}
		if err := json.Unmarshal([]byte(ch.Config), cfg); err != nil {
			return nil, fmt.Errorf("解析钉钉配置失败: %w", err)
		}
		return dingtalk.New(cfg), nil
	case model.ChannelTypeWecom:
		cfg := &wecom.Config{}
		if err := json.Unmarshal([]byte(ch.Config), cfg); err != nil {
			return nil, fmt.Errorf("解析企业微信配置失败: %w", err)
		}
		return wecom.New(cfg), nil
	case model.ChannelTypeFeishu:
		cfg := &feishu.Config{}
		if err := json.Unmarshal([]byte(ch.Config), cfg); err != nil {
			return nil, fmt.Errorf("解析飞书配置失败: %w", err)
		}
		return feishu.New(cfg), nil
	case model.ChannelTypeWebhook:
		cfg := &webhook.Config{}
		if err := json.Unmarshal([]byte(ch.Config), cfg); err != nil {
			return nil, fmt.Errorf("解析 Webhook 配置失败: %w", err)
		}
		return webhook.New(cfg), nil
	case model.ChannelTypeSMS, model.ChannelTypeVoice:
		cfg := &sms.Config{}
		if err := json.Unmarshal([]byte(ch.Config), cfg); err != nil {
			return nil, fmt.Errorf("解析短信/语音配置失败: %w", err)
		}
		cfg.IsVoice = ch.Type == model.ChannelTypeVoice
		return sms.New(cfg), nil
	default:
		return nil, fmt.Errorf("不支持的通道类型: %s", ch.Type)
	}
}

func validateConfig(typ, cfg string) error {
	if cfg == "" {
		return errors.New("config 不能为空")
	}
	switch typ {
	case model.ChannelTypeEmail:
		v := &email.Config{}
		if err := json.Unmarshal([]byte(cfg), v); err != nil {
			return fmt.Errorf("config 不是合法 JSON: %w", err)
		}
		if v.Host == "" || v.From == "" || len(v.To) == 0 {
			return errors.New("邮件配置缺少 host/from/to")
		}
	case model.ChannelTypeDingTalk:
		v := &dingtalk.Config{}
		if err := json.Unmarshal([]byte(cfg), v); err != nil {
			return fmt.Errorf("config 不是合法 JSON: %w", err)
		}
		if v.Webhook == "" {
			return errors.New("钉钉 webhook 不能为空")
		}
	case model.ChannelTypeWecom:
		v := &wecom.Config{}
		if err := json.Unmarshal([]byte(cfg), v); err != nil {
			return fmt.Errorf("config 不是合法 JSON: %w", err)
		}
		if v.Webhook == "" {
			return errors.New("企业微信 webhook 不能为空")
		}
	case model.ChannelTypeFeishu:
		v := &feishu.Config{}
		if err := json.Unmarshal([]byte(cfg), v); err != nil {
			return fmt.Errorf("config 不是合法 JSON: %w", err)
		}
		if v.Webhook == "" {
			return errors.New("飞书 webhook 不能为空")
		}
	case model.ChannelTypeWebhook:
		v := &webhook.Config{}
		if err := json.Unmarshal([]byte(cfg), v); err != nil {
			return fmt.Errorf("config 不是合法 JSON: %w", err)
		}
		if v.URL == "" {
			return errors.New("Webhook URL 不能为空")
		}
	case model.ChannelTypeSMS, model.ChannelTypeVoice:
		v := &sms.Config{}
		if err := json.Unmarshal([]byte(cfg), v); err != nil {
			return fmt.Errorf("config 不是合法 JSON: %w", err)
		}
		if v.URL == "" {
			return errors.New("URL 不能为空")
		}
		if len(v.Phones) == 0 {
			return errors.New("接收手机号不能为空")
		}
	default:
		return fmt.Errorf("暂未支持的通道类型: %s", typ)
	}
	return nil
}

// 严重级别权重
var severityWeight = map[string]int{
	model.SeverityInfo:     1,
	model.SeverityWarning:  2,
	model.SeverityCritical: 3,
}

func meetsSeverity(min, current string) bool {
	if min == "" {
		min = model.SeverityWarning
	}
	return severityWeight[strings.ToLower(current)] >= severityWeight[strings.ToLower(min)]
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}
