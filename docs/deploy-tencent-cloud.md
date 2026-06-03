# 腾讯云生产环境部署文档

## 架构概览

```text
                    ┌─────────────┐
                    │  腾讯云 CLB   │  (负载均衡)
                    └──────┬──────┘
                           │
              ┌────────────┼────────────┐
              │            │            │
        ┌─────┴─────┐ ┌───┴─────┐ ┌───┴─────┐
        │  CVM / TKE │ │  CVM    │ │  CVM    │  (应用实例)
        │  App:8080  │ │ App:8080│ │ App:8080│
        └─────┬──────┘ └───┬─────┘ └───┬─────┘
              │            │            │
    ┌─────────┴────────────┴────────────┴──────────┐
    │                                              │
┌───┴────────┐                          ┌──────────┴──┐
│ 云数据库 MySQL │                       │ 云数据库 Redis │
│  (TencentDB)  │                       │ (TencentDB)  │
└───────────────┘                       └──────────────┘
```

---

## 一、云资源规划

### 1.1 推荐配置（4核4G 基准）

| 资源 | 规格 | 数量 | 说明 |
|------|------|------|------|
| CVM / 轻量应用服务器 | 4核4G | 2+ | 应用服务器 |
| TencentDB MySQL | 4核8G, SSD 100G | 1 | 主从高可用 |
| TencentDB Redis | 4G 内存 | 1 | 标准架构或集群版 |
| CLB | 公网型 | 1 | 负载均衡 |
| 域名 + SSL 证书 | — | 1 | HTTPS 接入 |
| 容器服务 TKE（可选） | — | 1 | 如用 K8s 部署 |

### 1.2 网络规划

| 资源 | VPC / 子网 |
|------|-----------|
| 所有 CVM | 同 VPC 同可用区 |
| MySQL | 同 VPC，仅内网访问 |
| Redis | 同 VPC，仅内网访问 |
| CLB | 公网入口 → 内网转发 |

---

## 二、云数据库 MySQL 配置

### 2.1 购买并初始化

1. 腾讯云控制台 → 云数据库 MySQL → 新建实例
2. 选择：MySQL 8.0，同 VPC，主从高可用
3. 设置 root 密码
4. 创建业务用户：

```sql
-- 登录 MySQL 控制台
CREATE USER 'app'@'%' IDENTIFIED BY '<strong-password>';
CREATE DATABASE point_order CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
GRANT ALL PRIVILEGES ON point_order.* TO 'app'@'%';
FLUSH PRIVILEGES;
```

### 2.2 执行迁移脚本

通过 DMS（数据管理服务）或 MySQL 客户端执行：

```bash
mysql -h <mysql内网地址> -P 3306 -u app -p'<password>' point_order < scripts/sql/V001__create_shops.sql
mysql -h <mysql内网地址> -P 3306 -u app -p'<password>' point_order < scripts/sql/V002__create_products.sql
mysql -h <mysql内网地址> -P 3306 -u app -p'<password>' point_order < scripts/sql/V003__create_orders.sql
```

### 2.3 参数调优

在 MySQL 控制台修改参数：

| 参数 | 推荐值 | 说明 |
|------|--------|------|
| `max_connections` | 500 | 最大连接数 |
| `innodb_buffer_pool_size` | 物理内存 60-70% | InnoDB 缓冲池 |
| `slow_query_log` | ON | 慢查询日志 |
| `long_query_time` | 1 | 超过 1s 记录慢查询 |
| `innodb_flush_log_at_trx_commit` | 1 | 事务安全 |

---

## 三、云数据库 Redis 配置

### 3.1 购买

1. 腾讯云控制台 → 云数据库 Redis → 新建实例
2. 选择：Redis 6.x，同 VPC，标准版或集群版
3. 设置访问密码

### 3.2 配置建议

| 参数 | 推荐值 | 说明 |
|------|--------|------|
| 内存 | ≥ 4G | 按商户数和商品数估算 |
| 最大连接数 | 10000 | 应对高并发 |
| `maxmemory-policy` | `noeviction` | 库存数据不能被淘汰 |
| 持久化 | AOF + RDB | 数据安全 |

> ⚠️ **重要**：Redis 存放库存数据，必须设置 `noeviction`，防止库存 Key 被淘汰导致下单异常。

---

## 四、应用服务器部署

### 方案 A：CVM + Docker 部署（推荐中小规模）

#### 4.1 服务器初始化

```bash
# 安装 Docker
curl -fsSL https://get.docker.com | sh
systemctl enable docker && systemctl start docker

# 安装 Docker Compose
curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
chmod +x /usr/local/bin/docker-compose
```

