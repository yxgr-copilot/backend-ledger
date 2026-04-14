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
	userService   *service.UserService
	deviceService *service.DeviceService
	smsService    *service.SmsService
}

// NewUserHandler 创建用户处理器实例
func NewUserHandler() *UserHandler {
	return &UserHandler{
		userService:   service.NewUserService(),
		deviceService: service.NewDeviceService(),
		smsService:    service.NewSmsService(),
	}
}

// Register 用户注册
// @Summary      用户注册
// @Description  通过邮箱注册新账号，注册成功返回Token
// @Tags         用户模块
// @Accept       json
// @Produce      json
// @Param        body body model.UserRegisterReq true "注册信息"
// @Success      200 {object} response.Response{data=object{user_id=uint,token=string}} "注册成功"
// @Failure      400 {object} response.Response "参数错误或邮箱已注册"
// @Router       /user/register [post]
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

	// 关联设备（如果请求中包含UUID）
	if req.UUID != "" {
		h.deviceService.LinkUser(req.UUID, userID)
	}

	response.Success(c, gin.H{
		"user_id": userID,
		"token":   token,
	})
}

// Login 用户登录
// @Summary      用户登录
// @Description  通过邮箱和密码登录，返回Token和VIP等级
// @Tags         用户模块
// @Accept       json
// @Produce      json
// @Param        body body model.UserLoginReq true "登录信息"
// @Success      200 {object} response.Response{data=object{user_id=uint,token=string,vip_level=int8}} "登录成功"
// @Failure      401 {object} response.Response "邮箱或密码错误"
// @Router       /user/login [post]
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

	// 关联设备（如果请求中包含UUID）
	if req.UUID != "" {
		h.deviceService.LinkUser(req.UUID, userID)
	}

	response.Success(c, gin.H{
		"user_id":   userID,
		"token":     token,
		"vip_level": vipLevel,
	})
}

// Logout 用户登出
// @Summary      用户登出
// @Description  登出当前账号（客户端删除Token即可）
// @Tags         用户模块
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.Response "登出成功"
// @Router       /user/logout [post]
func (h *UserHandler) Logout(c *gin.Context) {
	response.SuccessWithMsg(c, "已登出", nil)
}

// GetProfile 获取用户信息
// @Summary      获取用户信息
// @Description  获取当前登录用户的详细信息
// @Tags         用户模块
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.Response "用户信息"
// @Failure      401 {object} response.Response "未登录"
// @Router       /user/profile [get]
func (h *UserHandler) GetProfile(c *gin.Context) {
	// 从中间件获取用户ID
	userID := c.GetUint("userID")

	user, err := h.userService.GetProfile(userID)
	if err != nil {
		response.NotFound(c, "用户不存在")
		return
	}

	response.Success(c, gin.H{
		"id":         user.ID,
		"username":   user.Username,
		"email":      user.Email,
		"avatar_url": user.AvatarURL,
		"vip_level":  user.VipLevel,
		"created_at": user.CreatedAt,
	})
}

// UpdateProfile 更新用户信息
// @Summary      更新用户信息
// @Description  更新当前登录用户的昵称、头像等信息
// @Tags         用户模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body model.UserUpdateReq true "更新信息"
// @Success      200 {object} response.Response "更新成功"
// @Failure      400 {object} response.Response "参数错误"
// @Router       /user/profile [put]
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

// ========== 手机号注册/登录 ==========

