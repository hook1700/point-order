# CLAUDE.md

> 本文件用于指导 AI（Claude / Copilot / Cursor）理解并开发本项目。  
> 任何违反本文件约定的实现，均视为错误实现。

---

## 一、项目定位

本项目是一个 **支持多商户入驻的单体点餐系统（SaaS）**，核心目标：

- ✅ 高并发下单（午高峰）
- ✅ 多商户数据严格隔离
- ✅ 后厨打印稳定可靠
- ✅ 架构简单、可维护、可演进

**技术路线：**

- 单体应用（Monolith）
- 逻辑按业务域拆分
- 不使用分布式事务
- 高并发优先于功能复杂度

---

## 二、技术栈

| 层级         | 技术                     |
| ------------ | ------------------------ |
| 语言         | Go 1.22+                |
| Web 框架     | Gin                      |
| 数据库       | MySQL 8.0               |
| 缓存/原子操作 | Redis 6+                |
| 消息/异步    | Redis Stream             |
| 配置格式     | YAML                     |
| 部署         | Docker / docker-compose  |
| 打印         | 云打印 / 本地 Agent      |

---

## 三、项目结构（强制）

```text
point-order/
├── cmd/
│   └── server/
│       └── main.go
│
├── internal/
│   ├── order/              # 订单（核心域）
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   ├── model.go
│   │   ├── dto.go
│   │   └── validator.go
│   │
│   ├── product/            # 菜品域
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   └── model.go
│   │
│   ├── shop/               # 商户域
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   └── model.go
│   │
│   ├── stock/              # 库存域（Redis）
│   │   ├── service.go
│   │   ├── redis_stock.go
│   │   └── lua/
│   │       └── decr_stock.lua
│   │
│   ├── print/              # 打印域
│   │   ├── producer.go
│   │   ├── consumer.go
│   │   ├── task.go
│   │   └── printer.go
│   │
│   ├── auth/               # 认证
│   │   ├── middleware.go
│   │   └── jwt.go
│   │
│   └── common/             # 公共基础设施
│       ├── config/
│       ├── db/
│       ├── redis/
│       ├── mq/
│       ├── limiter/
│       └── response/
│
├── pkg/                    # 可复用工具包
│   ├── logger/
│   ├── errcode/
│   ├── utils/
│   └── snowflake/
│
├── configs/                # 配置文件
│   ├── config.dev.yaml
│   ├── config.test.yaml
│   └── config.prod.yaml
│
├── scripts/
│   ├── sql/                # 数据库迁移脚本
│   └── deploy/
│
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── README.md
```

**强制规则：**

- ❌ 禁止 controller / service / dao 三层分包
- ✅ 必须按 **业务域（order / product / print / ...）** 组织代码
- ✅ 每个 Domain 至少包含：`handler.go`、`service.go`、`repository.go`、`model.go`

---

## 四、架构原则（必须遵守）

### 4.1 单体但逻辑隔离

- 所有业务代码位于 `internal/`
- Domain 之间**只允许通过 Go interface 调用**
- 禁止跨 Domain 直接操作数据库

### 4.2 多商户隔离（shop_id）

- 所有业务表必须包含 `shop_id` 字段
- 所有 SQL 查询必须携带 `shop_id` 条件
- 禁止跨商户数据访问

### 4.3 高并发设计

**下单链路：**

```text
HTTP Request → Rate Limit(shop_id) → Redis Lua 扣库存 → MySQL 落库 → 异步推打印 → 响应
```

- 响应时间目标 < 50ms

**禁止行为：**

- ❌ 下单同步调用打印机
- ❌ 使用数据库事务扣库存
- ❌ 使用分布式锁（必须使用 Redis Lua）

---

## 五、Domain 间通信规则

### 5.1 通信方式

Domain 之间通过 **Go interface + 依赖注入** 通信：

```go
// internal/order/service.go
type StockChecker interface {
    DecrStock(ctx context.Context, shopID int64, items []StockItem) error
}

type OrderService struct {
    stockChecker StockChecker  // 注入 stock domain 的实现
    repo         OrderRepository
}
```

### 5.2 依赖方向（强制）

```text
order → stock      ✅ 订单依赖库存
order → print      ✅ 订单触发打印
print → order      ❌ 禁止反向依赖
stock → order      ❌ 禁止反向依赖
product → stock    ✅ 商品管理库存
common ← 所有域    ✅ 公共基础设施可被任何域依赖
```