#### 4.2 部署应用

```bash
# 创建部署目录
mkdir -p /opt/point-order && cd /opt/point-order

# 上传代码或从镜像仓库拉取
# 方式一：直接构建
git clone <repo-url> .
docker build -t point-order:latest .

# 方式二：从腾讯云镜像仓库拉取（推荐）
docker login ccr.ccs.tencentyun.com -u <user>
docker pull ccr.ccs.tencentyun.com/<namespace>/point-order:latest
```

#### 4.3 创建生产环境 Docker Compose

```bash
cat > /opt/point-order/docker-compose.prod.yml << 'EOF'
version: '3.8'

services:
  app:
    image: point-order:latest
    container_name: point-order-app
    ports:
      - "8080:8080"
    environment:
      APP_ENV: prod
      MYSQL_PASSWORD: "${MYSQL_PASSWORD}"
      REDIS_PASSWORD: "${REDIS_PASSWORD}"
      JWT_SECRET: "${JWT_SECRET}"
    volumes:
      - ./configs:/app/configs:ro
      - ./logs:/app/logs
    restart: unless-stopped
    deploy:
      resources:
        limits:
          cpus: '3.0'
          memory: 3G
    healthcheck:
      test: ["CMD", "wget", "-q", "--spider", "http://localhost:8080/health"]
      interval: 15s
      timeout: 5s
      retries: 3
    logging:
      driver: "json-file"
      options:
        max-size: "100m"
        max-file: "5"
EOF
```

#### 4.4 创建生产配置

```bash
cat > /opt/point-order/configs/config.prod.yaml << 'EOF'
server:
  port: 8080
  mode: release

mysql:
  host: <MySQL内网地址>
  port: 3306
  db: point_order
  user: app
  password: ""
  max_open_conns: 100
  max_idle_conns: 20

redis:
  addr: <Redis内网地址>:6379
  password: ""
  db: 0
  pool_size: 200

jwt:
  secret: ""
  expire: 12h
EOF
```

#### 4.5 创建环境变量文件

```bash
cat > /opt/point-order/.env << 'EOF'
MYSQL_PASSWORD=<your-mysql-password>
REDIS_PASSWORD=<your-redis-password>
JWT_SECRET=<your-jwt-secret-min-32-chars>
EOF

# 仅 root 可读
chmod 600 /opt/point-order/.env
```

#### 4.6 启动服务

```bash
cd /opt/point-order
docker-compose -f docker-compose.prod.yml --env-file .env up -d
```

---

### 方案 B：腾讯云容器服务 TKE 部署（推荐大规模）

#### 4.7 推送镜像到 TCR

```bash
# 登录腾讯云容器镜像服务
docker login ccr.ccs.tencentyun.com -u <user> -p <password>

# 打 tag 并推送
docker tag point-order:latest ccr.ccs.tencentyun.com/<namespace>/point-order:v1.0.0
docker push ccr.ccs.tencentyun.com/<namespace>/point-order:v1.0.0
```

#### 4.8 Kubernetes 部署文件

```yaml
# k8s/deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: point-order
  labels:
    app: point-order
spec:
  replicas: 3
  selector:
    matchLabels:
      app: point-order
  template:
    metadata:
      labels:
        app: point-order
    spec:
      containers:
      - name: point-order
        image: ccr.ccs.tencentyun.com/<namespace>/point-order:v1.0.0
        ports:
        - containerPort: 8080
        env:
        - name: APP_ENV
          value: "prod"
        - name: MYSQL_PASSWORD
          valueFrom:
            secretKeyRef:
              name: point-order-secrets
              key: mysql-password
        - name: REDIS_PASSWORD
          valueFrom:
            secretKeyRef:
              name: point-order-secrets
              key: redis-password
        - name: JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: point-order-secrets
              key: jwt-secret
        resources:
          requests:
            cpu: "1"
            memory: "1Gi"
          limits:
            cpu: "2"
            memory: "2Gi"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 10
          periodSeconds: 15
        readinessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 10
---
apiVersion: v1
kind: Service
metadata:
  name: point-order-svc
spec:
  selector:
    app: point-order
  ports:
  - port: 8080
    targetPort: 8080
  type: ClusterIP
```

```yaml
# k8s/secrets.yaml（不要提交到 Git！）
apiVersion: v1
kind: Secret
metadata:
  name: point-order-secrets
type: Opaque
stringData:
  mysql-password: "<your-mysql-password>"
  redis-password: "<your-redis-password>"
  jwt-secret: "<your-jwt-secret>"
```

