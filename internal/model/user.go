// internal/model/user.go
// 用户数据模型
// 对应数据库user表，定义用户的基本信息和VIP相关字段
package model

import "time"

// User 用户模型
// 映射到MySQL的user表
type User struct {
	ID           uint       `gorm:"primaryKey;autoIncrement" json:"id"`                     // 用户ID，主键自增
	UID          string     `gorm:"type:char(8);uniqueIndex;not null" json:"uid"`           // 业务UID（8位纯小写字母）
	UUID         string     `gorm:"type:char(36);uniqueIndex;not null" json:"uuid"`         // 客户端UUID，用于未登录时的设备标识
	Username     *string    `gorm:"type:varchar(50);uniqueIndex" json:"username"`           // 用户名，登录后才有，使用指针表示可为空
	Email        *string    `gorm:"type:varchar(100);uniqueIndex" json:"email"`             // 邮箱，注册/登录使用
	PasswordHash *string    `gorm:"type:varchar(255)" json:"-"`                             // 密码哈希(bcrypt)，json:"-"表示不序列化到JSON
	Phone        *string    `gorm:"type:varchar(20)" json:"phone"`                          // 手机号
	AvatarURL    *string    `gorm:"type:varchar(500)" json:"avatar_url"`                    // 头像URL
	VipLevel     int8       `gorm:"default:0" json:"vip_level"`                             // VIP等级: 0=普通, 1=月度VIP, 2=年度VIP (预留)
	VipExpireAt  *time.Time `json:"vip_expire_at"`                                          // VIP到期时间 (预留)
	Status       int8       `gorm:"default:1" json:"status"`                                // 状态: 0=禁用, 1=正常
	CreatedAt    time.Time  `json:"created_at"`                                             // 注册时间
	UpdatedAt    time.Time  `json:"updated_at"`                                             // 更新时间
}

// TableName 指定表名
func (User) TableName() string {
	return "user"
}

// UserRegisterReq 用户注册请求
type UserRegisterReq struct {
	Username string `json:"username" binding:"required,min=2,max=50"`  // 用户名，2-50字符
	Email    string `json:"email" binding:"required,email"`            // 邮箱
	Password string `json:"password" binding:"required,min=6,max=32"`  // 密码，6-32字符
	UUID     string `json:"uuid" binding:"required"`                   // 客户端UUID
}

// UserLoginReq 用户登录请求
type UserLoginReq struct {
	Email    string `json:"email" binding:"required,email"`   // 邮箱
	Password string `json:"password" binding:"required"`      // 密码
	UUID     string `json:"uuid" binding:"required"`          // 客户端UUID
}

// UserUpdateReq 更新用户信息请求
type UserUpdateReq struct {
	Username  *string `json:"username" binding:"omitempty,min=2,max=50"`  // 用户名
	AvatarURL *string `json:"avatar_url"`                                 // 头像URL
}
