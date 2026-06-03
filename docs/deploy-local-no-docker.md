# 本地部署文档（无 Docker）

## 环境要求

| 软件 | 版本 | 下载地址 |
|------|------|---------|
| Go | 1.22+ | https://go.dev/dl/ |
| MySQL | 8.0+ | https://dev.mysql.com/downloads/installer/ |
| Redis | 6+ (Windows 用 Memurai 或 WSL) | https://github.com/tporadowski/redis/releases |
| Git | 2.x | https://git-scm.com/ |

---

## 一、安装 MySQL

### Windows

1. 下载 MySQL Installer：https://dev.mysql.com/downloads/installer/
2. 安装时选择 **Server Only**
3. 设置 root 密码为 `123456`（仅开发环境）
4. 端口保持默认 `3306`
5. 安装完成后确认服务已启动：

```bash
# 验证连接
mysql -u root -p123456 -e "SELECT VERSION();"
```

### macOS

```bash
brew install mysql
brew services start mysql
mysql_secure_installation
```

### Linux (Ubuntu/Debian)

```bash
sudo apt update
sudo apt install mysql-server -y
sudo systemctl start mysql
sudo mysql_secure_installation
```

---

## 二、安装 Redis

### Windows

方式一：使用 Windows 版 Redis（推荐）

1. 下载：https://github.com/tporadowski/redis/releases
2. 解压到 `C:\Redis`
3. 启动：

```bash
C:\Redis\redis-server.exe
```

方式二：使用 WSL

```bash
wsl --install
# 在 WSL 中
sudo apt install redis-server -y
sudo service redis-server start
```

### macOS

```bash
brew install redis
brew services start redis
```

### Linux

```bash
sudo apt install redis-server -y
sudo systemctl start redis-server
```

### 验证 Redis

```bash
redis-cli ping
# 返回 PONG 表示正常
```

---

## 三、创建数据库

```bash
# 登录 MySQL
mysql -u root -p123456
```

执行以下 SQL：

```sql
-- 创建数据库
CREATE DATABASE IF NOT EXISTS point_order
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

USE point_order;
```

然后依次执行迁移脚本：

```bash
mysql -u root -p123456 point_order < scripts/sql/V001__create_shops.sql
mysql -u root -p123456 point_order < scripts/sql/V002__create_products.sql
mysql -u root -p123456 point_order < scripts/sql/V003__create_orders.sql
```

验证表已创建：

```bash
mysql -u root -p123456 point_order -e "SHOW TABLES;"
```

预期输出：

```
+------------------------+
| Tables_in_point_order  |
+------------------------+
| order_items            |
| orders                 |
| products               |
| shops                  |
+------------------------+
```

---

## 四、克隆项目并安装依赖

```bash
git clone <repo-url> point-order
cd point-order

# 下载 Go 依赖
go mod download
```

---

## 五、配置文件

项目默认读取 `configs/config.dev.yaml`，确认配置与本地环境一致：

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

如果你的 MySQL 密码或 Redis 地址不同，修改对应字段即可。

---

## 六、编译并启动

### 方式一：直接运行（开发推荐）

```bash
go run cmd/server/main.go
```

### 方式二：编译后运行

```bash
# Windows
go build -o point-order.exe cmd/server/main.go
.\point-order.exe

# Linux / macOS
go build -o point-order cmd/server/main.go
./point-order
```

### 启动成功标志

```
server starting on port 8080
redis connected addr=localhost:6379
mysql connected host=localhost port=3306
print consumer started group=print-workers
```

---

## 七、接口验证

### 7.1 健康检查

```bash
curl http://localhost:8080/health
```

响应：

```json
{"code":0,"msg":"success","data":{"status":"ok"},"traceId":"..."}
```

### 7.2 注册商户

```bash
curl -X POST http://localhost:8080/api/v1/auth/register ^
  -H "Content-Type: application/json" ^
  -d "{\"name\":\"测试店铺\",\"phone\":\"13800138000\",\"password\":\"123456\"}"
```

> Linux/macOS 用 `\` 换行，Windows CMD 用 `^` 换行。

### 7.3 登录

```bash
curl -X POST http://localhost:8080/api/v1/auth/login ^
  -H "Content-Type: application/json" ^
  -d "{\"phone\":\"13800138000\",\"password\":\"123456\"}"
