# backend-ledger 后端功能清单（管理后台扩展）

> 基于 admin-ledger/REQUIREMENTS.md 生成
> 创建时间: 2026-04-13

---

## 一、MySQL 数据库变更

### 1.1 新建表（6张）

| 表名 | 说明 | 优先级 |
|------|------|--------|
| `admin` | 管理员表 | P0 |
| `permission` | 权限表 | P0 |
| `role` | 角色表 | P0 |
| `role_permission` | 角色-权限关联表 | P0 |
| `admin_role` | 管理员-角色关联表 | P0 |
| `device` | 设备表 | P0 |
| `sms_code` | 短信验证码表（开发阶段） | P1 |

### 1.2 建表 SQL

```sql
-- ============================================================
-- 管理员表（与用户表完全独立）
-- ============================================================
CREATE TABLE admin (
    id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    username     VARCHAR(50)  NOT NULL COMMENT '管理员用户名',
    password_hash VARCHAR(255) NOT NULL COMMENT '密码哈希(bcrypt)',
    status       TINYINT      NOT NULL DEFAULT 1 COMMENT '状态: 0=禁用, 1=正常',
    created_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uk_username (username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='管理员表';

-- ============================================================
-- 权限表（细粒度权限定义）
-- ============================================================
CREATE TABLE permission (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    name        VARCHAR(50)  NOT NULL COMMENT '权限名称（中文）',
    code        VARCHAR(50)  NOT NULL COMMENT '权限标识（如 user:view）',
    module      VARCHAR(30)  NOT NULL COMMENT '所属模块（如 user, record）',
    description VARCHAR(200) DEFAULT '' COMMENT '权限描述',
    status      TINYINT      NOT NULL DEFAULT 1,
    PRIMARY KEY (id),
    UNIQUE KEY uk_code (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='权限表';

-- ============================================================
-- 角色表（预设 + 自定义）
-- ============================================================
CREATE TABLE role (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    name        VARCHAR(50)  NOT NULL COMMENT '角色名称',
    code        VARCHAR(50)  NOT NULL COMMENT '角色标识（如 super_admin）',
    description VARCHAR(200) DEFAULT '' COMMENT '角色描述',
    is_preset   TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否预设: 0=自定义, 1=预设',
    status      TINYINT      NOT NULL DEFAULT 1 COMMENT '状态: 0=禁用, 1=正常',
    created_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uk_code (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='角色表';

-- ============================================================
-- 角色-权限关联表（多对多）
-- ============================================================
CREATE TABLE role_permission (
    role_id       BIGINT UNSIGNED NOT NULL,
    permission_id BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (role_id, permission_id),
    KEY idx_permission (permission_id),
    CONSTRAINT fk_rp_role FOREIGN KEY (role_id) REFERENCES role(id) ON DELETE CASCADE,
    CONSTRAINT fk_rp_permission FOREIGN KEY (permission_id) REFERENCES permission(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='角色-权限关联表';

-- ============================================================
-- 管理员-角色关联表（多对多，一个管理员可有多个角色）
-- ============================================================
CREATE TABLE admin_role (
    admin_id BIGINT UNSIGNED NOT NULL,
    role_id  BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (admin_id, role_id),
    KEY idx_role (role_id),
    CONSTRAINT fk_ar_admin FOREIGN KEY (admin_id) REFERENCES admin(id) ON DELETE CASCADE,
    CONSTRAINT fk_ar_role FOREIGN KEY (role_id) REFERENCES role(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='管理员-角色关联表';

-- ============================================================
-- 设备表（匿名 + 已登录设备统一记录）
-- ============================================================
CREATE TABLE device (
    id             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    uuid           CHAR(36)     NOT NULL COMMENT '设备唯一标识（客户端生成）',
    user_id        BIGINT UNSIGNED DEFAULT NULL COMMENT '关联用户ID（登录后更新）',
    platform       VARCHAR(20)  DEFAULT NULL COMMENT '平台: ios/android/other',
    device_model   VARCHAR(100) DEFAULT NULL COMMENT '设备型号（如 iPhone 15 Pro）',
    os_version     VARCHAR(20)  DEFAULT NULL COMMENT '系统版本（如 iOS 18.2）',
    app_version    VARCHAR(20)  DEFAULT NULL COMMENT 'App版本号',
    last_active_at DATETIME     DEFAULT CURRENT_TIMESTAMP COMMENT '最后活跃时间',
    status         TINYINT      NOT NULL DEFAULT 1,
    created_at     DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at     DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uk_uuid (uuid),
    KEY idx_user_id (user_id),
    KEY idx_platform (platform),
    KEY idx_last_active (last_active_at),
    CONSTRAINT fk_device_user FOREIGN KEY (user_id) REFERENCES user(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='设备表';

-- ============================================================
-- 短信验证码表（开发阶段用，生产环境替换为Redis或短信服务）
-- ============================================================
CREATE TABLE sms_code (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    phone      VARCHAR(20)  NOT NULL COMMENT '手机号',
    code       VARCHAR(10)  NOT NULL COMMENT '验证码',
    expire_at  DATETIME     NOT NULL COMMENT '过期时间',
    used       TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否已使用',
    created_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_phone (phone, code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='短信验证码表';
```

