package model

// AuditLog 操作审计日志
type AuditLog struct {
	BaseModel
	UserID    uint64 `gorm:"index" json:"user_id"`
	Username  string `gorm:"size:64;index" json:"username"`
	Method    string `gorm:"size:8;index" json:"method"`
	Path      string `gorm:"size:256;index" json:"path"`
	Query     string `gorm:"size:512" json:"query"`
	Body      string `gorm:"type:text" json:"body"`
	Status    int    `gorm:"index" json:"status"`
	IP        string `gorm:"size:64" json:"ip"`
	UserAgent string `gorm:"size:256" json:"user_agent"`
	Latency   int64  `json:"latency_ms"`
	Action    string `gorm:"size:64;index" json:"action"`
	Error     string `gorm:"size:512" json:"error"`
}

func (AuditLog) TableName() string { return "audit_logs" }
