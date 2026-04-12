# ios-ledger REST API 接口设计 v1.0

## 基本信息

- 基础路径: `/api/v1`
- 认证方式: Bearer Token (JWT)
- 数据格式: JSON
- 字符编码: UTF-8

## 统一响应格式

所有接口返回统一的JSON结构:

```json
{
    "code": 200,           // 业务状态码
    "message": "success",  // 提示信息
    "data": {}             // 业务数据（可选）
}
```

### 业务状态码说明

| 状态码 | 含义 |
|--------|------|
| 200 | 请求成功 |
| 201 | 创建成功 |
| 400 | 请求参数错误 |
| 401 | 未登录或Token过期 |
| 403 | 无权限 |
| 404 | 资源不存在 |
| 409 | 资源冲突（如重复注册） |
| 500 | 服务端错误 |

---

## 1. 用户模块 (/api/v1/user)

### POST /user/register - 注册

**请求:**
```json
{
    "username": "张三",
    "email": "zhangsan@example.com",
    "password": "123456",
    "uuid": "550e8400-e29b-41d4-a716-446655440000"
}
```

**响应:**
```json
{
    "code": 200,
    "data": {
        "user_id": 1,
        "token": "eyJhbGciOiJIUzI1NiIs..."
    }
}
```

### POST /user/login - 登录

**请求:**
```json
{
    "email": "zhangsan@example.com",
    "password": "123456",
    "uuid": "550e8400-e29b-41d4-a716-446655440000"
}
```

**响应:**
```json
{
    "code": 200,
    "data": {
        "user_id": 1,
        "token": "eyJhbGciOiJIUzI1NiIs...",
        "vip_level": 0
    }
}
```

### POST /user/logout - 登出

需要在请求头中携带 Token。

**Headers:**
```
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
```

**响应:**
```json
{
    "code": 200,
    "message": "success"
}
```

### GET /user/profile - 获取用户信息

需要 Token。

**响应:**
```json
{
    "code": 200,
    "data": {
        "id": 1,
        "username": "张三",
        "email": "zhangsan@example.com",
        "avatar_url": "https://...",
        "vip_level": 0,
        "created_at": "2025-04-12T10:00:00"
    }
}
```

### PUT /user/profile - 更新用户信息

需要 Token。

**请求:**
```json
{
    "username": "李四",
    "avatar_url": "https://..."
}
```

---

## 2. 记录模块 (/api/v1/record)

所有记录接口都需要 Token 认证。

### POST /record - 创建记录

**请求:**
```json
{
    "uuid": "660e8400-e29b-41d4-a716-446655440001",
    "category_id": 1,
    "title": "午餐",
    "amount": 25.50,
    "type": "expense",
    "note": "和同事一起吃的",
    "record_date": "2025-04-12"
}
```

**响应:**
```json
{
    "code": 200,
    "data": {
        "id": 1,
        "uuid": "660e8400-e29b-41d4-a716-446655440001",
        "category_id": 1,
        "title": "午餐",
        "amount": 25.50,
        "type": "expense",
        "note": "和同事一起吃的",
        "record_date": "2025-04-12",
        "created_at": "2025-04-12T12:30:00"
    }
}
```

### GET /record - 获取记录列表

**Query 参数:**
- `page`: 页码，默认1
- `size`: 每页数量，默认20
- `type`: 筛选类型 (expense/income)
- `category_id`: 筛选分类ID
- `start_date`: 开始日期 (YYYY-MM-DD)
- `end_date`: 结束日期 (YYYY-MM-DD)

**示例:** `GET /api/v1/record?page=1&size=20&type=expense&start_date=2025-04-01&end_date=2025-04-30`

**响应:**
```json
{
    "code": 200,
    "data": {
        "list": [
            {
                "id": 1,
                "uuid": "660e8400-...",
                "category_id": 1,
                "category_name": "餐饮",
                "category_icon": "fork.knife",
                "title": "午餐",
                "amount": 25.50,
                "type": "expense",
                "note": "和同事一起吃的",
                "record_date": "2025-04-12",
                "created_at": "2025-04-12T12:30:00"
            }
        ],
        "total": 100,
        "page": 1,
        "size": 20
    }
}
```

### GET /record/:id - 获取单条记录

**响应:** 同创建记录响应格式。

### PUT /record/:id - 更新记录

**请求:** 同创建记录的请求格式，只需要传需要更新的字段。

### DELETE /record/:id - 删除记录

软删除，将status设为0。

**响应:**
```json
{
    "code": 200,
    "message": "success"
}
```

### POST /record/sync - 批量同步

用于iOS本地数据批量上传同步。

**请求:**
```json
{
    "records": [
        {
            "uuid": "660e8400-e29b-41d4-a716-446655440001",
            "category_id": 1,
            "title": "午餐",
            "amount": 25.50,
            "type": "expense",
            "note": "",
            "record_date": "2025-04-12"
        },
        {
            "uuid": "770e8400-e29b-41d4-a716-446655440002",
            "category_id": 2,
            "title": "打车",
            "amount": 35.00,
            "type": "expense",
            "note": "加班打车",
            "record_date": "2025-04-12"
        }
    ]
}
```

**响应:**
```json
{
    "code": 200,
    "data": {
        "synced": 2,
        "duplicates": 0,
        "failed": 0
    }
}
```

---

## 3. 分类模块 (/api/v1/category)

所有分类接口都需要 Token 认证。

### GET /category - 获取分类列表

