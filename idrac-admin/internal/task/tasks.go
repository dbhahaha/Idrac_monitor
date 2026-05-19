package task

import (
	"encoding/json"

	"github.com/hibiken/asynq"
)

const (
	TypeConnCheck    = "server:conn_check"
	TypeCollectBasic = "server:collect_basic"
	TypeCollectFull  = "server:collect_full"
	TypeScheduleAll  = "schedule:all"
)

type ConnCheckPayload struct {
	ServerID uint64 `json:"server_id"`
}

func NewConnCheck(serverID uint64) (*asynq.Task, error) {
	b, err := json.Marshal(ConnCheckPayload{ServerID: serverID})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeConnCheck, b, asynq.MaxRetry(3)), nil
}

type CollectBasicPayload struct {
	ServerID uint64 `json:"server_id"`
}

func NewCollectBasic(serverID uint64) (*asynq.Task, error) {
	b, err := json.Marshal(CollectBasicPayload{ServerID: serverID})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeCollectBasic, b, asynq.MaxRetry(2)), nil
}

type CollectFullPayload struct {
	ServerID uint64 `json:"server_id"`
}

func NewCollectFull(serverID uint64) (*asynq.Task, error) {
	b, err := json.Marshal(CollectFullPayload{ServerID: serverID})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeCollectFull, b, asynq.MaxRetry(2)), nil
}

// ScheduleAllPayload 巡检调度任务（向所有服务器派发子任务）
type ScheduleAllPayload struct {
	Kind string `json:"kind"` // "conn" / "full"
}

func NewScheduleAll(kind string) (*asynq.Task, error) {
	b, err := json.Marshal(ScheduleAllPayload{Kind: kind})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeScheduleAll, b, asynq.MaxRetry(1)), nil
}