### 5.3 禁止事项

- ❌ 禁止 Domain A 直接 import Domain B 的 repository
- ❌ 禁止 Domain A 直接操作 Domain B 的数据库表
- ❌ 禁止循环依赖

---

## 六、核心业务流程

### 6.1 下单流程

```text
HTTP Request
    ↓
Gin Handler（参数校验）
    ↓
Rate Limit（Redis，按 shop_id 限流）
    ↓
Redis Lua 原子扣库存
    ↓ 失败 → 直接返回库存不足
MySQL 创建订单（本地事务，含订单主表 + 明细表）
    ↓ 失败 → Redis 回补库存
Push Print Task（Redis Stream，异步）
    ↓
Response Success
```

### 6.2 后厨打印流程

```text
下单成功 → 写入 Redis Stream
    ↓
Consumer 异步消费（消费者组）
    ↓
调用打印机 API
    ├── 成功 → ACK 消息
    └── 失败 → 重试（最多 3 次，指数退避）
              └── 仍失败 → 写入死信队列 + 告警
```

**核心原则：**

- 打印失败 **不影响** 订单状态
- 支持人工补打（从死信队列重新触发）

---

## 七、库存设计（强制）

### 7.1 存储

- 库存 **只存在于 Redis**（热数据）
- MySQL `product` 表的 `stock` 字段仅作为基准参考

### 7.2 Key 规范

```text
shop:{shopId}:stock:{skuId}    → integer（当前库存数）
```

### 7.3 Lua 脚本行为

- 库存不足 → 返回失败码，不扣减
- 扣减成功 → 返回剩余库存
- 不回滚、不重试、不加锁

### 7.4 库存补偿与容灾

| 场景                    | 策略                                      |
| ----------------------- | ----------------------------------------- |
| 订单创建失败（MySQL）   | Redis INCRBY 回补已扣库存                  |
| Redis 宕机              | 服务降级，返回"系统繁忙"，拒绝下单          |
| Redis 重启后数据丢失     | 从 MySQL `product.stock` 字段重新加载       |
| 日终对账                | 定时任务比对 Redis 库存与 MySQL 订单扣减总量 |

### 7.5 库存初始化

```text
商户上架商品 → 写 MySQL product.stock → SYNC 到 Redis
商户修改库存 → 同时更新 MySQL + Redis（以 Redis 为准）
```

---

## 八、打印重试策略

| 参数       | 值                          |
| ---------- | --------------------------- |
| 最大重试   | 3 次                        |
| 退避策略   | 指数退避（2s → 4s → 8s）    |
| 超时时间   | 单次打印调用 5s             |
| 死信队列   | `print:dead_letter:{shopId}` |
| 告警方式   | 日志 WARN + 后台通知        |

---

## 九、API 规范

### 9.1 URL 规范

```http
POST   /api/v1/shops/{shopId}/orders          # 创建订单
GET    /api/v1/shops/{shopId}/orders/{orderId} # 查询订单
GET    /api/v1/shops/{shopId}/products         # 菜品列表
PUT    /api/v1/shops/{shopId}/products/{id}    # 更新菜品
POST   /api/v1/shops/{shopId}/print/retry      # 手动补打
```

### 9.2 响应格式

```json
{
  "code": 0,
  "msg": "success",
  "data": {},
  "traceId": "abc123"
}
```

- `code = 0` 表示成功
- `code ≠ 0` 表示业务错误
- `traceId` 用于日志追踪

### 9.3 分页响应

```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "list": [],
    "total": 100,
    "page": 1,
    "pageSize": 20
  }
}
```

---

## 十、错误码体系

### 10.1 规则

- 错误码为 **int 类型**，按 Domain 划分范围
- `0` = 成功
- 负数 = 系统级错误

### 10.2 范围划分

| 范围          | Domain   | 说明       |
| ------------- | -------- | ---------- |
| 0             | —        | 成功       |
| -1 ~ -99     | common   | 系统级错误  |
| 1000 ~ 1999  | order    | 订单错误   |
| 2000 ~ 2999  | product  | 商品错误   |
| 3000 ~ 3999  | stock    | 库存错误   |
| 4000 ~ 4999  | print    | 打印错误   |
| 5000 ~ 5999  | shop     | 商户错误   |
| 6000 ~ 6999  | auth     | 认证错误   |

### 10.3 核心错误码