```bash
# 部署
kubectl apply -f k8s/secrets.yaml
kubectl apply -f k8s/deployment.yaml
```

---

## 五、负载均衡 CLB 配置

### 5.1 创建 CLB

1. 腾讯云控制台 → 负载均衡 → 新建
2. 类型：公网，同地域
3. 绑定公网 IP

### 5.2 配置监听器

| 监听器 | 前端端口 | 后端端口 | 协议 |
|--------|---------|---------|------|
| HTTPS | 443 | 8080 | HTTPS → HTTP |
| HTTP(重定向) | 80 | — | 301 → HTTPS |

### 5.3 绑定后端服务器

- 将所有 CVM 实例（端口 8080）绑定到 CLB
- 健康检查路径：`/health`
- 检查间隔：10s，不健康阈值：3 次

### 5.4 绑定域名 + SSL

1. 在 CLB 监听器上绑定域名（如 `api.example.com`）
2. 配置 SSL 证书（可用腾讯云免费证书）
3. DNS 解析指向 CLB 公网 IP

---

## 六、CI/CD 自动化部署

### 6.1 使用 GitHub Actions + 腾讯云

```yaml
# .github/workflows/deploy.yml
name: Deploy to Tencent Cloud

on:
  push:
    branches: [main]

jobs:
  build-and-deploy:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v4

    - name: Set up Go
      uses: actions/setup-go@v5
      with:
        go-version: '1.22'

    - name: Run tests
      run: go test ./...

    - name: Build Docker image
      run: docker build -t point-order:${{ github.sha }} .

    - name: Login to TCR
      run: docker login ccr.ccs.tencentyun.com -u ${{ secrets.TCR_USER }} -p ${{ secrets.TCR_PASSWORD }}

    - name: Push image
      run: |
        docker tag point-order:${{ github.sha }} ccr.ccs.tencentyun.com/${{ secrets.TCR_NAMESPACE }}/point-order:${{ github.sha }}
        docker tag point-order:${{ github.sha }} ccr.ccs.tencentyun.com/${{ secrets.TCR_NAMESPACE }}/point-order:latest
        docker push ccr.ccs.tencentyun.com/${{ secrets.TCR_NAMESPACE }}/point-order:${{ github.sha }}
        docker push ccr.ccs.tencentyun.com/${{ secrets.TCR_NAMESPACE }}/point-order:latest

    - name: Deploy to CVM
      uses: appleboy/ssh-action@v1
      with:
        host: ${{ secrets.CVM_HOST }}
        username: root
        key: ${{ secrets.CVM_SSH_KEY }}
        script: |
          cd /opt/point-order
          docker pull ccr.ccs.tencentyun.com/${{ secrets.TCR_NAMESPACE }}/point-order:latest
          docker-compose -f docker-compose.prod.yml --env-file .env up -d
          docker image prune -f
```

---

## 七、监控与告警

### 7.1 腾讯云监控

在云监控控制台配置以下告警策略：

| 指标 | 阈值 | 告警方式 |
|------|------|---------|
| CVM CPU 使用率 | > 80% 持续 5min | 短信+企业微信 |
| CVM 内存使用率 | > 85% | 短信+企业微信 |
| MySQL 连接数 | > 400 | 企业微信 |
| MySQL 慢查询数 | > 10/min | 企业微信 |
| Redis 内存使用率 | > 80% | 短信+企业微信 |
| Redis 连接数 | > 8000 | 企业微信 |
| CLB 5xx 错误率 | > 1% | 短信 |
| CLB 响应延迟 | > 200ms | 企业微信 |

### 7.2 应用日志

```bash
# 查看应用日志
docker logs -f --tail 100 point-order-app

# 日志文件位置
/opt/point-order/logs/

# 使用 CLS（日志服务）采集
# 安装 LogListener，配置采集路径为容器 stdout
```

### 7.3 健康检查脚本

```bash
#!/bin/bash
# /opt/point-order/scripts/health-check.sh

RESPONSE=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/health)

if [ "$RESPONSE" != "200" ]; then
    echo "[$(date)] Health check FAILED, status: $RESPONSE" >> /opt/point-order/logs/health.log
    # 重启容器
    cd /opt/point-order && docker-compose -f docker-compose.prod.yml --env-file .env restart app
fi
```

加入 crontab：

```bash
# 每分钟检查一次
* * * * * /opt/point-order/scripts/health-check.sh
```

---

## 八、安全加固

### 8.1 网络安全组

