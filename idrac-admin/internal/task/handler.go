package task

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/idrac/idrac-admin/internal/model"
	alertsvc "github.com/idrac/idrac-admin/internal/service/alert"
	connsvc "github.com/idrac/idrac-admin/internal/service/connchecker"
	hwsvc "github.com/idrac/idrac-admin/internal/service/hardware"
	notifysvc "github.com/idrac/idrac-admin/internal/service/notify"
	rulesvc "github.com/idrac/idrac-admin/internal/service/rule"
	srvsvc "github.com/idrac/idrac-admin/internal/service/server"
)

// Handler 任务执行器
type Handler struct {
	srvSvc    *srvsvc.Service
	connSvc   *connsvc.Service
	hwSvc     *hwsvc.Service
	alertSvc  *alertsvc.Service
	notifySvc *notifysvc.Service
	ruleSvc   *rulesvc.Service
	enqueuer  *asynq.Client
}

func NewHandler(
	srvSvc *srvsvc.Service,
	connSvc *connsvc.Service,
	hwSvc *hwsvc.Service,
	alertSvc *alertsvc.Service,
	notifySvc *notifysvc.Service,
	ruleSvc *rulesvc.Service,
	enqueuer *asynq.Client,
) *Handler {
	return &Handler{
		srvSvc:    srvSvc,
		connSvc:   connSvc,
		hwSvc:     hwSvc,
		alertSvc:  alertSvc,
		notifySvc: notifySvc,
		ruleSvc:   ruleSvc,
		enqueuer:  enqueuer,
	}
}

// Register 注册到 asynq.ServeMux
func (h *Handler) Register(mux *asynq.ServeMux) {
	mux.HandleFunc(TypeConnCheck, h.handleConnCheck)
	mux.HandleFunc(TypeCollectBasic, h.handleCollectBasic)
	mux.HandleFunc(TypeCollectFull, h.handleCollectFull)
	mux.HandleFunc(TypeScheduleAll, h.handleScheduleAll)
}

func (h *Handler) handleConnCheck(ctx context.Context, t *asynq.Task) error {
	var p ConnCheckPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("decode payload: %w", err)
	}
	res, err := h.connSvc.CheckAndPersist(ctx, p.ServerID)
	if err != nil {
		return err
	}
	srv, err := h.srvSvc.GetByID(p.ServerID)
	if err != nil {
		return err
	}

	// 失败 → 触发"BMC 不可达"告警；成功 → 解除
	fpInput := &alertsvc.FireInput{
		TenantID: srv.TenantID,
		ServerID: srv.ID,
		BMCIP:    srv.BMCIP,
		Hostname: srv.Hostname,
		Source:   model.AlertSourceConn,
		Title:    "BMC 不可达",
	}
	fp := alertsvc.Fingerprint(fpInput)

	if !(res.Reachable && (res.Authed || res.Protocol == "ipmi") && res.Error == "") {
		fpInput.Severity = model.SeverityCritical
		fpInput.Message = res.Error
		if fpInput.Message == "" {
			fpInput.Message = "BMC 连通性检查失败"
		}
		alert, isNew, err := h.alertSvc.Fire(fpInput)
		if err == nil && alert != nil && isNew {
			h.notifySvc.Dispatch(alert)
		}
	} else {
		_ = h.alertSvc.ResolveByFingerprint(fp, model.AlertSourceConn)
	}
	return nil
}

func (h *Handler) handleCollectBasic(ctx context.Context, t *asynq.Task) error {
	var p CollectBasicPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return err
	}
	dctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	_, err := h.connSvc.CheckAndPersist(dctx, p.ServerID)
	return err
}

// handleCollectFull 完整采集 + 规则评估
func (h *Handler) handleCollectFull(ctx context.Context, t *asynq.Task) error {
	var p CollectFullPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return err
	}
	dctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	res, err := h.hwSvc.Collect(dctx, p.ServerID)
	if err != nil {
		return err
	}

	// 规则评估
	srv, err := h.srvSvc.GetByID(p.ServerID)
	if err != nil || srv == nil {
		return err
	}
	sensors, _ := h.hwSvc.ListSensors(p.ServerID)
	if len(sensors) > 0 {
		raw := make([]rulesvc.SensorReading, 0, len(sensors))
		for _, s2 := range sensors {
			raw = append(raw, rulesvc.SensorReading{
				Name: s2.Name, Type: s2.Type,
				Reading: s2.Reading, Unit: s2.Unit, Status: s2.Status,
			})
		}
		alerts := h.ruleSvc.EvalSensors(srv, raw)
		for _, a := range alerts {
			h.notifySvc.Dispatch(a)
		}
	}
	if res.System != nil {
		alerts := h.ruleSvc.EvalHealth(srv, &rulesvc.SystemHealth{Health: res.System.Health})
		for _, a := range alerts {
			h.notifySvc.Dispatch(a)
		}
	}
	return nil
}

// handleScheduleAll 把巡检任务派发给所有服务器
func (h *Handler) handleScheduleAll(ctx context.Context, t *asynq.Task) error {
	var p ScheduleAllPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return err
	}
	list, err := h.srvSvc.ListAll()
	if err != nil {
		return err
	}
	for _, s := range list {
		if p.Kind == "full" && s.ConnStatus == model.ConnStatusOK {
			// 只对在线机器做完整采集
			t, _ := NewCollectFull(s.ID)
			_, _ = h.enqueuer.Enqueue(t)
		} else {
			t, _ := NewConnCheck(s.ID)
			_, _ = h.enqueuer.Enqueue(t)
		}
	}
	return nil
}