```go
// pkg/errcode/errcode.go

// 系统级
const (
    Success          = 0
    ErrInternal      = -1   // 系统内部错误
    ErrParam         = -2   // 参数错误
    ErrUnauthorized  = -3   // 未授权
    ErrRateLimit     = -4   // 请求过于频繁
)

// 订单
const (
    ErrOrderCreate     = 1001  // 订单创建失败
    ErrOrderNotFound   = 1002  // 订单不存在
    ErrOrderStatus     = 1003  // 订单状态不允许此操作
)

// 库存
const (
    ErrStockInsufficient = 3001  // 库存不足
    ErrStockNotFound     = 3002  // SKU 不存在
)
```

---

## 十一、错误处理

- 业务错误：返回对应 `code` + 用户可读的 `msg`
- 系统错误：记录日志（含 traceId），返回统一 `ErrInternal`
- ❌ 禁止 panic 传播到 Gin 层（全局 Recovery 中间件兜底）
- ✅ 所有 error 必须向上传递或记录，禁止吞掉

---

## 十二、配置管理

### 12.1 格式与目录

- 使用 YAML 格式
- 配置文件位于 `configs/` 目录
- 通过环境变量 `APP_ENV` 选择配置文件

```yaml
# configs/config.dev.yaml
server:
  port: 8080
  mode: debug

mysql:
  host: localhost
  port: 3306
  db: point_order
  user: root
  password: ""         # dev 环境可明文
  max_open_conns: 50
  max_idle_conns: 10

redis:
  addr: localhost:6379
  password: ""
  db: 0
  pool_size: 100

jwt:
  secret: "dev-secret"
  expire: 24h
```

### 12.2 敏感配置

- 生产环境敏感字段（密码、Secret）通过 **环境变量** 注入
- 配置结构体支持 `env` tag 覆盖
- ❌ 禁止将生产密码提交到 Git

---

## 十三、数据库规范

### 13.1 命名规范

| 对象   | 规则                          | 示例                    |
| ------ | ----------------------------- | ----------------------- |
| 表名   | 蛇形复数                      | `orders`, `order_items` |
| 字段名 | 蛇形                          | `shop_id`, `created_at` |
| 索引   | `idx_{表}_{字段}`             | `idx_orders_shop_id`    |
| 唯一索引 | `uk_{表}_{字段}`            | `uk_orders_order_no`    |

### 13.2 公共字段（所有表必须）

```sql
shop_id     BIGINT       NOT NULL COMMENT '商户ID',
created_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
updated_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
```

### 13.3 SQL 规范

- ❌ 禁止 `SELECT *`，必须明确列名
- ❌ 禁止无 `shop_id` 条件的查询
- ✅ 所有查询必须命中索引（EXPLAIN 验证）
- ✅ 批量插入使用 `INSERT INTO ... VALUES (...), (...)`
- ✅ 大表查询必须分页（默认 pageSize ≤ 50）

### 13.4 迁移策略

- 迁移脚本位于 `scripts/sql/`
- 文件命名：`V{版本号}__{描述}.sql`（如 `V001__create_orders.sql`）
- 每个迁移文件包含 UP 语句
- ❌ 禁止修改已执行的迁移文件

---

## 十四、日志规范

### 14.1 格式

使用 **结构化 JSON 日志**（推荐 `zap`）：

```json
{
  "level": "info",
  "ts": "2024-01-01T12:00:00Z",
  "msg": "order created",
  "traceId": "abc123",
  "shopId": 1001,
  "orderId": "1234567890",
  "latency": "23ms"
}
```

### 14.2 级别使用

| 级别  | 场景                                   |
| ----- | -------------------------------------- |
| DEBUG | 开发调试信息，生产环境关闭               |
| INFO  | 关键业务事件（下单成功、打印完成）        |
| WARN  | 可恢复异常（打印重试、限流触发）          |
| ERROR | 不可恢复错误（DB 连接失败、数据不一致）   |

### 14.3 脱敏规则

- ❌ 禁止记录用户手机号明文（保留前3后4）
- ❌ 禁止记录密码、Token 全文
- ✅ 关键业务日志必须包含 `traceId` + `shopId`

---

## 十五、测试约定

### 15.1 文件位置

- 测试文件与源码同目录：`internal/order/service_test.go`
- 测试辅助/fixture：`internal/order/testdata/`

### 15.2 测试类型