**Query 参数:**
- `type`: 筛选类型 (expense/income)，不传则返回全部

**响应:**
```json
{
    "code": 200,
    "data": {
        "expense": [
            {"id": 1, "name": "餐饮", "icon": "fork.knife", "type": "expense", "is_default": true},
            {"id": 2, "name": "交通", "icon": "car.fill", "type": "expense", "is_default": true}
        ],
        "income": [
            {"id": 11, "name": "工资", "icon": "banknote.fill", "type": "income", "is_default": true}
        ]
    }
}
```

### POST /category - 创建自定义分类

**请求:**
```json
{
    "name": "宠物",
    "icon": "pawprint.fill",
    "type": "expense"
}
```

**响应:**
```json
{
    "code": 200,
    "data": {
        "id": 21,
        "name": "宠物",
        "icon": "pawprint.fill",
        "type": "expense",
        "is_default": false
    }
}
```

### PUT /category/:id - 更新自定义分类

只能更新自己创建的自定义分类。

**请求:**
```json
{
    "name": "宠物用品",
    "icon": "pawprint.fill"
}
```

### DELETE /category/:id - 删除自定义分类

只能删除自己创建的自定义分类。如果该分类下有记录，需要先处理记录。

---

## 4. 预算模块 (/api/v1/budget)

所有预算接口都需要 Token 认证。

### POST /budget - 创建预算

**请求:**
```json
{
    "category_id": null,
    "amount": 3000.00,
    "period_type": "monthly",
    "start_date": "2025-04-01",
    "end_date": "2025-04-30",
    "alert_threshold": 80
}
```

**说明:**
- `category_id` 为 null 表示总预算，有值表示按分类预算
- `period_type`: daily=按天, weekly=按周, monthly=按月
- `alert_threshold`: 预警阈值，如80表示达到80%时触发预警

### GET /budget - 获取预算列表

**Query 参数:**
- `period_type`: 筛选周期类型
- `start_date`: 筛选开始日期

**响应:**
```json
{
    "code": 200,
    "data": [
        {
            "id": 1,
            "category_id": null,
            "category_name": "总预算",
            "amount": 3000.00,
            "spent": 1250.50,
            "remaining": 1749.50,
            "percentage": 41.7,
            "alert": false,
            "period_type": "monthly",
            "start_date": "2025-04-01",
            "end_date": "2025-04-30"
        }
    ]
}
```

### PUT /budget/:id - 更新预算

**请求:**
```json
{
    "amount": 3500.00,
    "alert_threshold": 70
}
```

### DELETE /budget/:id - 删除预算

---

## 5. 统计模块 (/api/v1/statistics)

所有统计接口都需要 Token 认证。

### GET /statistics/monthly - 月度汇总

**Query 参数:**
- `year`: 年份 (如 2025)
- `month`: 月份 (如 4)

**响应:**
```json
{
    "code": 200,
    "data": {
        "year": 2025,
        "month": 4,
        "total_income": 15000.00,
        "total_expense": 8500.50,
        "balance": 6499.50,
        "daily_avg_expense": 283.35,
        "record_count": 156,
        "top_expense_category": {
            "name": "餐饮",
            "amount": 2500.00
        }
    }
}
```

### GET /statistics/category - 分类占比

**Query 参数:**
- `year`: 年份
- `month`: 月份
- `type`: 类型 (expense/income)

**响应:**
```json
{
    "code": 200,
    "data": {
        "total": 8500.50,
        "categories": [
            {"id": 1, "name": "餐饮", "icon": "fork.knife", "amount": 2500.00, "percentage": 29.4},
            {"id": 2, "name": "交通", "icon": "car.fill", "amount": 1200.00, "percentage": 14.1}
        ]
    }
}
```

### GET /statistics/trend - 趋势数据

用于绘制折线图。

**Query 参数:**
- `year`: 年份
- `type`: 类型 (expense/income/both)
- `granularity`: 粒度 (monthly/daily)

**响应:**
```json
{
    "code": 200,
    "data": {
        "labels": ["1月", "2月", "3月", "4月"],
        "income": [12000, 15000, 13000, 15000],
        "expense": [7000, 8000, 9000, 8500]
    }
}
```

---

## 6. 账本模块 (/api/v1/ledger) - 预留扩展

此模块为多账本功能预留，暂不实现。

- `GET /ledger` - 获取账本列表
- `POST /ledger` - 创建账本
- `PUT /ledger/:id` - 更新账本
- `DELETE /ledger/:id` - 删除账本

---

## 7. VIP模块 (/api/v1/vip) - 预留扩展

此模块为VIP功能预留，暂不实现。

- `GET /vip/info` - 获取VIP信息
- `POST /vip/activate` - 激活VIP
- `GET /vip/features` - 获取VIP特权列表

---

## iOS 同步策略说明

### 同步流程

1. **未登录用户**: 数据仅保存在本地（CoreData/SwiftData）
2. **用户登录后**:
   - 调用 `POST /record/sync` 上传本地未同步的记录
   - 服务端根据 `uuid` 去重，已存在的记录跳过
   - 同步成功后标记本地记录为"已同步"
3. **后续新增**:
   - 同时写入本地和调用API写入服务端
   - 如果网络不通，先写本地，下次联网时通过sync接口补同步

### 去重机制

- 每条记录在客户端生成时分配一个 UUID
- 服务端 `record.uuid` 设置了唯一索引
- 同步时先查询uuid是否存在，存在则跳过（duplicates计数+1）
