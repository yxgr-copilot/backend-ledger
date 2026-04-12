// internal/api/middleware/logger.go
// 日志中间件
// 记录每个HTTP请求的基本信息
package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger 日志中间件
// 记录请求方法、路径、状态码、耗时等信息
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 记录请求开始时间
		start := time.Now()

		// 处理请求
		c.Next()

		// 计算耗时
		duration := time.Since(start)

		// 打印日志（后续可替换为zap）
		// 格式: [METHOD] PATH STATUS DURATION
		status := c.Writer.Status()
		statusText := http.StatusText(status)
		fmt.Fprintf(gin.DefaultWriter, "[%s] %s %d %s %s\n",
			c.Request.Method,
			c.Request.URL.Path,
			status,
			statusText,
			duration.String(),
		)
	}
}
