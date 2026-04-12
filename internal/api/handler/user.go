// internal/api/handler/user.go
// 用户接口处理器
// 处理用户注册、登录、信息管理的HTTP请求
package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/pkg/response"
	"github.com/ledger-app/backend/internal/service"
)

// UserHandler 用户处理器
type UserHandler struct {
	userService *service.UserService
}

// NewUserHandler 创建用户处理器实例
func NewUserHandler() *UserHandler {
	return &UserHandler{
		userService: service.NewUserService(),
	}
}

// Register 用户注册
// POST /api/v1/user/register
func (h *UserHandler) Register(c *gin.Context) {
	var req model.UserRegisterReq
	// 绑定并验证请求参数
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 调用服务层注册
	userID, token, err := h.userService.Register(&req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"user_id": userID,
		"token":   token,
	})
}

// Login 用户登录
// POST /api/v1/user/login
func (h *UserHandler) Login(c *gin.Context) {
	var req model.UserLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	userID, vipLevel, token, err := h.userService.Login(&req)
	if err != nil {
		response.Unauthorized(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"user_id":   userID,
		"token":     token,
		"vip_level": vipLevel,
	})
}

// Logout 用户登出
// POST /api/v1/user/logout
// 当前版本JWT无状态，登出仅由客户端删除Token
// 后续引入Redis后可实现Token黑名单
func (h *UserHandler) Logout(c *gin.Context) {
	response.SuccessWithMsg(c, "已登出", nil)
}

// GetProfile 获取用户信息
// GET /api/v1/user/profile
func (h *UserHandler) GetProfile(c *gin.Context) {
	// 从中间件获取用户ID
	userID := c.GetUint("userID")

	user, err := h.userService.GetProfile(userID)
	if err != nil {
		response.NotFound(c, "用户不存在")
		return
	}

	response.Success(c, gin.H{
		"id":        user.ID,
		"username":  user.Username,
		"email":     user.Email,
		"avatar_url": user.AvatarURL,
		"vip_level": user.VipLevel,
		"created_at": user.CreatedAt,
	})
}

// UpdateProfile 更新用户信息
// PUT /api/v1/user/profile
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetUint("userID")

	var req model.UserUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	if err := h.userService.UpdateProfile(userID, &req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.SuccessWithMsg(c, "更新成功", nil)
}
