# Point Order - 多商户点餐系统

![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go)
![License](https://img.shields.io/badge/license-MIT-blue)

一个支持多商户入驻的**高并发点餐系统（SaaS）**，采用单体架构设计，专注于提供稳定可靠的点餐服务。

---

## 📋 目录

- [项目简介](#项目简介)
- [核心特性](#核心特性)
- [系统架构](#系统架构)
- [技术栈](#技术栈)
- [项目结构](#项目结构)
- [数据库设计](#数据库设计)
- [快速开始](#快速开始)
- [API 文档](#api-文档)
- [配置说明](#配置说明)
- [部署指南](#部署指南)
- [性能目标](#性能目标)

---

## 项目简介

Point Order 是一个面向餐饮行业的多商户点餐系统，支持多家商户同时入驻使用。系统采用**单体架构**设计，通过领域驱动设计（DDD）实现业务逻辑的有效隔离，在保证系统简洁性的同时，能够满足高并发场景下的性能需求。

### 适用场景

- 🍜 餐饮门店点餐系统
- 🏪 多商户外卖平台
- ☕ 咖啡店订单管理
- 🍰 烘焙店在线订购

---

## 核心特性

### 🚀 高并发处理能力

- **Redis Lua 脚本原子扣库存**：避免超卖问题
- **按商户限流**：保护系统稳定性
- **异步打印**：订单创建后立即响应，后厨打印异步处理

### 🔐 多租户数据隔离

- 所有业务数据均携带 `shop_id` 字段
- 所有 SQL 查询强制携带 `shop_id` 条件
- JWT Token 绑定商户身份，防止跨商户数据访问

### 📄 可靠的后厨打印

- 基于 Redis Stream 的打印任务队列
- 失败自动重试（指数退避策略）
- 死信队列 + 人工补打机制

### 💡 简洁的架构设计

- 单体应用，部署简单
- 按业务域组织代码，逻辑清晰
- 不使用分布式事务，降低系统复杂度

---

## 系统架构

### 架构图

```
┌─────────────────────────────────────────────────────────────┐
│                        Client (商户端)                      │
└─────────────────────┬─────────────────────────────────────┘
                      │ HTTP/HTTPS
                      ▼
┌─────────────────────────────────────────────────────────────┐
│                    Gin Web Framework                       │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐ │
│  │  Auth    │  │  Shop    │  │ Product  │  │  Order   │ │
│  │ Middleware│  │ Handler  │  │ Handler  │  │ Handler  │ │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘ │
└─────────────────────┬─────────────────────────────────────┘
                      │
          ┌───────────┼───────────┐
          ▼           ▼           ▼
    ┌──────────┐ ┌──────────┐ ┌──────────┐
    │  Service │ │  Service │ │  Service │
    │  Layer   │ │  Layer   │ │  Layer   │
    └────┬─────┘ └────┬─────┘ └────┬─────┘
         │             │             │
         └─────────────┼─────────────┘
                       ▼
              ┌────────────────┐
              │  Repository    │
              │  (Data Layer)  │
              └────────┬───────┘
                       │
          ┌────────────┼────────────┐
          ▼            ▼            ▼
    ┌──────────┐ ┌──────────┐ ┌──────────┐
    │  MySQL   │ │  Redis   │ │  Stream  │
    │ (存储)   │ │ (缓存)   │ │ (队列)   │
    └──────────┘ └──────────┘ └──────────┘
```

### 下单流程

```
HTTP Request
    ↓
Gin Handler（参数校验）
    ↓
Rate Limit（Redis，按 shop_id 限流）
    ↓
Redis Lua 原子扣库存
    ↓ 失败 → 直接返回库存不足
MySQL 创建订单（本地事务）
    ↓ 失败 → Redis 回补库存
Push Print Task（Redis Stream，异步）
    ↓
Response Success
```

### 打印流程

```
下单成功 → 写入 Redis Stream
    ↓
Consumer 异步消费（消费者组）
    ↓
调用打印机 API
    ├── 成功 → ACK 消息
    └── 失败 → 重试（最多 3 次，指数退避）
              └── 仍失败 → 写入死信队列 + 告警
```

---

## 技术栈

| 层级         | 技术                          |
| ------------ | ----------------------------- |
| 语言         | Go 1.22+                      |
| Web 框架     | Gin                           |
| 数据库       | MySQL 8.0                     |
| 缓存/原子操作 | Redis 6+                      |
| 消息/异步    | Redis Stream                  |
| 认证         | JWT (golang-jwt)              |
| 日志         | zap                          |
| 配置格式     | YAML                          |
| 部署         | Docker / docker-compose       |
| 打印         | 云打印 / 本地 Agent           |
| ID 生成      | Sonyflake (分布式 ID)         |

---

## 项目结构

```
point-order/
├── cmd/
│   └── server/
│       └── main.go                 # 应用入口
│
├── internal/                       # 内部业务代码
│   ├── order/                      # 订单域（核心）
│   │   ├── handler.go              # HTTP 处理器
│   │   ├── service.go              # 业务逻辑
│   │   ├── repository.go           # 数据访问
│   │   ├── model.go                # 数据模型
│   │   ├── dto.go                  # 数据传输对象
│   │   └── validator.go            # 参数校验
│   │
│   ├── product/                    # 商品域
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   └── model.go
│   │
│   ├── shop/                       # 商户域
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   └── model.go
│   │
│   ├── stock/                      # 库存域（Redis）
│   │   ├── service.go
│   │   ├── redis_stock.go
│   │   └── lua/
│   │       └── decr_stock.lua     # 原子扣库存 Lua 脚本
│   │
│   ├── print/                      # 打印域
│   │   ├── producer.go             # 打印任务生产者
│   │   ├── consumer.go             # 打印任务消费者
│   │   ├── task.go                 # 打印任务模型
│   │   └── printer.go              # 打印机接口
│   │
│   ├── auth/                       # 认证模块
│   │   ├── middleware.go           # Gin 中间件
│   │   └── jwt.go                  # JWT 管理
│   │
│   └── common/                     # 公共基础设施
│       ├── config/                  # 配置管理
│       ├── db/                     # 数据库连接
│       ├── redis/                  # Redis 连接
│       ├── mq/                     # 消息队列（Redis Stream）
│       ├── limiter/                # 限流器
│       └── response/               # HTTP 响应封装
│
├── pkg/                            # 可复用工具包
│   ├── logger/                     # 日志工具
│   ├── errcode/                    # 错误码定义
│   ├── utils/                      # 通用工具函数
│   └── snowflake/                  # 分布式 ID 生成
│
├── configs/                        # 配置文件
│   ├── config.dev.yaml             # 开发环境配置
│   └── config.prod.yaml            # 生产环境配置
│
├── scripts/
│   ├── sql/                        # 数据库迁移脚本
│   │   ├── V001__create_shops.sql
│   │   ├── V002__create_products.sql
│   │   └── V003__create_orders.sql
│   └── deploy/                     # 部署脚本
│
├── docs/                           # 文档
│   ├── deploy-local.md
│   ├── deploy-local-no-docker.md
│   └── deploy-tencent-cloud.md
│
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── README.md
```

---

## 数据库设计

### 核心表结构

#### 1. 商户表 (shops)

| 字段       | 类型         | 说明                    |
| ---------- | ------------ | ----------------------- |
| id         | BIGINT       | 商户ID (Snowflake)      |
| name       | VARCHAR(50)  | 商户名称                |
| phone      | VARCHAR(11)  | 手机号（唯一）          |
| password   | VARCHAR(64)  | 密码 (SHA256)           |
| status     | TINYINT      | 状态: 1=正常 0=禁用     |
| created_at | DATETIME     | 创建时间                |
| updated_at | DATETIME     | 更新时间                |

#### 2. 商品表 (products)

| 字段        | 类型         | 说明                    |
| ----------- | ------------ | ----------------------- |
| id          | BIGINT       | 商品ID (Snowflake)      |
| shop_id     | BIGINT       | 商户ID                  |
| name        | VARCHAR(100) | 商品名称                |
| price       | BIGINT       | 价格（分）              |
| stock       | INT          | 基准库存                |
| category_id | BIGINT       | 分类ID                  |
| image       | VARCHAR(255) | 图片URL                 |
| status      | TINYINT      | 状态: 1=上架 0=下架     |
| created_at  | DATETIME     | 创建时间                |
| updated_at  | DATETIME     | 更新时间                |

#### 3. 订单表 (orders)

| 字段        | 类型         | 说明                              |
| ----------- | ------------ | --------------------------------- |
| id          | BIGINT       | 订单ID (Snowflake)                |
| shop_id     | BIGINT       | 商户ID                            |
| order_no    | VARCHAR(32)  | 订单号（唯一）                    |
| status      | TINYINT      | 状态: 1=待制作 2=制作中 3=已完成 4=已取消 |
| total_amount| BIGINT       | 总金额（分）                      |
| item_count  | INT          | 商品数量                          |
| remark      | VARCHAR(200) | 备注                              |
| created_at  | DATETIME     | 创建时间                          |
| updated_at  | DATETIME     | 更新时间                          |

#### 4. 订单明细表 (order_items)

| 字段      | 类型         | 说明                    |
| --------- | ------------ | ----------------------- |
| id        | BIGINT       | 明细ID (Snowflake)      |
| order_id  | BIGINT       | 订单ID                  |
| shop_id   | BIGINT       | 商户ID                  |
| product_id| BIGINT       | 商品ID                  |
| name      | VARCHAR(100) | 商品名称（快照）        |
| price     | BIGINT       | 单价（分，快照）        |
| quantity  | INT          | 数量                    |
| amount    | BIGINT       | 小计（分）              |

---

## 快速开始

### 环境要求

- Go 1.22+
- MySQL 8.0+
- Redis 6+

### 本地开发

1. **克隆项目**

```bash
git clone <repository-url>
cd point-order
```

2. **初始化数据库**

```bash
# 创建数据库
mysql -u root -p -e "CREATE DATABASE point_order CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

# 执行迁移脚本
mysql -u root -p point_order < scripts/sql/V001__create_shops.sql
mysql -u root -p point_order < scripts/sql/V002__create_products.sql
mysql -u root -p point_order < scripts/sql/V003__create_orders.sql
```

3. **配置环境变量**

```bash
# 复制配置模板
cp configs/config.dev.yaml configs/config.local.yaml

# 修改配置（根据本地环境调整）
vim configs/config.local.yaml
```

4. **启动服务**

```bash
# 设置环境变量
export APP_ENV=dev

# 运行服务
go run cmd/server/main.go
```

### 使用 Docker Compose

```bash
# 启动所有服务（MySQL + Redis + App）
docker-compose up -d

# 查看日志
docker-compose logs -f app

# 停止服务
docker-compose down
```

---

## API 文档

### 认证方式

所有 API 使用 JWT Bearer Token 认证：

```
Authorization: Bearer <token>
```

### 接口列表

#### 认证相关

| 方法 | 路径                          | 说明         |
| ---- | ----------------------------- | ------------ |
| POST | `/api/v1/auth/register`       | 商户注册     |
| POST | `/api/v1/auth/login`          | 商户登录     |

#### 商品管理

| 方法 | 路径                                      | 说明         |
| ---- | ----------------------------------------- | ------------ |
| GET  | `/api/v1/shops/:shopId/products`          | 商品列表     |
| POST | `/api/v1/shops/:shopId/products`          | 创建商品     |
| PUT  | `/api/v1/shops/:shopId/products/:id`      | 更新商品     |
| DEL  | `/api/v1/shops/:shopId/products/:id`      | 删除商品     |

#### 订单管理

| 方法 | 路径                                      | 说明         |
| ---- | ----------------------------------------- | ------------ |
| POST | `/api/v1/shops/:shopId/orders`            | 创建订单     |
| GET  | `/api/v1/shops/:shopId/orders/:orderId`   | 查询订单     |

### 响应格式

**成功响应：**

```json
{
  "code": 0,
  "msg": "success",
  "data": {},
  "traceId": "abc123"
}
```

**错误响应：**

```json
{
  "code": 1001,
  "msg": "订单创建失败",
  "data": null,
  "traceId": "abc123"
}
```

### 错误码说明

| 错误码 | 说明               |
| ------ | ------------------ |
| 0      | 成功               |
| -1     | 系统内部错误       |
| -2     | 参数错误           |
| -3     | 未授权             |
| -4     | 请求过于频繁       |
| 1001   | 订单创建失败       |
| 1002   | 订单不存在         |
| 3001   | 库存不足           |
| 5001   | 商户已存在         |
| 5002   | 商户登录失败       |

---

## 配置说明

配置文件位于 `configs/` 目录，支持多环境配置：

```yaml
# config.dev.yaml
server:
  port: 8080
  mode: debug

mysql:
  host: localhost
  port: 3306
  db: point_order
  user: root
  password: "123456"
  max_open_conns: 50
  max_idle_conns: 10

redis:
  addr: localhost:6379
  password: ""
  db: 0
  pool_size: 100

jwt:
  secret: "dev-jwt-secret-key"
  expire: 24h
```

通过环境变量 `APP_ENV` 切换配置文件：

```bash
export APP_ENV=dev    # 使用 config.dev.yaml
export APP_ENV=prod   # 使用 config.prod.yaml
```

---

## 部署指南

详细部署文档请参考：

- [本地部署（Docker）](docs/deploy-local.md)
- [本地部署（无 Docker）](docs/deploy-local-no-docker.md)
- [腾讯云部署](docs/deploy-tencent-cloud.md)

---

## 性能目标

| 接口       | 目标 QPS   |
| ---------- | ---------- |
| 查询菜品   | ≥ 3000     |
| 创建订单   | 500 ~ 1000 |
| 打印回调   | ≥ 2000     |

### 优化手段

- 菜品列表 → Redis 缓存（TTL 60s）
- 连接池预热（MySQL max_open = 50, Redis pool = 100）
- 批量写入优于逐条写入
- 下单链路响应时间目标 < 50ms

---

## 库存设计

### 存储策略

- 库存 **只存在于 Redis**（热数据）
- MySQL `product` 表的 `stock` 字段仅作为基准参考

### Key 规范

```
shop:{shopId}:stock:{skuId}    → integer（当前库存数）
```

### Lua 脚本保证原子性

库存扣减使用 Redis Lua 脚本，保证原子性：

```lua
-- 第一轮：检查所有 SKU 库存是否充足
for i = 1, keyCount do
    local stock = redis.call('GET', KEYS[i])
    if stock == false then
        return {-2, i}  -- SKU 不存在
    end
    if tonumber(stock) < tonumber(ARGV[i]) then
        return {-1, i}  -- 库存不足
    end
end

-- 第二轮：执行扣减
for i = 1, keyCount do
    redis.call('DECRBY', KEYS[i], tonumber(ARGV[i]))
end
```

---

## 开发规范

### 代码组织

- 按 **业务域** 组织代码，而非传统的 controller/service/dao 分层
- 每个 Domain 至少包含：`handler.go`、`service.go`、`repository.go`、`model.go`
- Domain 之间通过 **Go interface + 依赖注入** 通信

### 命名规范

| 对象     | 风格     | 示例           |
| -------- | -------- | -------------- |
| 文件名   | 蛇形     | `redis_stock.go` |
| 结构体   | 大驼峰   | `OrderService` |
| 接口     | 大驼峰+er| `StockChecker` |
| 常量     | 大驼峰   | `MaxRetryCount`|
| 包名     | 小写     | `order`       |

### Git 提交规范

```
feat(order): 实现创建订单接口
fix(stock): 修复并发扣库存竞态问题
refactor(print): 重构打印重试逻辑
docs: 更新 README.md
```

---

## 许可证

MIT License

---

## 联系方式

如有问题或建议，欢迎提交 Issue 或 Pull Request。

**项目维护者**: Point Order Team
