// internal/api/middleware/cors.go
// 跨域中间件
// 处理CORS预检请求和跨域响应头
package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// CORS 跨域资源共享中间件
// 允许iOS App和浏览器前端访问API
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 允许的来源（生产环境应限制为具体域名）
		c.Header("Access-Control-Allow-Origin", "*")

		// 允许的HTTP方法
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		// 允许的请求头
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization, X-Requested-With")

		// 预检请求缓存时间（秒）
		c.Header("Access-Control-Max-Age", "86400")

		// 处理预检请求（OPTIONS方法）
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
