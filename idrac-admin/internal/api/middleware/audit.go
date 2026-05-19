package middleware

import (
	"bytes"
	"io"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/idrac/idrac-admin/internal/model"
	auditsvc "github.com/idrac/idrac-admin/internal/service/audit"
)

// AuditWriter 用于截获响应错误（可选）
type AuditWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w AuditWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// Audit 仅记录写操作（POST/PUT/DELETE/PATCH）
func Audit(svc *auditsvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		// 只审计写操作
		if method == "GET" || method == "OPTIONS" || method == "HEAD" {
			c.Next()
			return
		}
		// 排除登录请求避免存明文密码
		if strings.HasSuffix(c.Request.URL.Path, "/auth/login") {
			c.Next()
			return
		}

		start := time.Now()

		// 预读 Body 用于审计。经 Vite 等 dev 代理转发时，部分环境下 ReadAll 会一直等 body 流，
		// 导致卡在审计、前端 60s 超时（见 io.ReadAll 阻塞）。创建服务器接口跳过预读，由 Handler 自行 BindJSON。
		// 批量导入为 multipart/form-data，预读会截断/破坏 body，导致 Gin FormFile 取不到 file。
		const createServerPath = "/api/v1/servers"
		const importServersPath = "/api/v1/servers/import"
		skipBodyPreload := method == "POST" &&
			(c.Request.URL.Path == createServerPath || c.Request.URL.Path == importServersPath)

		var bodyStr string
		if skipBodyPreload {
			if strings.HasSuffix(c.Request.URL.Path, "/servers/import") {
				bodyStr = "(omitted: multipart import body not pre-read for audit)"
			} else {
				bodyStr = "(omitted: create_server body not pre-read for audit)"
			}
		} else if c.Request.Body != nil {
			buf, _ := io.ReadAll(io.LimitReader(c.Request.Body, 4096))
			c.Request.Body = io.NopCloser(bytes.NewReader(buf))
			bodyStr = string(buf)
			bodyStr = maskPassword(bodyStr)
		}

		w := &AuditWriter{ResponseWriter: c.Writer, body: bytes.NewBuffer(nil)}
		c.Writer = w

		c.Next()
		uid, _ := c.Get(CtxUserID)
		uname, _ := c.Get(CtxUsername)
		log := &model.AuditLog{
			Method:    method,
			Path:      c.Request.URL.Path,
			Query:     c.Request.URL.RawQuery,
			Body:      bodyStr,
			Status:    c.Writer.Status(),
			IP:        c.ClientIP(),
			UserAgent: c.GetHeader("User-Agent"),
			Latency:   time.Since(start).Milliseconds(),
			Action:    inferAction(method, c.Request.URL.Path),
		}
		if v, ok := uid.(uint64); ok {
			log.UserID = v
		}
		if v, ok := uname.(string); ok {
			log.Username = v
		}
		if c.Writer.Status() >= 400 {
			log.Error = truncate(w.body.String(), 480)
		}
		// 异步落库，避免审计写库慢或锁等待拖住 HTTP 响应（前端易表现为一直 pending / 无提示）
		lg := *log
		go func() { _ = svc.Save(&lg) }()
	}
}

func maskPassword(s string) string {
	// 简单替换 "password":"xxx" → "password":"***"
	for _, key := range []string{`"password":"`, `"passwd":"`} {
		for {
			i := strings.Index(s, key)
			if i < 0 {
				break
			}
			start := i + len(key)
			end := strings.Index(s[start:], `"`)
			if end < 0 {
				break
			}
			s = s[:start] + "***" + s[start+end:]
		}
	}
	return s
}

func inferAction(method, path string) string {
	p := strings.ToLower(path)
	switch {
	case strings.Contains(p, "/servers/") && strings.Contains(p, "/power"):
		return "power_control"
	case strings.Contains(p, "/servers/import"):
		return "import"
	case strings.Contains(p, "/servers") && method == "POST":
		return "create_server"
	case strings.Contains(p, "/servers") && method == "DELETE":
		return "delete_server"
	case strings.Contains(p, "/servers") && (method == "PUT" || method == "PATCH"):
		return "update_server"
	case strings.Contains(p, "/users") && method == "POST":
		return "create_user"
	case strings.Contains(p, "/users") && method == "DELETE":
		return "delete_user"
	case strings.Contains(p, "/auth/change-password"):
		return "change_password"
	case strings.Contains(p, "/notify-channels") && method == "POST":
		return "create_channel"
	case strings.Contains(p, "/alerts") && strings.Contains(p, "/ack"):
		return "ack_alert"
	case strings.Contains(p, "/alerts") && strings.Contains(p, "/resolve"):
		return "resolve_alert"
	case strings.Contains(p, "/racks/") && strings.Contains(p, "/assign"):
		return "rack_assign"
	}
	return method + " " + path
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
