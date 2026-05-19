package notify

import "time"

// Message 用于发送的统一消息体
type Message struct {
	AlertID   uint64
	Title     string
	Severity  string
	Hostname  string
	BMCIP     string
	Message   string
	OccurAt   time.Time
}

// Sender 通道发送接口
type Sender interface {
	Send(msg *Message) error
}