### 1.3 预设数据 SQL

```sql
-- ============================================================
-- 预设权限（20个）
-- ============================================================
INSERT INTO permission (name, code, module, description) VALUES
-- 数据大盘
('查看大盘',       'dashboard:view',   'dashboard', '查看数据大盘'),
-- 用户管理
('查看用户',       'user:view',        'user',      '查看用户列表和详情'),
('创建用户',       'user:create',      'user',      '创建用户'),
('编辑用户',       'user:edit',        'user',      '编辑用户信息'),
('删除用户',       'user:delete',      'user',      '删除用户'),
-- 记录管理
('查看记录',       'record:view',      'record',    '查看所有记录'),
('删除记录',       'record:delete',    'record',    '删除记录'),
-- 分类管理
('查看分类',       'category:view',    'category',  '查看分类列表'),
('创建分类',       'category:create',  'category',  '创建分类'),
('编辑分类',       'category:edit',    'category',  '编辑分类'),
('删除分类',       'category:delete',  'category',  '删除分类'),
-- 管理员管理
('查看管理员',     'admin:view',       'admin',     '查看管理员列表'),
('创建管理员',     'admin:create',     'admin',     '创建管理员'),
('编辑管理员',     'admin:edit',       'admin',     '编辑管理员'),
('删除管理员',     'admin:delete',     'admin',     '删除管理员'),
-- 角色管理
('查看角色',       'role:view',        'role',      '查看角色列表'),
('创建角色',       'role:create',      'role',      '创建角色'),
('编辑角色',       'role:edit',        'role',      '编辑角色'),
('删除角色',       'role:delete',      'role',      '删除角色'),
-- 操作日志
('查看日志',       'log:view',         'log',       '查看操作日志'),
-- 设备管理
('查看设备',       'device:view',      'device',    '查看设备列表');

-- ============================================================
-- 预设角色（5个）
-- ============================================================
INSERT INTO role (name, code, description, is_preset) VALUES
('超级管理员', 'super_admin', '拥有所有权限，不可被删除', 1),
('管理员',     'admin',       '日常管理者，除角色/管理员管理外全部权限', 1),
('运营',       'operator',    '内容和数据运营', 1),
('客服',       'support',     '处理用户问题', 1),
('只读',       'viewer',      '数据分析、汇报，只能查看', 1);

-- ============================================================
-- 角色-权限关联（预设角色的权限分配）
-- ============================================================

-- 超级管理员：全部权限
INSERT INTO role_permission (role_id, permission_id)
SELECT 1, id FROM permission;

-- 管理员：大盘+用户+记录+分类+日志（不含管理员管理和角色管理）
INSERT INTO role_permission (role_id, permission_id)
SELECT 2, id FROM permission WHERE code NOT LIKE 'admin:%' AND code NOT LIKE 'role:%';

-- 运营：大盘+记录查看+分类管理+日志
INSERT INTO role_permission (role_id, permission_id)
SELECT 3, id FROM permission WHERE code IN (
    'dashboard:view',
    'record:view',
    'category:view', 'category:create', 'category:edit',
    'log:view'
);

-- 客服：大盘+用户查看+记录查看
INSERT INTO role_permission (role_id, permission_id)
SELECT 4, id FROM permission WHERE code IN (
    'dashboard:view',
    'user:view',
    'record:view'
);

-- 只读：所有模块的 view 权限
INSERT INTO role_permission (role_id, permission_id)
SELECT 5, id FROM permission WHERE code LIKE '%:view';

-- ============================================================
-- 默认管理员账号（admin / admin123）
-- ============================================================
INSERT INTO admin (username, password_hash) VALUES
('admin', '$2a$10$AqFQJpLxnYbaYojQE9quyOckPqHikLMUpc6MZKz8ethGavsRLebj2');

-- 给默认管理员分配超级管理员角色
INSERT INTO admin_role (admin_id, role_id) VALUES (1, 1);
```

