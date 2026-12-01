package routes

import (
	"net/http"
	"web_app/logger"

	"github.com/gin-gonic/gin"
)

// 注册路由
func Setup() *gin.Engine {
	r := gin.New()
	//注册日志中间件	// 注册异常恢复中间件
	r.Use(logger.GinLogger(), logger.GinRecovery(true))
	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "hello world")
	})
	return r
}