// RegisterByPhone 手机号注册
// @Summary      手机号注册
// @Description  通过手机号+验证码+密码注册新账号
// @Tags         用户模块
// @Accept       json
// @Produce      json
// @Param        body body model.PhoneRegisterReq true "注册信息"
// @Success      200 {object} response.Response "注册成功"
// @Failure      400 {object} response.Response "参数错误"
// @Router       /user/register/phone [post]
func (h *UserHandler) RegisterByPhone(c *gin.Context) {
	var req model.PhoneRegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 验证验证码
	if err := h.smsService.Verify(req.Phone, req.Code); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// 调用服务层注册（复用Register逻辑，但用手机号）
	userID, token, err := h.userService.RegisterByPhone(&req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// 关联设备
	h.deviceService.LinkUser(req.UUID, userID)

	response.Success(c, gin.H{"user_id": userID, "token": token})
}

// LoginByPhone 手机号+密码登录
// @Summary      手机号密码登录
// @Description  通过手机号和密码登录
// @Tags         用户模块
// @Accept       json
// @Produce      json
// @Param        body body model.PhoneLoginReq true "登录信息"
// @Success      200 {object} response.Response "登录成功"
// @Failure      401 {object} response.Response "手机号或密码错误"
// @Router       /user/login/phone [post]
func (h *UserHandler) LoginByPhone(c *gin.Context) {
	var req model.PhoneLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	userID, vipLevel, token, err := h.userService.LoginByPhone(&req)
	if err != nil {
		response.Unauthorized(c, err.Error())
		return
	}

	h.deviceService.LinkUser(req.UUID, userID)

	response.Success(c, gin.H{"user_id": userID, "vip_level": vipLevel, "token": token})
}

// LoginBySMS 手机号+验证码登录
// @Summary      手机号验证码登录
// @Description  通过手机号和短信验证码登录
// @Tags         用户模块
// @Accept       json
// @Produce      json
// @Param        body body model.SmsLoginReq true "登录信息"
// @Success      200 {object} response.Response "登录成功"
// @Failure      401 {object} response.Response "验证码错误"
// @Router       /user/login/sms [post]
func (h *UserHandler) LoginBySMS(c *gin.Context) {
	var req model.SmsLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 验证验证码
	if err := h.smsService.Verify(req.Phone, req.Code); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// 验证码验证通过，直接查找用户（不需要密码）
	userID, vipLevel, token, err := h.userService.LoginByPhoneNoPassword(req.Phone)
	if err != nil {
		response.Unauthorized(c, "该手机号未注册")
		return
	}

	h.deviceService.LinkUser(req.UUID, userID)

	response.Success(c, gin.H{"user_id": userID, "vip_level": vipLevel, "token": token})
}

// SendSMS 发送验证码
// @Summary      发送短信验证码
// @Description  向指定手机号发送验证码（开发阶段固定为123456）
// @Tags         用户模块
// @Accept       json
// @Produce      json
// @Param        body body model.SendSmsReq true "手机号"
// @Success      200 {object} response.Response "发送成功"
// @Failure      400 {object} response.Response "参数错误"
// @Router       /user/sms/send [post]
func (h *UserHandler) SendSMS(c *gin.Context) {
	var req model.SendSmsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	if err := h.smsService.Send(req.Phone); err != nil {
		response.ServerError(c, "发送失败")
		return
	}

	// 开发阶段直接返回验证码
	response.Success(c, gin.H{"code": "123456", "expire_minutes": 5})
}

// BindPhone 绑定手机号
// @Summary      绑定手机号
// @Description  已登录用户绑定手机号
// @Tags         用户模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body model.BindPhoneReq true "手机号和验证码"
// @Success      200 {object} response.Response "绑定成功"
// @Failure      400 {object} response.Response "参数错误"
// @Router       /user/bind/phone [post]
func (h *UserHandler) BindPhone(c *gin.Context) {
	userID := c.GetUint("userID")
	var req model.BindPhoneReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	if err := h.smsService.Verify(req.Phone, req.Code); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.userService.BindPhone(userID, req.Phone); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.SuccessWithMsg(c, "绑定成功", nil)
}

// BindEmail 绑定邮箱
// @Summary      绑定邮箱
// @Description  已登录用户绑定邮箱
// @Tags         用户模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body model.BindEmailReq true "邮箱"
// @Success      200 {object} response.Response "绑定成功"
// @Failure      400 {object} response.Response "参数错误"
// @Router       /user/bind/email [post]
func (h *UserHandler) BindEmail(c *gin.Context) {
	userID := c.GetUint("userID")
	var req model.BindEmailReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	if err := h.userService.BindEmail(userID, req.Email); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.SuccessWithMsg(c, "绑定成功", nil)
}