---

## 二、后端 Go 代码变更清单

### 2.1 新增 Model（7个）

| 文件 | 模型 | 说明 |
|------|------|------|
| `internal/model/admin.go` | Admin | 管理员模型 + 请求/响应结构体 |
| `internal/model/permission.go` | Permission | 权限模型 |
| `internal/model/role.go` | Role, RolePermission, AdminRole | 角色 + 关联模型 |
| `internal/model/device.go` | Device | 设备模型 + 请求结构体 |
| `internal/model/sms_code.go` | SmsCode | 验证码模型 |

### 2.2 新增 Repository（5个）

| 文件 | 说明 |
|------|------|
| `internal/repository/admin.go` | 管理员 CRUD、角色关联查询 |
| `internal/repository/permission.go` | 权限列表查询 |
| `internal/repository/role.go` | 角色 CRUD、权限关联管理 |
| `internal/repository/device.go` | 设备创建/更新、统计查询 |
| `internal/repository/sms.go` | 验证码存储和验证 |

### 2.3 新增/修改 Service（5个）

| 文件 | 说明 |
|------|------|
| `internal/service/admin.go` | 管理员登录、获取权限列表 |
| `internal/service/dashboard.go` | 大盘数据聚合（用户数/记录数/收支/设备） |
| `internal/service/role.go` | 角色 CRUD + 权限分配 |
| `internal/service/device.go` | 设备初始化、心跳、统计 |
| `internal/service/user.go` | 新增：手机号注册/登录、绑定、验证码 |

### 2.4 新增 Handler（5个）

| 文件 | 路由前缀 | 说明 |
|------|---------|------|
| `internal/api/handler/admin.go` | `/admin` | 管理员登录/登出/列表/CRUD |
| `internal/api/handler/dashboard.go` | `/admin/dashboard` | 大盘数据接口 |
| `internal/api/handler/role.go` | `/admin/role`, `/admin/permission` | 角色和权限管理 |
| `internal/api/handler/admin_user.go` | `/admin/user` | 管理后台的用户管理 |
| `internal/api/handler/admin_record.go` | `/admin/record` | 管理后台的记录管理 |
| `internal/api/handler/admin_category.go` | `/admin/category` | 管理后台的分类管理 |
| `internal/api/handler/device.go` | `/device` | 设备初始化和心跳 |

### 2.5 新增 Middleware（1个）

| 文件 | 说明 |
|------|------|
| `internal/api/middleware/admin_auth.go` | 管理员 JWT 认证 + 权限检查中间件 |

### 2.6 修改 Router（router.go）

