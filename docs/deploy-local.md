# 本地开发部署文档

## 环境要求

| 软件 | 版本 | 用途 |
|------|------|------|
| Go | 1.22+ | 编译运行 |
| Docker | 20.10+ | 运行 MySQL/Redis |
| Docker Compose | v2+ | 容器编排 |
| Git | 2.x | 代码管理 |

---

## 一、克隆项目

```bash
git clone <repo-url> point-order
cd point-order
```

---

## 二、启动依赖服务

```bash
# 仅启动 MySQL 和 Redis（不启动 app 容器）
docker-compose up -d mysql redis
```

验证服务状态：

```bash
# 检查容器运行状态
docker-compose ps

# 验证 MySQL 连接
docker exec point-order-mysql mysqladmin ping -h localhost -u root -p123456

# 验证 Redis 连接
docker exec point-order-redis redis-cli ping
```

---

## 三、初始化数据库

Docker Compose 会自动执行 `scripts/sql/` 下的 SQL 文件。如需手动执行：

```bash
# 进入 MySQL 容器
docker exec -it point-order-mysql mysql -u root -p123456 point_order

# 或从宿主机执行
mysql -h 127.0.0.1 -P 3306 -u root -p123456 point_order < scripts/sql/V001__create_shops.sql
mysql -h 127.0.0.1 -P 3306 -u root -p123456 point_order < scripts/sql/V002__create_products.sql
mysql -h 127.0.0.1 -P 3306 -u root -p123456 point_order < scripts/sql/V003__create_orders.sql
```

---

## 四、安装 Go 依赖

```bash
go mod download
```

---

## 五、配置文件

本地开发使用 `configs/config.dev.yaml`，默认配置如下：

```yaml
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
  secret: "dev-jwt-secret-key-change-in-prod"
  expire: 24h
```

如需修改，编辑该文件即可。环境变量 `APP_ENV` 默认为 `dev`。

---

## 六、启动服务

```bash
# 方式一：直接运行
go run cmd/server/main.go

# 方式二：先编译再运行
go build -o point-order.exe cmd/server/main.go
./point-order.exe
```

启动成功后输出：

```
server starting on port 8080
redis connected addr=localhost:6379
mysql connected host=localhost port=3306
print consumer started group=print-workers
```

---

## 七、验证接口

### 7.1 健康检查

```bash
curl http://localhost:8080/health
# 响应: {"code":0,"msg":"success","data":{"status":"ok"},"traceId":"..."}
```

### 7.2 注册商户

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "测试店铺",
    "phone": "13800138000",
    "password": "123456"
  }'
```

### 7.3 登录获取 Token

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "13800138000",
    "password": "123456"
  }'
# 响应中获取 token 和 shopId
```

### 7.4 创建商品

```bash
export TOKEN="<登录返回的token>"
export SHOP_ID="<登录返回的shopId>"

curl -X POST http://localhost:8080/api/v1/shops/${SHOP_ID}/products \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${TOKEN}" \
  -d '{
    "name": "红烧肉",
    "price": 3800,
    "stock": 100,
    "categoryId": 1
  }'
```

### 7.5 下单

```bash
export PRODUCT_ID="<创建商品返回的id>"

curl -X POST http://localhost:8080/api/v1/shops/${SHOP_ID}/orders \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${TOKEN}" \
  -d '{
    "items": [
      {"productId": '"${PRODUCT_ID}"', "quantity": 2}
    ],
    "remark": "少辣"
  }'
```

---

## 八、常用开发命令

```bash
# 编译检查
go build ./...

# 代码检查
go vet ./...

# 运行测试
go test ./...

# 查看 Redis 库存
docker exec point-order-redis redis-cli GET "shop:<shopId>:stock:<productId>"

# 查看打印任务 Stream
docker exec point-order-redis redis-cli XLEN print:tasks

# 查看死信队列
docker exec point-order-redis redis-cli XLEN "print:dead_letter:<shopId>"

# 清理容器
docker-compose down -v
```

---

## 九、常见问题

### Q: 启动报错 `ping mysql: dial tcp 127.0.0.1:3306: connect: connection refused`

MySQL 容器可能尚未就绪，等待 10-20 秒后重试，或检查：

```bash
docker-compose logs mysql
```

### Q: Redis 连接失败

确认 Redis 容器已启动且端口 6379 未被占用：

```bash
netstat -ano | findstr 6379
```

### Q: 下单返回"库存不足"

创建商品后库存会自动同步到 Redis。可手动检查：

```bash
docker exec point-order-redis redis-cli GET "shop:<shopId>:stock:<productId>"
```

如显示 `(nil)` 说明同步失败，可手动设置：

```bash
docker exec point-order-redis redis-cli SET "shop:<shopId>:stock:<productId>" 100
```
