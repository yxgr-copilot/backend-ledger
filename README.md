# ios-ledger 后端服务

记账App的后端API服务，基于 Go + Gin + MySQL 构建。

## 技术栈

| 组件 | 技术选型 | 说明 |
|------|----------|------|
| 语言 | Go 1.22+ | |
| Web框架 | Gin | 高性能HTTP框架 |
| ORM | GORM | 对象关系映射 |
| 数据库 | MySQL 8.x | 服务端部署 |
| 认证 | JWT (golang-jwt) | Token认证 |
| 配置 | Viper | 多格式配置管理 |
| 日志 | Zap | 高性能结构化日志 |
| API文档 | Swaggo | 自动生成Swagger |

## 项目结构

```
backend/
├── cmd/
│   └── server/
│       └── main.go              # 应用入口
├── internal/
│   ├── api/                     # HTTP路由和处理器
│   │   ├── router.go            # 路由定义
│   │   ├── handler/             # 各模块处理器
│   │   │   ├── user.go          # 用户相关接口
│   │   │   ├── record.go        # 记录相关接口
│   │   │   ├── category.go      # 分类相关接口
│   │   │   ├── budget.go        # 预算相关接口
│   │   │   └── statistics.go    # 统计相关接口
│   │   └── middleware/          # 中间件
│   │       ├── auth.go          # JWT认证中间件
│   │       ├── cors.go          # 跨域中间件
│   │       └── logger.go        # 日志中间件
│   ├── model/                   # 数据模型(GORM)
│   │   ├── user.go
│   │   ├── record.go
│   │   ├── category.go
│   │   └── budget.go
│   ├── service/                 # 业务逻辑层
│   │   ├── user.go
│   │   ├── record.go
│   │   ├── category.go
│   │   └── budget.go
│   ├── repository/              # 数据访问层
│   │   ├── user.go
│   │   ├── record.go
│   │   ├── category.go
│   │   └── budget.go
│   └── pkg/                     # 内部工具包
│       ├── response/            # 统一响应封装
│       ├── jwt/                 # JWT工具
│       └── utils/               # 通用工具
├── config/
│   ├── config.yaml              # 配置文件
│   └── config.go                # 配置加载
├── docs/                        # 文档
│   ├── api-design.md            # API接口设计
│   ├── database-schema.sql      # 数据库建表SQL
│   └── seed-categories.sql      # 预设分类数据
├── deploy/                      # 部署文件
│   ├── Dockerfile               # Docker镜像构建
│   ├── docker-compose.yml       # Docker编排
│   └── deploy.sh                # 部署脚本
├── go.mod
├── go.sum
└── README.md
```

## 快速开始

### 1. 初始化数据库

在服务器的MySQL中执行:

```bash
# 创建数据库
mysql -u root -p -e "CREATE DATABASE ledger_app CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

# 导入表结构
mysql -u root -p ledger_app < docs/database-schema.sql

# 导入预设分类数据
mysql -u root -p ledger_app < docs/seed-categories.sql
```

### 2. 配置

复制并修改配置文件:

```bash
cp config/config.example.yaml config/config.yaml
```

编辑 `config.yaml`，填入数据库连接信息等。

### 3. 运行

```bash
# 安装依赖
go mod tidy

# 运行
go run cmd/server/main.go
```

服务默认启动在 `http://localhost:8080`

### 4. 部署到服务器

```bash
# 使用部署脚本
cd deploy
chmod +x deploy.sh
./deploy.sh
```

## API文档

启动服务后访问: `http://localhost:8080/swagger/index.html`

详细的接口设计文档见: [docs/api-design.md](docs/api-design.md)

## 开发说明

- 所有代码注释使用中文，方便学习理解
- 遵循Go项目标准布局
- 业务逻辑在 service 层，数据操作在 repository 层
- 统一使用 response 包封装返回格式
