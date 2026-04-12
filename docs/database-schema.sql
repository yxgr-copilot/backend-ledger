-- ============================================================
-- ledger-app 后端数据库设计 (MySQL 8.x)
-- 版本: 1.0
-- 说明: 记账应用后端数据库，支持用户同步、分类管理、预算设置
-- 数据库名: ledger_app
-- ============================================================

-- 用户表
-- 存储用户基本信息，支持邮箱注册和设备UUID关联
CREATE TABLE IF NOT EXISTS `user` (
    `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '用户ID',
    `uuid`          CHAR(36)        NOT NULL COMMENT '客户端UUID（未登录时的设备标识）',
    `username`      VARCHAR(50)     DEFAULT NULL COMMENT '用户名（登录后才有）',
    `email`         VARCHAR(100)    DEFAULT NULL COMMENT '邮箱',
    `password_hash` VARCHAR(255)    DEFAULT NULL COMMENT '密码哈希（使用bcrypt）',
    `phone`         VARCHAR(20)     DEFAULT NULL COMMENT '手机号',
    `avatar_url`    VARCHAR(500)    DEFAULT NULL COMMENT '头像URL',
    `vip_level`     TINYINT         NOT NULL DEFAULT 0 COMMENT 'VIP等级: 0=普通用户, 1=月度VIP, 2=年度VIP（预留）',
    `vip_expire_at` DATETIME        DEFAULT NULL COMMENT 'VIP到期时间（预留）',
    `status`        TINYINT         NOT NULL DEFAULT 1 COMMENT '状态: 0=禁用, 1=正常',
    `created_at`    DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '注册时间',
    `updated_at`    DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_uuid` (`uuid`),
    UNIQUE KEY `uk_email` (`email`),
    UNIQUE KEY `uk_username` (`username`),
    KEY `idx_vip_level` (`vip_level`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

-- 分类表（预设 + 用户自定义）
-- is_default=1 表示系统预设分类，user_id=NULL
-- is_default=0 表示用户自定义分类，user_id=对应用户
CREATE TABLE IF NOT EXISTS `category` (
    `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '分类ID',
    `user_id`     BIGINT UNSIGNED DEFAULT NULL COMMENT '用户ID（NULL=系统预设分类）',
    `name`        VARCHAR(50)     NOT NULL COMMENT '分类名称',
    `icon`        VARCHAR(100)    NOT NULL DEFAULT 'default' COMMENT '分类图标标识（SF Symbols名称）',
    `type`        ENUM('income', 'expense') NOT NULL COMMENT '类型: income=收入/expense=支出',
    `sort_order`  INT             NOT NULL DEFAULT 0 COMMENT '排序权重（越小越靠前）',
    `is_default`  TINYINT(1)      NOT NULL DEFAULT 0 COMMENT '是否系统预设: 0=自定义, 1=预设',
    `status`      TINYINT         NOT NULL DEFAULT 1 COMMENT '状态: 0=禁用, 1=正常',
    `created_at`  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at`  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_user_id` (`user_id`),
    KEY `idx_type` (`type`),
    KEY `idx_is_default` (`is_default`),
    CONSTRAINT `fk_category_user` FOREIGN KEY (`user_id`) REFERENCES `user`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='分类表';

-- 账本表（预留多账本扩展）
-- 目前每个用户创建时自动创建一个默认账本
CREATE TABLE IF NOT EXISTS `ledger` (
    `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '账本ID',
    `user_id`     BIGINT UNSIGNED NOT NULL COMMENT '所属用户',
    `name`        VARCHAR(50)     NOT NULL DEFAULT '默认账本' COMMENT '账本名称',
    `description` VARCHAR(200)    DEFAULT '' COMMENT '账本描述',
    `icon`        VARCHAR(100)    DEFAULT 'book' COMMENT '账本图标',
    `is_default`  TINYINT(1)      NOT NULL DEFAULT 1 COMMENT '是否默认账本',
    `status`      TINYINT         NOT NULL DEFAULT 1,
    `created_at`  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at`  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_user_id` (`user_id`),
    CONSTRAINT `fk_ledger_user` FOREIGN KEY (`user_id`) REFERENCES `user`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='账本表（预留）';

-- 记录表（核心交易记录）
-- uuid字段用于客户端去重，确保同步时不重复插入
-- status=0为软删除，数据保留用于同步标记
CREATE TABLE IF NOT EXISTS `record` (
    `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '记录ID',
    `uuid`        CHAR(36)        NOT NULL COMMENT '客户端UUID（用于去重同步）',
    `user_id`     BIGINT UNSIGNED NOT NULL COMMENT '所属用户',
    `ledger_id`   BIGINT UNSIGNED DEFAULT NULL COMMENT '所属账本（预留）',
    `category_id` BIGINT UNSIGNED NOT NULL COMMENT '分类ID',
    `title`       VARCHAR(100)    NOT NULL COMMENT '标题',
    `amount`      DECIMAL(12,2)   NOT NULL COMMENT '金额（正数）',
    `type`        ENUM('income', 'expense') NOT NULL COMMENT '类型: income=收入/expense=支出',
    `note`        VARCHAR(500)    DEFAULT '' COMMENT '备注',
    `record_date` DATE            NOT NULL COMMENT '记录日期',
    `client_created_at` DATETIME  DEFAULT NULL COMMENT '客户端创建时间（用于同步排序）',
    `status`      TINYINT         NOT NULL DEFAULT 1 COMMENT '状态: 0=删除, 1=正常',
    `created_at`  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at`  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_uuid` (`uuid`),
    KEY `idx_user_id` (`user_id`),
    KEY `idx_ledger_id` (`ledger_id`),
    KEY `idx_category_id` (`category_id`),
    KEY `idx_record_date` (`record_date`),
    KEY `idx_user_date` (`user_id`, `record_date`),
    KEY `idx_client_created` (`client_created_at`),
    CONSTRAINT `fk_record_user` FOREIGN KEY (`user_id`) REFERENCES `user`(`id`) ON DELETE CASCADE,
    CONSTRAINT `fk_record_category` FOREIGN KEY (`category_id`) REFERENCES `category`(`id`),
    CONSTRAINT `fk_record_ledger` FOREIGN KEY (`ledger_id`) REFERENCES `ledger`(`id`) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='记账记录表';

-- 预算表
-- category_id=NULL表示总预算，有值表示按分类设置预算
-- period_type控制预算周期：daily=按天, weekly=按周, monthly=按月
CREATE TABLE IF NOT EXISTS `budget` (
    `id`              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '预算ID',
    `user_id`         BIGINT UNSIGNED NOT NULL COMMENT '所属用户',
    `category_id`     BIGINT UNSIGNED DEFAULT NULL COMMENT '分类ID（NULL=总预算）',
    `amount`          DECIMAL(12,2)   NOT NULL COMMENT '预算金额',
    `period_type`     ENUM('daily', 'weekly', 'monthly') NOT NULL COMMENT '周期类型: daily/weekly/monthly',
    `start_date`      DATE            NOT NULL COMMENT '预算开始日期',
    `end_date`        DATE            DEFAULT NULL COMMENT '预算结束日期（NULL=永久）',
    `alert_threshold` TINYINT         NOT NULL DEFAULT 80 COMMENT '预警阈值百分比（如80表示达到80%时预警）',
    `status`          TINYINT         NOT NULL DEFAULT 1,
    `created_at`      DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at`      DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_user_id` (`user_id`),
    KEY `idx_category_id` (`category_id`),
    KEY `idx_period` (`period_type`, `start_date`),
    CONSTRAINT `fk_budget_user` FOREIGN KEY (`user_id`) REFERENCES `user`(`id`) ON DELETE CASCADE,
    CONSTRAINT `fk_budget_category` FOREIGN KEY (`category_id`) REFERENCES `category`(`id`) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='预算表';

-- Token表（管理用户登录态）
-- 用于服务端验证JWT有效性，支持多设备登录
CREATE TABLE IF NOT EXISTS `user_token` (
    `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `user_id`     BIGINT UNSIGNED NOT NULL COMMENT '所属用户',
    `token`       VARCHAR(500)    NOT NULL COMMENT 'JWT Token',
    `device_info` VARCHAR(200)    DEFAULT '' COMMENT '设备信息（如: iPhone 15 Pro）',
    `expire_at`   DATETIME        NOT NULL COMMENT '过期时间',
    `status`      TINYINT         NOT NULL DEFAULT 1 COMMENT '状态: 0=失效, 1=有效',
    `created_at`  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_user_id` (`user_id`),
    KEY `idx_token` (`token`(100)),
    CONSTRAINT `fk_token_user` FOREIGN KEY (`user_id`) REFERENCES `user`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户Token表';
