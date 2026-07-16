package middleware

import (
	"bytes"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/sahintoplusms/backend/internal/models"
)

type auditResponseWriter struct {
	gin.ResponseWriter
	body       *bytes.Buffer
	statusCode int
	written    bool
}

func (w *auditResponseWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *auditResponseWriter) WriteHeader(code int) {
	w.statusCode = code
	w.written = true
	w.ResponseWriter.WriteHeader(code)
}

func (w *auditResponseWriter) Status() int {
	if w.written {
		return w.statusCode
	}
	return w.ResponseWriter.Status()
}

func AuditMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		if method != "POST" && method != "PUT" && method != "DELETE" && method != "PATCH" {
			c.Next()
			return
		}

		rw := &auditResponseWriter{
			ResponseWriter: c.Writer,
			body:           bytes.NewBufferString(""),
			statusCode:     http.StatusOK,
		}
		c.Writer = rw

		start := time.Now()
		c.Next()
		latency := time.Since(start)

		userID, _ := c.Get("user_id")

		var uid uint
		if id, ok := userID.(uint); ok {
			uid = id
		}

		resourceID := c.Param("id")

		details := rw.body.String()
		if len(details) > 1000 {
			details = details[:1000]
		}

		status := "success"
		if rw.statusCode >= 400 {
			status = "error"
		}

		auditLog := models.AuditLog{
			UserID:     uid,
			Action:     method,
			Resource:   c.FullPath(),
			ResourceID: resourceID,
			Details:    details,
			IPAddress:  c.ClientIP(),
			UserAgent:  c.Request.UserAgent(),
			Status:     status,
			CreatedAt:  time.Now(),
		}

		go func() {
			db.Create(&auditLog)
		}()

		_ = latency
	}
}