新增路由组：
```go
// 管理后台路由组（需要管理员认证）
admin := v1.Group("/admin")
admin.Use(middleware.AdminAuth()) // 管理员JWT认证
{
    // 登录（不需要认证）
    // admin.POST("/login", ...)

    // 大盘
    admin.GET("/dashboard", handler.GetDashboard)
    admin.GET("/dashboard/trend", handler.GetDashboardTrend)
    admin.GET("/dashboard/category", handler.GetDashboardCategory)
    admin.GET("/dashboard/device", handler.GetDashboardDevice)
    admin.GET("/dashboard/device/models", handler.GetDeviceModels)

    // 用户管理
    admin.GET("/user/list", handler.GetAdminUserList)
    admin.GET("/user/:id", handler.GetAdminUserDetail)
    admin.GET("/user/:id/records", handler.GetAdminUserRecords)
    admin.PUT("/user/:id/status", handler.UpdateUserStatus)
    admin.DELETE("/user/:id", handler.DeleteUser)

    // 记录管理
    admin.GET("/record/list", handler.GetAdminRecordList)
    admin.DELETE("/record/:id", handler.DeleteRecord)

    // 分类管理
    admin.GET("/category/list", handler.GetAdminCategoryList)
    admin.POST("/category", handler.CreateCategory)
    admin.PUT("/category/:id", handler.UpdateCategory)
    admin.DELETE("/category/:id", handler.DeleteCategory)

    // 角色管理
    admin.GET("/permission/list", handler.GetPermissionList)
    admin.GET("/role/list", handler.GetRoleList)
    admin.POST("/role", handler.CreateRole)
    admin.PUT("/role/:id", handler.UpdateRole)
    admin.DELETE("/role/:id", handler.DeleteRole)

    // 管理员管理
    admin.GET("/admin/list", handler.GetAdminList)
    admin.POST("/admin", handler.CreateAdmin)
    admin.PUT("/admin/:id", handler.UpdateAdmin)
    admin.DELETE("/admin/:id", handler.DeleteAdmin)
}

// 设备接口（不需要管理员认证，使用客户端Token或无认证）
device := v1.Group("/device")
{
    device.POST("/init", handler.DeviceInit)
    device.POST("/heartbeat", handler.DeviceHeartbeat)
}

// 用户端新增接口（需要用户Token认证）
userAuth := v1.Group("/user")
userAuth.Use(middleware.Auth())
{
    userAuth.POST("/register/phone", handler.RegisterByPhone)
    userAuth.POST("/login/phone", handler.LoginByPhone)
    userAuth.POST("/login/sms", handler.LoginBySMS)
    userAuth.POST("/sms/send", handler.SendSMS)
    userAuth.POST("/bind/phone", handler.BindPhone)
    userAuth.POST("/bind/email", handler.BindEmail)
}
```

---

## 三、开发优先级

### Phase 1：管理员认证 + RBAC（最先做）
- [ ] admin / permission / role / role_permission / admin_role 建表
- [ ] 导入预设权限和角色数据
- [ ] 管理员登录接口 `POST /admin/login`
- [ ] 管理员 JWT 中间件 + 权限检查
- [ ] 角色列表 `GET /admin/role/list`
- [ ] 权限列表 `GET /admin/permission/list`
- [ ] 管理员列表 `GET /admin/admin/list`

### Phase 2：数据大盘
- [ ] device 建表
- [ ] 设备初始化 `POST /device/init`
- [ ] 心跳上报 `POST /device/heartbeat`
- [ ] 大盘概览 `GET /admin/dashboard`
- [ ] 趋势数据 `GET /admin/dashboard/trend`
- [ ] 分类占比 `GET /admin/dashboard/category`
- [ ] 设备统计 `GET /admin/dashboard/device`

### Phase 3：管理后台 CRUD
- [ ] 管理后台用户列表/详情/禁用/删除
- [ ] 管理后台记录列表/删除
- [ ] 管理后台分类 CRUD
- [ ] 管理员 CRUD（创建/编辑/删除）
- [ ] 角色 CRUD（创建/编辑/删除自定义角色）

### Phase 4：用户端扩展
- [ ] sms_code 建表
- [ ] 短信验证码发送（开发阶段固定123456）
- [ ] 手机号注册 `POST /user/register/phone`
- [ ] 手机号+密码登录 `POST /user/login/phone`
- [ ] 手机号+验证码登录 `POST /user/login/sms`
- [ ] 绑定手机号 `POST /user/bind/phone`
- [ ] 绑定邮箱 `POST /user/bind/email`