```

响应示例：

```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIs...",
    "shopId": 123456789,
    "shopName": "测试店铺"
  }
}
```

### 7.4 创建商品

```bash
# 替换 TOKEN 和 SHOP_ID 为实际值
curl -X POST http://localhost:8080/api/v1/shops/<SHOP_ID>/products ^
  -H "Content-Type: application/json" ^
  -H "Authorization: Bearer <TOKEN>" ^
  -d "{\"name\":\"红烧肉\",\"price\":3800,\"stock\":100,\"categoryId\":1}"
```

### 7.5 下单

```bash
curl -X POST http://localhost:8080/api/v1/shops/<SHOP_ID>/orders ^
  -H "Content-Type: application/json" ^
  -H "Authorization: Bearer <TOKEN>" ^
  -d "{\"items\":[{\"productId\":<PRODUCT_ID>,\"quantity\":2}],\"remark\":\"少辣\"}"
```

### 7.6 查询订单

```bash
curl http://localhost:8080/api/v1/shops/<SHOP_ID>/orders/<ORDER_ID> ^
  -H "Authorization: Bearer <TOKEN>"
```

---

## 八、常用调试命令

```bash
# 查看 Redis 中的库存
redis-cli GET "shop:<shopId>:stock:<productId>"

# 查看打印任务队列长度
redis-cli XLEN print:tasks

# 查看打印任务内容
redis-cli XRANGE print:tasks - + COUNT 10

# 查看死信队列
redis-cli XLEN "print:dead_letter:<shopId>"

# 查看 MySQL 订单数据
mysql -u root -p123456 point_order -e "SELECT id, shop_id, order_no, status, total_amount FROM orders ORDER BY created_at DESC LIMIT 10;"

# 手动设置库存（调试用）
redis-cli SET "shop:<shopId>:stock:<productId>" 100
```

---

## 九、停止服务

- 应用：`Ctrl + C` 即可优雅关闭
- MySQL：
  - Windows：`net stop mysql80`
  - macOS：`brew services stop mysql`
  - Linux：`sudo systemctl stop mysql`
- Redis：
  - Windows：关闭 redis-server 窗口，或 `redis-cli shutdown`
  - macOS：`brew services stop redis`
  - Linux：`sudo systemctl stop redis-server`

---

## 十、常见问题

### Q: `go mod download` 下载慢

设置 Go 代理：

```bash
go env -w GOPROXY=https://goproxy.cn,direct
```

### Q: MySQL 连接报错 `Access denied`

确认密码正确：

```bash
mysql -u root -p
# 输入密码验证
```

如需重置密码：

```bash
# Windows: 以管理员身份打开 CMD
net stop mysql80
mysqld --skip-grant-tables
# 另开窗口
mysql -u root
ALTER USER 'root'@'localhost' IDENTIFIED BY '123456';
FLUSH PRIVILEGES;
```

### Q: Redis 连接报错 `connection refused`

确认 Redis 进程在运行：

```bash
# Windows
tasklist | findstr redis

# Linux/macOS
ps aux | grep redis
```

### Q: 端口 8080 被占用

```bash
# Windows 查找占用进程
netstat -ano | findstr 8080

# 修改配置文件中的端口
# configs/config.dev.yaml → server.port 改为其他端口
```

### Q: 下单返回"库存不足"但商品刚创建

创建商品时会自动同步库存到 Redis。如果 Redis 中查不到库存 Key：

```bash
# 手动初始化库存
redis-cli SET "shop:<shopId>:stock:<productId>" 100
```

### Q: Windows 终端中文乱码

```bash
# CMD 设置编码
chcp 65001

# 或使用 Windows Terminal / PowerShell
```

---

## 十一、开发工作流

```text
1. 启动 MySQL 和 Redis
2. go run cmd/server/main.go
3. 使用 Postman / curl 调试接口
4. 修改代码后 Ctrl+C 停止，重新 go run
5. 完成后停止 MySQL 和 Redis（可选）
```

推荐使用 **air** 实现热重载：

```bash
# 安装 air
go install github.com/air-verse/air@latest

# 在项目根目录运行
air
```

这样修改代码后会自动重新编译运行，无需手动重启。
