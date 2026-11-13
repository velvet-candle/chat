// Package middleware: middleware Gin dùng chung.
package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"

	"top1logic/chat/internal/adapter/in/http/convert"
)

// RequestLog ghi method, path, status, thời gian xử lý của mỗi request.
func RequestLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		if c.Request.URL.Path == "/health" { // healthcheck của compose gọi mỗi 5 giây, không ghi log
			return
		}
		slog.Info("http", "method", c.Request.Method, "path", c.Request.URL.Path,
			"status", c.Writer.Status(), "dur", time.Since(start))
	}
}

// ParamError: lỗi parse tham số (thiếu symbol, sai kiểu…) trả đúng schema Error của contract.
func ParamError(c *gin.Context, err error, status int) {
	c.JSON(status, convert.Error(err.Error()))
}
