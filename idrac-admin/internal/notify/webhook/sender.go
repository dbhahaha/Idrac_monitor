package webhook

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

// Config 通用 Webhook
type Config struct {
	URL     string            `json:"url"`
	Method  string            `json:"method"`  // 默认 POST
	Headers map[string]string `json:"headers"` // 自定义 header
}

type Sender struct {
	cfg  *Config
	http *http.Client
}

func New(cfg *Config) *Sender {
	return &Sender{cfg: cfg, http: &http.Client{Timeout: 10 * time.Second}}
}

func (s *Sender) Send(msg *notify.Message) error {
	if s.cfg == nil || s.cfg.URL == "" {
		return errors.New("Webhook URL 未配置")
	}
	method := strings.ToUpper(s.cfg.Method)
	if method == "" {
		method = http.MethodPost
	}
	raw, _ := json.Marshal(msg)
	req, err := http.NewRequest(method, s.cfg.URL, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range s.cfg.Headers {
		req.Header.Set(k, v)
	}
	resp, err := s.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return fmt.Errorf("webhook %d: %s", resp.StatusCode, string(data))
	}
	return nil
}
