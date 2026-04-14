// internal/api/router.go
// 路由定义模块
// 注册所有API路由和中间件
package api

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/ledger-app/backend/internal/api/handler"
	"github.com/ledger-app/backend/internal/api/middleware"
	_ "github.com/ledger-app/backend/docs" // swagger生成的docs包
)

// SetupRouter 初始化路由
// 注册所有API接口和中间件
func SetupRouter() *gin.Engine {
	// 创建Gin引擎
	// Default包含Logger和Recovery中间件
	r := gin.Default()

	// 注册全局中间件
	r.Use(middleware.CORS()) // 跨域处理

	// Swagger文档（仅debug模式启用）
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 创建各模块处理器
	userHandler := handler.NewUserHandler()
	recordHandler := handler.NewRecordHandler()
	categoryHandler := handler.NewCategoryHandler()
	budgetHandler := handler.NewBudgetHandler()
	statsHandler := handler.NewStatisticsHandler()
	adminHandler := handler.NewAdminHandler() // 管理后台处理器
	deviceHandler := handler.NewDeviceHandler() // 设备处理器
	adminUserHandler := handler.NewAdminUserHandler() // 管理后台用户管理
	adminRecordHandler := handler.NewAdminRecordHandler() // 管理后台记录管理
	adminCategoryHandler := handler.NewAdminCategoryHandler() // 管理后台分类管理
	adminDeviceHandler := handler.NewAdminDeviceHandler() // 管理后台设备管理

	// API v1 路由组
	v1 := r.Group("/api/v1")
	{
		// ========== 用户模块（公开接口）==========
		user := v1.Group("/user")
		{
			user.POST("/register", userHandler.Register)        // 邮箱注册
			user.POST("/login", userHandler.Login)              // 邮箱登录
			user.POST("/register/phone", userHandler.RegisterByPhone) // 手机号注册
			user.POST("/login/phone", userHandler.LoginByPhone)       // 手机号+密码登录
			user.POST("/login/sms", userHandler.LoginBySMS)           // 手机号+验证码登录
			user.POST("/sms/send", userHandler.SendSMS)               // 发送验证码
		}

		// ========== 设备接口（公开，客户端调用）==========
		device := v1.Group("/device")
		{
			device.POST("/init", deviceHandler.Init)          // 设备初始化
			device.POST("/heartbeat", deviceHandler.Heartbeat) // 心跳上报
		}

		// ========== 分类接口（公开，预设分类不需要登录）==========
		categoryPublic := v1.Group("/category")
		{
			categoryPublic.GET("", categoryHandler.GetAll) // 获取分类列表
		}

		// ========== 需要认证的接口 ==========
		authenticated := v1.Group("")
		authenticated.Use(middleware.Auth()) // 应用JWT认证中间件
		{
			// 用户模块（认证后）
			userAuth := authenticated.Group("/user")
			{
				userAuth.POST("/logout", userHandler.Logout)         // 登出
			userAuth.GET("/profile", userHandler.GetProfile)     // 获取用户信息
			userAuth.PUT("/profile", userHandler.UpdateProfile)  // 更新用户信息
			userAuth.POST("/bind/phone", userHandler.BindPhone)  // 绑定手机号
			userAuth.POST("/bind/email", userHandler.BindEmail)  // 绑定邮箱
			}

			// 记录模块
			record := authenticated.Group("/record")
			{
				record.POST("", recordHandler.Create)        // 创建记录
				record.GET("", recordHandler.List)           // 获取记录列表
				record.GET("/:id", recordHandler.Get)        // 获取单条记录
				record.PUT("/:id", recordHandler.Update)     // 更新记录
				record.DELETE("/:id", recordHandler.Delete)  // 删除记录
				record.POST("/sync", recordHandler.Sync)     // 批量同步
			}

			// 分类模块（写操作需要登录）
			category := authenticated.Group("/category")
			{
				category.POST("", categoryHandler.Create)         // 创建自定义分类
				category.PUT("/:id", categoryHandler.Update)      // 更新自定义分类
				category.DELETE("/:id", categoryHandler.Delete)   // 删除自定义分类
			}

			// 预算模块
			budget := authenticated.Group("/budget")
			{
				budget.POST("", budgetHandler.Create)        // 创建预算
				budget.GET("", budgetHandler.List)           // 获取预算列表
				budget.PUT("/:id", budgetHandler.Update)     // 更新预算
				budget.DELETE("/:id", budgetHandler.Delete)  // 删除预算
			}

			// 统计模块
			stats := authenticated.Group("/statistics")
			{
			stats.GET("/monthly", statsHandler.MonthlySummary)     // 月度汇总
			stats.GET("/category", statsHandler.CategoryBreakdown) // 分类占比
			stats.GET("/trend", statsHandler.Trend)                // 趋势数据
		}

		// ========== 管理后台接口（需要管理员认证）==========
		admin := v1.Group("/admin")
		{
			// 管理员登录（不需要认证）
			admin.POST("/login", adminHandler.Login)

			// 需要管理员认证的接口
			adminAuth := admin.Group("")
			adminAuth.Use(middleware.AdminAuth())
			{
				// 管理员信息
				adminAuth.GET("/profile", adminHandler.GetProfile)

				// 数据大盘
				adminAuth.GET("/dashboard", adminHandler.GetDashboard)
				adminAuth.GET("/dashboard/trend", adminHandler.GetDashboardTrend)
				adminAuth.GET("/dashboard/category", adminHandler.GetDashboardCategory)
				adminAuth.GET("/dashboard/device", adminHandler.GetDashboardDevice)
				adminAuth.GET("/dashboard/device/models", adminHandler.GetDeviceModels)

				// 角色和权限
				adminAuth.GET("/permission/list", adminHandler.GetPermissionList)
				adminAuth.GET("/role/list", adminHandler.GetRoleList)
				adminAuth.POST("/role", adminHandler.CreateRole)
				adminAuth.PUT("/role/:id", adminHandler.UpdateRole)
				adminAuth.DELETE("/role/:id", adminHandler.DeleteRole)

				// 管理员管理
				adminAuth.GET("/admin/list", adminHandler.GetAdminList)
				adminAuth.POST("/admin", adminHandler.CreateAdmin)
				adminAuth.PUT("/admin/:id", adminHandler.UpdateAdmin)
				adminAuth.DELETE("/admin/:id", adminHandler.DeleteAdmin)

				// 用户管理
				adminAuth.GET("/user/list", adminUserHandler.GetList)
				adminAuth.GET("/user/:id", adminUserHandler.GetDetail)
				adminAuth.GET("/user/:id/records", adminUserHandler.GetRecords)
				adminAuth.GET("/user/:id/categories", adminUserHandler.GetCustomCategories)
				adminAuth.PUT("/user/:id/status", adminUserHandler.UpdateStatus)
				adminAuth.DELETE("/user/:id", adminUserHandler.Delete)

				// 记录管理
				adminAuth.GET("/record/list", adminRecordHandler.GetList)
				adminAuth.DELETE("/record/:id", adminRecordHandler.Delete)

				// 分类管理
				adminAuth.GET("/category/list", adminCategoryHandler.GetList)
				adminAuth.POST("/category", adminCategoryHandler.Create)
				adminAuth.PUT("/category/:id", adminCategoryHandler.Update)
				adminAuth.DELETE("/category/:id", adminCategoryHandler.Delete)

				// 设备管理
				adminAuth.GET("/device/list", adminDeviceHandler.GetList)
			}
		}
		}
	}

	return r
}