| 规则 | 来源 | 端口 | 说明 |
|------|------|------|------|
| 入站 | CLB 内网 IP | 8080 | 只允许 CLB 访问应用 |
| 入站 | 运维堡垒机 IP | 22 | SSH 登录 |
| 出站 | 全部 | 全部 | 允许出站 |

**禁止事项：**
- ❌ 禁止 CVM 开放 8080 端口到公网
- ❌ 禁止 MySQL/Redis 开放到公网
- ❌ 禁止在代码中硬编码密码

### 8.2 密钥管理

- 生产密码存放在 `/opt/point-order/.env`，权限 600
- 或使用腾讯云 **密钥管理服务 KMS** / **SSM 凭据管理**
- JWT Secret 长度 ≥ 32 字节

### 8.3 数据备份

| 项目 | 策略 |
|------|------|
| MySQL | 腾讯云自动备份（每日），保留 7 天 |
| Redis | RDB 快照 + AOF 持久化 |
| 应用代码 | Git 仓库（多副本） |

---

## 九、扩容策略

### 9.1 垂直扩容

| 瓶颈 | 操作 |
|------|------|
| 应用 CPU 持续 > 80% | CVM 升配（8核8G） |
| MySQL 慢查询多 | 升配 + 加索引 + 读写分离 |
| Redis 内存不足 | 升配内存 |

### 9.2 水平扩容

| 场景 | 操作 |
|------|------|
| QPS 增长 | 增加 CVM 实例，CLB 自动分发 |
| MySQL 读瓶颈 | 添加只读副本，读写分离 |
| Redis 单节点瓶颈 | 升级为集群版 |

### 9.3 扩容注意事项

- 应用是 **无状态** 的，可以随意水平扩容
- 打印消费者使用 Redis 消费者组，多实例自动负载均衡
- Snowflake ID：多实例时需确保 `machineID` 唯一（可通过环境变量注入）

---

## 十、发布回滚

### 10.1 正常发布

```bash
cd /opt/point-order

# 拉取新版本
docker pull ccr.ccs.tencentyun.com/<namespace>/point-order:<new-tag>

# 更新 compose 镜像 tag 并重启
docker-compose -f docker-compose.prod.yml --env-file .env up -d

# 验证
curl http://localhost:8080/health
docker logs --tail 20 point-order-app
```

### 10.2 紧急回滚

```bash
# 回滚到上一个版本
docker pull ccr.ccs.tencentyun.com/<namespace>/point-order:<previous-tag>
docker tag ccr.ccs.tencentyun.com/<namespace>/point-order:<previous-tag> point-order:latest
docker-compose -f docker-compose.prod.yml --env-file .env up -d
```

### 10.3 数据库回滚

- 迁移脚本只有 UP，无 DOWN
- 如需回滚数据库变更，需编写新的迁移脚本修正
- 重大变更前先备份：`mysqldump -h <host> -u app -p point_order > backup_$(date +%Y%m%d).sql`

---

## 十一、性能验证

部署完成后，执行压力测试验证性能目标：

```bash
# 安装 wrk（在另一台同 VPC 的 CVM 上）
apt install wrk -y

# 测试商品查询接口（目标 ≥ 3000 QPS）
wrk -t4 -c100 -d30s -H "Authorization: Bearer <token>" \
  http://<内网IP>:8080/api/v1/shops/<shopId>/products

# 测试下单接口（目标 500~1000 QPS）
wrk -t4 -c50 -d30s -s post_order.lua \
  http://<内网IP>:8080/api/v1/shops/<shopId>/orders
```

压测 Lua 脚本示例 (`post_order.lua`)：

```lua
wrk.method = "POST"
wrk.headers["Content-Type"] = "application/json"
wrk.headers["Authorization"] = "Bearer <token>"
wrk.body = '{"items":[{"productId":<id>,"quantity":1}],"remark":"压测"}'
```

---

## 十二、检查清单

部署上线前逐项确认：

- [ ] MySQL 迁移脚本已执行，表结构正确
- [ ] Redis `maxmemory-policy` 设为 `noeviction`
- [ ] 环境变量（密码、Secret）已正确配置
- [ ] CLB 健康检查通过
- [ ] HTTPS 证书有效
- [ ] 安全组规则：仅 CLB 可访问 8080
- [ ] 应用日志输出正常（无 ERROR）
- [ ] 下单流程端到端验证通过
- [ ] 打印消费者正常消费
- [ ] 监控告警已配置
- [ ] 数据备份策略已启用
- [ ] 压测结果满足性能目标
