// internal/pkg/database/database.go
// 数据库连接初始化模块
// 负责创建MySQL连接池，配置连接参数
package database

import (
	"fmt"
	"time"

	"github.com/ledger-app/backend/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 全局数据库实例
var DB *gorm.DB

// Init 初始化数据库连接
// 根据config中的数据库配置创建连接池
func Init(cfg *config.DatabaseConfig) error {
	// 生成DSN连接字符串
	// 格式: username:password@tcp(host:port)/dbname?charset=utf8mb4&parseTime=True&loc=Local
	dsn := cfg.DSN()

	// 配置GORM日志级别
	// 根据服务运行模式设置不同的日志级别
	logLevel := logger.Info // 开发模式下打印所有SQL

	// 打开数据库连接
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return fmt.Errorf("连接数据库失败: %w", err)
	}

	// 获取底层的sql.DB对象，配置连接池参数
	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("获取数据库实例失败: %w", err)
	}

	// 设置连接池参数
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)                                   // 最大空闲连接数
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)                                   // 最大打开连接数
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second) // 连接最大生命周期

	// 测试连接
	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("数据库连接测试失败: %w", err)
	}

	return nil
}
