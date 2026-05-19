package rule

import (
	"errors"
	"fmt"
	"strings"

	"github.com/idrac/idrac-admin/internal/model"
	alertsvc "github.com/idrac/idrac-admin/internal/service/alert"
	"gorm.io/gorm"
)

// SensorReading 规则引擎接受的输入（解耦 collector 包）
type SensorReading struct {
	Name    string
	Type    string
	Reading float64
	Unit    string
	Status  string
}

// SystemHealth 系统健康
type SystemHealth struct {
	Health string
}

type Service struct {
	db       *gorm.DB
	alertSvc *alertsvc.Service
}

func New(db *gorm.DB, alertSvc *alertsvc.Service) *Service {
	return &Service{db: db, alertSvc: alertSvc}
}

func (s *Service) List(page, size int) ([]*model.AlertRule, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 {
		size = 50
	}
	var total int64
	if err := s.db.Model(&model.AlertRule{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []*model.AlertRule
	if err := s.db.Order("id ASC").Limit(size).Offset((page - 1) * size).
		Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (s *Service) GetByID(id uint64) (*model.AlertRule, error) {
	var r model.AlertRule
	if err := s.db.First(&r, id).Error; err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Service) Create(in *model.AlertRule) error {
	if in.Name == "" || in.Target == "" {
		return errors.New("name 与 target 不能为空")
	}
	if in.Severity == "" {
		in.Severity = model.SeverityWarning
	}
	return s.db.Create(in).Error
}

func (s *Service) Update(id uint64, in *model.AlertRule) error {
	return s.db.Model(&model.AlertRule{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"name":         in.Name,
			"enabled":      in.Enabled,
			"target":       in.Target,
			"sensor_name":  in.SensorName,
			"op":           in.Op,
			"threshold":    in.Threshold,
			"status_eq":    in.StatusEq,
			"severity":     in.Severity,
			"brand_filter": in.BrandFilter,
			"tags_filter":  in.TagsFilter,
			"remark":       in.Remark,
		}).Error
}

func (s *Service) Delete(id uint64) error {
	return s.db.Delete(&model.AlertRule{}, id).Error
}

// 对外评估接口

// EvalSensors 评估传感器规则；对触发的规则产生告警
func (s *Service) EvalSensors(srv *model.Server, sensors []SensorReading) []*model.Alert {
	rules, err := s.enabled()
	if err != nil {
		return nil
	}
	out := make([]*model.Alert, 0)
	for _, r := range rules {
		if !matchFilter(r, srv) {
			continue
		}
		if r.Target != model.RuleTargetTemperature && r.Target != model.RuleTargetFan && r.Target != model.RuleTargetPower {
			continue
		}
		for _, sn := range sensors {
			if !typeMatch(r.Target, sn.Type) {
				continue
			}
			if r.SensorName != "" && !strings.Contains(strings.ToLower(sn.Name), strings.ToLower(r.SensorName)) {
				continue
			}
			if !compare(sn.Reading, r.Op, r.Threshold) {
				continue
			}
			alert := s.fire(r, srv,
				fmt.Sprintf("传感器告警：%s", sn.Name),
				fmt.Sprintf("%s (%s) %s %s %v %s",
					sn.Name, sn.Type, opSymbol(r.Op),
					formatFloat(r.Threshold), sn.Reading, sn.Unit))
			if alert != nil {
				out = append(out, alert)
			}
		}
	}
	return out
}

// EvalHealth 评估健康状态规则
func (s *Service) EvalHealth(srv *model.Server, sys *SystemHealth) []*model.Alert {
	if sys == nil {
		return nil
	}
	rules, err := s.enabled()
	if err != nil {
		return nil
	}
	out := make([]*model.Alert, 0)
	for _, r := range rules {
		if r.Target != model.RuleTargetHealth {
			continue
		}
		if !matchFilter(r, srv) {
			continue
		}
		if r.StatusEq == "" {
			continue
		}
		if strings.EqualFold(sys.Health, r.StatusEq) {
			alert := s.fire(r, srv, "整机健康异常",
				fmt.Sprintf("整机健康状态 = %s", sys.Health))
			if alert != nil {
				out = append(out, alert)
			}
		}
	}
	return out
}

func (s *Service) enabled() ([]*model.AlertRule, error) {
	var rs []*model.AlertRule
	err := s.db.Where("enabled = ?", true).Find(&rs).Error
	return rs, err
}

func (s *Service) fire(r *model.AlertRule, srv *model.Server, title, msg string) *model.Alert {
	in := &alertsvc.FireInput{
		TenantID: srv.TenantID,
		ServerID: srv.ID,
		BMCIP:    srv.BMCIP,
		Hostname: srv.Hostname,
		Source:   model.AlertSourceSensor,
		Severity: r.Severity,
		Title:    fmt.Sprintf("[%s] %s", r.Name, title),
		Message:  msg,
	}
	a, isNew, err := s.alertSvc.Fire(in)
	if err != nil || !isNew {
		return nil
	}
	return a
}

func matchFilter(r *model.AlertRule, srv *model.Server) bool {
	if r.BrandFilter != "" && !strings.EqualFold(r.BrandFilter, srv.Brand) {
		return false
	}
	if r.TagsFilter != "" {
		tags := splitCSV(srv.Tags)
		req := splitCSV(r.TagsFilter)
		for _, t := range req {
			if !contains(tags, t) {
				return false
			}
		}
	}
	return true
}

func typeMatch(target, t string) bool {
	t = strings.ToLower(t)
	switch target {
	case model.RuleTargetTemperature:
		return t == "temperature"
	case model.RuleTargetFan:
		return t == "fan"
	case model.RuleTargetPower:
		return t == "power" || t == "voltage"
	}
	return false
}

func compare(v float64, op string, t float64) bool {
	switch op {
	case model.RuleOpGT:
		return v > t
	case model.RuleOpGTE:
		return v >= t
	case model.RuleOpLT:
		return v < t
	case model.RuleOpLTE:
		return v <= t
	case model.RuleOpEQ:
		return v == t
	case model.RuleOpNE:
		return v != t
	}
	return false
}

func opSymbol(op string) string {
	return map[string]string{
		model.RuleOpGT: ">", model.RuleOpGTE: ">=",
		model.RuleOpLT: "<", model.RuleOpLTE: "<=",
		model.RuleOpEQ: "=", model.RuleOpNE: "!=",
	}[op]
}

func splitCSV(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func contains(arr []string, s string) bool {
	for _, a := range arr {
		if strings.EqualFold(a, s) {
			return true
		}
	}
	return false
}

func formatFloat(v float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.3f", v), "0"), ".")
}
