package serve

import (
	"fmt"
	"gin_framework/api/controller/user"
	"gin_framework/config"
	"gin_framework/handler"
	"net/http"

	"github.com/gin-gonic/gin"
)

// StartSever 启动http服务
func StartSever() {
	if config.Conf.Mode == "pro" {
		gin.SetMode(gin.ReleaseMode)
	}
	server := gin.New()

	/*------中间件--------*/
	// 请求日志记录
	server.Use(handler.LogRecordHandler())
	// 异常处理
	server.Use(handler.RecoveryHandler())

	server.POST("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "ping success",
		})
	})
	// 注册路由
	// 注册用户模块
	user.InitUserController(server)

	err := http.ListenAndServe(":"+config.Conf.Port, server)
	if err != nil {
		fmt.Printf("服务启动失败: %s", err)
		return
	}
}
