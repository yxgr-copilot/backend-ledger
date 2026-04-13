// cmd/server/main.go
// 应用入口文件
// 负责初始化配置、数据库、JWT等，启动HTTP服务
// @title           Ledger App API
// @version         1.0
// @description     记账应用后端服务，支持用户注册登录、记账记录同步、分类管理、预算设置、数据统计等功能。
// @host            localhost:8080
// @BasePath        /api/v1
// @securityDefinitions.apikey BearerAuth
// @in              header
// @name            Authorization
// @description     JWT Token，格式: Bearer {token}
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/ledger-app/backend/config"
	"github.com/ledger-app/backend/internal/api"
	"github.com/ledger-app/backend/internal/pkg/database"
	jwtutil "github.com/ledger-app/backend/internal/pkg/jwt"
)

func main() {
	// ========== 1. 加载配置 ==========
	// 默认从 config/config.yaml 读取配置
	// 也可通过命令行参数指定: ./server -config /path/to/config.yaml
	configPath := "config/config.yaml"
	if len(os.Args) > 2 && os.Args[1] == "-config" {
		configPath = os.Args[2]
	}

	if err := config.Init(configPath); err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	fmt.Println("[OK] 配置加载完成")

	// ========== 2. 初始化数据库 ==========
	// 连接MySQL数据库，配置连接池
	if err := database.Init(&config.GlobalConfig.Database); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	fmt.Println("[OK] 数据库连接成功")

	// ========== 3. 初始化JWT ==========
	// 设置JWT签名密钥和Token有效期
	jwtutil.Init(
		config.GlobalConfig.JWT.Secret,
		config.GlobalConfig.JWT.ExpireHours,
	)
	fmt.Println("[OK] JWT初始化完成")

	// ========== 4. 启动HTTP服务 ==========
	// 初始化路由，启动Gin服务
	router := api.SetupRouter()

	// 构建监听地址
	addr := fmt.Sprintf("%s:%d",
		config.GlobalConfig.Server.Host,
		config.GlobalConfig.Server.Port,
	)

	fmt.Printf("[OK] 服务启动: http://%s\n", addr)
	fmt.Println("[OK] API文档: http://localhost:8080/api/v1")

	// 启动服务
	if err := router.Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
