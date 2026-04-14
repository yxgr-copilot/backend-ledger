// internal/model/sms.go
// 短信验证码模型
package model

import "time"

// SmsCode 短信验证码模型
type SmsCode struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Phone     string    `gorm:"type:varchar(20);not null;index:idx_phone_code" json:"phone"`
	Code      string    `gorm:"type:varchar(10);not null;index:idx_phone_code" json:"code"`
	ExpireAt  time.Time `json:"expire_at"`
	Used      bool      `gorm:"default:false" json:"used"`
	CreatedAt time.Time `json:"created_at"`
}

func (SmsCode) TableName() string { return "sms_code" }

// PhoneRegisterReq 手机号注册请求
type PhoneRegisterReq struct {
	Phone    string `json:"phone" binding:"required,len=11"`          // 手机号
	Code     string `json:"code" binding:"required,len=6"`            // 验证码
	Password string `json:"password" binding:"required,min=6,max=32"` // 密码
	Username string `json:"username" binding:"required,min=2,max=50"` // 用户名
	UUID     string `json:"uuid" binding:"required"`                  // 设备UUID
}

// PhoneLoginReq 手机号+密码登录请求
type PhoneLoginReq struct {
	Phone    string `json:"phone" binding:"required,len=11"`
	Password string `json:"password" binding:"required"`
	UUID     string `json:"uuid" binding:"required"`
}

// SmsLoginReq 手机号+验证码登录请求
type SmsLoginReq struct {
	Phone string `json:"phone" binding:"required,len=11"`
	Code  string `json:"code" binding:"required,len=6"`
	UUID  string `json:"uuid" binding:"required"`
}

// SendSmsReq 发送验证码请求
type SendSmsReq struct {
	Phone string `json:"phone" binding:"required,len=11"`
}

// BindPhoneReq 绑定手机号请求
type BindPhoneReq struct {
	Phone string `json:"phone" binding:"required,len=11"`
	Code  string `json:"code" binding:"required,len=6"`
}

// BindEmailReq 绑定邮箱请求
type BindEmailReq struct {
	Email string `json:"email" binding:"required,email"`
}
