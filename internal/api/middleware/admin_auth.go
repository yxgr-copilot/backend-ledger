// internal/api/middleware/admin_auth.go
// 管理员认证中间件
// 验证管理员JWT Token，并检查权限
package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/ledger-app/backend/internal/pkg/jwt"
	"github.com/ledger-app/backend/internal/pkg/response"
	"github.com/ledger-app/backend/internal/repository"
)

// AdminAuth 管理员认证中间件
// 验证JWT Token，将管理员ID和权限注入上下文
func AdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取Authorization头
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Unauthorized(c, "请提供管理员Token")
			c.Abort()
			return
		}

		// 解析Bearer Token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Unauthorized(c, "Token格式错误")
			c.Abort()
			return
		}

		// 验证Token
		claims, err := jwt.ParseToken(parts[1])
		if err != nil {
			response.Unauthorized(c, "Token无效或已过期")
			c.Abort()
			return
		}

		// 查询管理员权限
		adminRepo := repository.NewAdminRepository()
		permCodes, _ := adminRepo.GetAdminPermissions(claims.UserID)
		roleCodes, _ := adminRepo.GetAdminRoleCodes(claims.UserID)

		// 注入上下文
		c.Set("adminID", claims.UserID)
		c.Set("adminUsername", claims.Email) // JWT里存的是username
		c.Set("adminPermissions", permCodes)
		c.Set("adminRoles", roleCodes)

		c.Next()
	}
}

// RequirePermission 权限检查中间件
// 检查管理员是否拥有指定权限，超级管理员跳过检查
func RequirePermission(code string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roles, _ := c.Get("adminRoles")
		roleList, _ := roles.([]string)

		// 超级管理员跳过权限检查
		for _, r := range roleList {
			if r == "super_admin" {
				c.Next()
				return
			}
		}

		// 检查权限
		perms, _ := c.Get("adminPermissions")
		permList, _ := perms.([]string)
		for _, p := range permList {
			if p == code {
				c.Next()
				return
			}
		}

		response.Forbidden(c, "无权限执行此操作")
		c.Abort()
	}
}
