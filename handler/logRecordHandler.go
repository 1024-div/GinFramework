package handler

import (
	"bytes"
	"gin_framework/config"
	"io"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// LogRecordHandler 记录日志中间件
func LogRecordHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		ct := c.ContentType()
		// 判断是否是 application/json
		if !strings.Contains(ct, "application/json") {
			c.Next()
			return
		}

		var buf bytes.Buffer
		// 分流：一边给业务继续读，一边存到 buffer
		tee := io.TeeReader(c.Request.Body, &buf)
		c.Request.Body = io.NopCloser(tee)

		c.Next()

		bodyStr := buf.String()
		config.Logger.Info("json request",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.String("json_body", bodyStr),
		)
	}
}
