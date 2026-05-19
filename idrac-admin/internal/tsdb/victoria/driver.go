package victoria

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/idrac/idrac-admin/internal/tsdb"
)

// Driver VictoriaMetrics 驱动
//
// 写入：POST  $BaseURL/write?precision=ms   (InfluxDB line protocol，VM 原生兼容)
// 查询：GET   $BaseURL/api/v1/query_range  (Prometheus 兼容)
//
// 度量名：idrac_${metric}{server_id="123"[,k=v...]}
type Driver struct {
	cfg  *Config
	http *http.Client
}

type Config struct {
	BaseURL  string `mapstructure:"base_url" json:"base_url"`
	Username string `mapstructure:"username" json:"username"`
	Password string `mapstructure:"password" json:"password"`
	Timeout  int    `mapstructure:"timeout"  json:"timeout"`
	Step     int    `mapstructure:"step"     json:"step"` // 查询步长（秒），默认 60
}

func New(cfg *Config) (*Driver, error) {
	if cfg == nil || cfg.BaseURL == "" {
		return nil, errors.New("VictoriaMetrics: base_url 未配置")
	}
	to := cfg.Timeout
	if to <= 0 {
		to = 10
	}
	return &Driver{
		cfg:  cfg,
		http: &http.Client{Timeout: time.Duration(to) * time.Second},
	}, nil
}

func (d *Driver) Name() string { return "victoria" }

func (d *Driver) Write(ctx context.Context, samples []tsdb.Sample) error {
	if len(samples) == 0 {
		return nil
	}
	buf := bytes.NewBuffer(nil)
	for _, s := range samples {
		buf.WriteString("idrac_")
		buf.WriteString(sanitize(s.Metric))
		buf.WriteString(",server_id=")
		buf.WriteString(strconv.FormatUint(s.ServerID, 10))
		for k, v := range s.Labels {
			buf.WriteByte(',')
			buf.WriteString(sanitize(k))
			buf.WriteByte('=')
			buf.WriteString(escapeTag(v))
		}
		buf.WriteString(" value=")
		buf.WriteString(strconv.FormatFloat(s.Value, 'f', -1, 64))
		ts := s.At
		if ts.IsZero() {
			ts = time.Now()
		}
		buf.WriteByte(' ')
		buf.WriteString(strconv.FormatInt(ts.UnixMilli(), 10))
		buf.WriteByte('\n')
	}
	u := strings.TrimRight(d.cfg.BaseURL, "/") + "/write?precision=ms"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, buf)
	if err != nil {
		return err
	}
	if d.cfg.Username != "" {
		req.SetBasicAuth(d.cfg.Username, d.cfg.Password)
	}
	req.Header.Set("Content-Type", "text/plain")
	resp, err := d.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("VM write %d: %s", resp.StatusCode, string(body))
	}
	return nil
}

func (d *Driver) Query(ctx context.Context, q tsdb.Query) ([]tsdb.Point, error) {
	step := d.cfg.Step
	if step <= 0 {
		step = 60
	}
	from := q.From.Unix()
	to := q.To.Unix()
	if to <= from {
		to = from + 1
	}
	expr := fmt.Sprintf(`idrac_%s{server_id="%d"}`, sanitize(q.Metric), q.ServerID)
	values := url.Values{}
	values.Set("query", expr)
	values.Set("start", strconv.FormatInt(from, 10))
	values.Set("end", strconv.FormatInt(to, 10))
	values.Set("step", strconv.Itoa(step))
	u := strings.TrimRight(d.cfg.BaseURL, "/") + "/api/v1/query_range?" + values.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	if d.cfg.Username != "" {
		req.SetBasicAuth(d.cfg.Username, d.cfg.Password)
	}
	resp, err := d.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("VM query %d: %s", resp.StatusCode, string(body))
	}
	var r struct {
		Status string `json:"status"`
		Data   struct {
			ResultType string `json:"resultType"`
			Result     []struct {
				Metric map[string]string `json:"metric"`
				Values [][]interface{}   `json:"values"`
			} `json:"result"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, err
	}
	if r.Status != "success" {
		return nil, fmt.Errorf("VM query unsuccess: %s", r.Status)
	}
	pts := []tsdb.Point{}
	if len(r.Data.Result) == 0 {
		return pts, nil
	}
	// 多 series 取首条（同一 server_id+metric 通常唯一）
	for _, vv := range r.Data.Result[0].Values {
		if len(vv) < 2 {
			continue
		}
		tsFloat, _ := vv[0].(float64)
		valStr, _ := vv[1].(string)
		val, _ := strconv.ParseFloat(valStr, 64)
		pts = append(pts, tsdb.Point{
			T:     int64(tsFloat * 1000),
			Value: val,
		})
	}
	limit := q.Limit
	if limit > 0 && len(pts) > limit {
		// 等距下采样
		stride := len(pts) / limit
		if stride < 1 {
			stride = 1
		}
		out := make([]tsdb.Point, 0, limit)
		for i := 0; i < len(pts); i += stride {
			out = append(out, pts[i])
		}
		pts = out
	}
	return pts, nil
}

func sanitize(s string) string {
	if s == "" {
		return "unknown"
	}
	b := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '_':
			b = append(b, c)
		default:
			b = append(b, '_')
		}
	}
	return string(b)
}

func escapeTag(s string) string {
	s = strings.ReplaceAll(s, ",", `\,`)
	s = strings.ReplaceAll(s, "=", `\=`)
	s = strings.ReplaceAll(s, " ", `\ `)
	return s
}
