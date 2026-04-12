// internal/api/middleware/auth.go
// JWT认证中间件
// 验证请求头中的Bearer Token，解析用户信息注入到上下文
package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/ledger-app/backend/internal/pkg/jwt"
	"github.com/ledger-app/backend/internal/pkg/response"
)

// Auth JWT认证中间件
// 从Authorization头中提取Token并验证
// 验证通过后将userID注入到gin.Context中，供后续处理器使用
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取Authorization头
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Unauthorized(c, "请提供认证Token")
			c.Abort() // 终止后续处理
			return
		}

		// 检查Bearer前缀
		// 格式: Bearer <token>
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Unauthorized(c, "Token格式错误，应为: Bearer <token>")
			c.Abort()
			return
		}

		tokenString := parts[1]

		// 解析并验证Token
		claims, err := jwt.ParseToken(tokenString)
		if err != nil {
			response.Unauthorized(c, "Token无效或已过期")
			c.Abort()
			return
		}

		// 将用户信息注入上下文
		// 后续处理器通过 c.GetUint("userID") 获取
		c.Set("userID", claims.UserID)
		c.Set("userEmail", claims.Email)

		// 继续处理请求
		c.Next()
	}
}
