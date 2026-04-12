// config/config.go
// 配置加载模块，使用 Viper 读取 config.yaml
package config

import (
	"fmt"
	"github.com/spf13/viper"
)

// Config 应用总配置结构
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`   // 服务器配置
	Database DatabaseConfig `mapstructure:"database"` // 数据库配置
	Redis    RedisConfig    `mapstructure:"redis"`    // Redis配置
	JWT      JWTConfig      `mapstructure:"jwt"`      // JWT配置
	Log      LogConfig      `mapstructure:"log"`      // 日志配置
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Host string `mapstructure:"host"` // 监听地址
	Port int    `mapstructure:"port"` // 监听端口
	Mode string `mapstructure:"mode"` // 运行模式 debug/release
}

// DatabaseConfig MySQL数据库配置
type DatabaseConfig struct {
	Host            string `mapstructure:"host"`             // 服务器地址
	Port            int    `mapstructure:"port"`             // 端口
	Username        string `mapstructure:"username"`         // 用户名
	Password        string `mapstructure:"password"`         // 密码
	Dbname          string `mapstructure:"dbname"`           // 数据库名
	Charset         string `mapstructure:"charset"`          // 字符集
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`   // 最大空闲连接数
	MaxOpenConns    int    `mapstructure:"max_open_conns"`   // 最大打开连接数
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`// 连接最大生命周期(秒)
}

// DSN 生成MySQL连接字符串
// 格式: username:password@tcp(host:port)/dbname?charset=utf8mb4&parseTime=True&loc=Local
func (d *DatabaseConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		d.Username, d.Password, d.Host, d.Port, d.Dbname, d.Charset)
}

// RedisConfig Redis配置
type RedisConfig struct {
	Host     string `mapstructure:"host"`     // 服务器地址
	Port     int    `mapstructure:"port"`     // 端口
	Password string `mapstructure:"password"` // 密码
	DB       int    `mapstructure:"db"`       // 数据库编号
}

// Addr 生成Redis连接地址
func (r *RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

// JWTConfig JWT认证配置
type JWTConfig struct {
	Secret      string `mapstructure:"secret"`       // 签名密钥
	ExpireHours int    `mapstructure:"expire_hours"` // 过期时间(小时)
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string `mapstructure:"level"`       // 日志级别
	Filename   string `mapstructure:"filename"`    // 日志文件路径
	MaxSize    int    `mapstructure:"max_size"`     // 单文件最大尺寸(MB)
	MaxAge     int    `mapstructure:"max_age"`      // 保留最大天数
	MaxBackups int    `mapstructure:"max_backups"`  // 保留最大文件数
}

// GlobalConfig 全局配置实例
var GlobalConfig Config

// Init 初始化配置
// 从指定路径读取配置文件，解析到 GlobalConfig 中
func Init(configPath string) error {
	// 设置配置文件路径
	viper.SetConfigFile(configPath)

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("读取配置文件失败: %w", err)
	}

	// 解析到结构体
	if err := viper.Unmarshal(&GlobalConfig); err != nil {
		return fmt.Errorf("解析配置文件失败: %w", err)
	}

	return nil
}
