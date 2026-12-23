package handler

import (
	"gin_framework/config"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// RecoveryHandler 异常处理中间件
func RecoveryHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				config.Logger.Info("panic", zap.Any("error", err))
				c.JSON(http.StatusInternalServerError, gin.H{
					"code": 500,
					"data": nil,
				})
				c.Abort()
			}
		}()
		c.Next()
	}
}
