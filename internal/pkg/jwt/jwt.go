// internal/pkg/jwt/jwt.go
// JWT工具模块
// 负责生成和验证JWT Token，用于用户认证
package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims JWT载荷结构
// 存储在Token中的用户信息
type Claims struct {
	UserID uint   `json:"user_id"` // 用户ID
	Email  string `json:"email"`   // 用户邮箱
	jwt.RegisteredClaims
}

// jwtSecret JWT签名密钥，由Init函数从配置中设置
var jwtSecret []byte

// tokenExpireHours Token有效期（小时）
var tokenExpireHours int

// Init 初始化JWT配置
func Init(secret string, expireHours int) {
	jwtSecret = []byte(secret)
	tokenExpireHours = expireHours
}

// GenerateToken 生成JWT Token
// 根据用户ID和邮箱生成签名的Token字符串
func GenerateToken(userID uint, email string) (string, error) {
	// 设置过期时间
	now := time.Now()
	expiresAt := now.Add(time.Duration(tokenExpireHours) * time.Hour)

	// 构建载荷
	claims := Claims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt), // 过期时间
			IssuedAt:  jwt.NewNumericDate(now),        // 签发时间
			Issuer:    "ledger-app",                    // 签发者
		},
	}

	// 使用HS256算法签名
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

// ParseToken 解析并验证JWT Token
// 返回Token中的载荷信息，验证失败返回错误
func ParseToken(tokenString string) (*Claims, error) {
	// 解析Token
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// 验证签名方法必须是HMAC
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("无效的签名方法")
		}
		return jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	// 提取载荷
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("无效的Token")
}
