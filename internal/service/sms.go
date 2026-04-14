// internal/service/sms.go
// 短信验证码业务逻辑
// 开发阶段验证码固定为 123456
package service

import (
	"errors"
	"time"

	"github.com/ledger-app/backend/internal/model"
	"github.com/ledger-app/backend/internal/pkg/database"
)

// 开发阶段固定验证码
const devSMSCode = "123456"

type SmsService struct{}

func NewSmsService() *SmsService {
	return &SmsService{}
}

// Send 发送验证码
// 开发阶段直接返回固定值 123456，不实际发送短信
func (s *SmsService) Send(phone string) error {
	// 生成验证码记录（5分钟有效）
	smsCode := model.SmsCode{
		Phone:    phone,
		Code:     devSMSCode,
		ExpireAt: time.Now().Add(5 * time.Minute),
		Used:     false,
	}

	// 清除该手机号的旧验证码
	database.DB.Where("phone = ?", phone).Delete(&model.SmsCode{})

	// 插入新验证码
	return database.DB.Create(&smsCode).Error
}

// Verify 验证验证码
func (s *SmsService) Verify(phone, code string) error {
	var smsCode model.SmsCode
	err := database.DB.Where("phone = ? AND code = ? AND used = 0", phone, code).
		Order("created_at DESC").First(&smsCode).Error
	if err != nil {
		return errors.New("验证码错误")
	}

	// 检查是否过期
	if time.Now().After(smsCode.ExpireAt) {
		return errors.New("验证码已过期")
	}

	// 标记为已使用
	database.DB.Model(&smsCode).Update("used", true)
	return nil
}