| 类型     | 要求                                  | 目标覆盖率 |
| -------- | ------------------------------------- | ---------- |
| 单元测试 | Mock 外部依赖（Redis/MySQL），测试业务逻辑 | ≥ 70%      |
| 集成测试 | 使用 Docker 启动真实依赖                | 核心链路    |

### 15.3 Mock 策略

- 使用 **Go interface + 手写 Mock** 或 `gomock`
- Repository 层通过 interface 抽象，Service 层可独立测试
- Redis 操作通过 `miniredis` 模拟

```go
// internal/order/service_test.go
type mockStockChecker struct{}

func (m *mockStockChecker) DecrStock(ctx context.Context, shopID int64, items []StockItem) error {
    return nil // 模拟扣库存成功
}
```

### 15.4 测试命名

```go
func TestOrderService_CreateOrder_Success(t *testing.T) {}
func TestOrderService_CreateOrder_StockInsufficient(t *testing.T) {}
```

---

## 十六、性能目标（4 核 4G）

| 接口       | 目标 QPS   |
| ---------- | ---------- |
| 查询菜品   | ≥ 3000     |
| 创建订单   | 500 ~ 1000 |
| 打印回调   | ≥ 2000     |

> 瓶颈在 Redis 和 MySQL，Gin 本身不是瓶颈。

**优化手段：**

- 菜品列表 → Redis 缓存（TTL 60s）
- 连接池预热（MySQL max_open = 50, Redis pool = 100）
- 批量写入优于逐条写入

---

## 十七、禁止事项（非常重要）

| ❌ 禁止                | 原因                     |
| ---------------------- | ------------------------ |
| 微服务拆分             | 项目定位为单体            |
| 分布式事务             | 增加复杂度，收益不大      |
| 下单同步打印           | 阻塞主流程               |
| 跨商户 SQL             | 数据隔离要求              |
| Handler 写业务逻辑     | Handler 只做参数校验+调用 Service |
| `SELECT *`            | 性能 + 可维护性           |
| controller/service/dao 分层 | 本项目按业务域组织    |
| 使用分布式锁           | 必须用 Redis Lua          |
| 吞掉 error            | 所有错误必须处理或传递     |

---

## 十八、AI 编码约定

### 18.1 代码组织

- 新代码必须放在 `internal/<domain>/`
- Redis Lua 脚本必须放在 `internal/stock/lua/`
- 错误码定义在 `pkg/errcode/`
- 工具函数放 `pkg/utils/`

### 18.2 命名规范

| 对象        | 风格        | 示例                      |
| ----------- | ----------- | ------------------------- |
| 文件名      | 蛇形        | `redis_stock.go`          |
| 结构体      | 大驼峰      | `OrderService`            |
| 接口        | 大驼峰+er   | `StockChecker`            |
| 私有方法    | 小驼峰      | `buildOrderItems`         |
| 常量        | 大驼峰      | `MaxRetryCount`           |
| 包名        | 小写单词    | `order`, `errcode`        |

### 18.3 通用规则

- 所有时间使用 **UTC**
- 所有业务 ID 使用 **Snowflake**（int64）
- 所有金额使用 **分（int64）**，不使用浮点数
- Context 必须贯穿整个调用链
- 函数第一个参数为 `ctx context.Context`（如需要）

---

## 十九、Git 约定

### 19.1 分支规范

```text
main            # 生产分支
develop         # 开发主分支
feat/{描述}     # 新功能  feat/order-create
fix/{描述}      # 修复    fix/stock-race-condition
refactor/{描述} # 重构
```

### 19.2 Commit Message

```text
类型(域): 简短描述

feat(order): 实现创建订单接口
fix(stock): 修复并发扣库存竞态问题
refactor(print): 重构打印重试逻辑
docs: 更新 CLAUDE.md
```

---

## 二十、业务优先级（AI 判断用）

当需求冲突时，按以下优先级决策：

1. **下单不超卖** — 库存正确性最高优先
2. **数据不串店** — 多租户隔离是底线
3. **打印不阻塞** — 异步解耦，不影响主流程
4. **高并发稳定** — 性能可预测，不因负载崩溃
5. **代码结构清晰** — 可维护、可演进

---

## 二十一、备注

本文件用于指导 AI 在生成代码、重构、代码评审时做出**正确决策**。  
任何实现若违反本文件约定，应被视为错误实现。

如需修改本文件，请确保团队 Review 后更新。
