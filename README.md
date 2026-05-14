# GpxToFsoc - 代理软件

## 项目简介

GpxToFsoc是一款功能强大、安全可靠的代理软件，类似于frp但具有更强大的功能和更好的安全特性，特别是具备规避杀软检测的能力。

## 主要功能

- TCP/UDP端口转发
- HTTP/HTTPS代理
- SOCKS5代理
- P2P连接模式
- XTCP和STCP协议支持
- 流量混淆和隐藏
- **多租户架构支持**
- 多平台支持
- 详细的配置管理
- 内置仪表盘
- 完整的日志记录
- 智能告警系统

## 技术栈

- Go语言
- TLS加密
- Yamux多路复用
- P2P连接
- Prometheus监控
- Gin框架

## 目录结构

```
gpxtofsoc/
├── cmd/              # 应用入口
├── internal/         # 内部实现
├── pkg/              # 公共包
├── api/              # API定义
├── scripts/          # 脚本文件
├── configs/          # 配置文件模板
├── docs/             # 文档
├── go.mod            # Go模块定义
├── go.sum            # 依赖校验
├── Makefile          # 构建管理
└── README.md         # 项目说明
```

## 快速开始

### 服务端

```bash
# 构建
make build

# 运行
./server -c server.yaml
```

### 客户端

```bash
# 构建
make build

# 运行
./client -c client.yaml
```

## 多租户架构配置

### 概述

多租户架构允许在同一服务端上为多个客户提供独立的代理服务，实现资源隔离和配额管理。

### 配置方式

多租户配置通过RESTful API进行管理，服务端启动后可以通过API创建和管理租户。

### API接口列表

| 接口 | HTTP方法 | 说明 |
|------|---------|------|
| `/api/v1/tenants` | POST | 创建租户 |
| `/api/v1/tenants` | GET | 列出所有租户 |
| `/api/v1/tenants/:id` | GET | 获取租户详情 |
| `/api/v1/tenants/:id` | PUT | 更新租户配置 |
| `/api/v1/tenants/:id` | DELETE | 删除租户 |

### 创建租户示例

```bash
curl -X POST http://localhost:48088/api/v1/tenants \
  -H "Content-Type: application/json" \
  -d '{
    "id": "tenant-001",
    "name": "企业客户A",
    "description": "VIP企业客户",
    "quota": {
      "max_clients": 100,
      "max_proxies": 50,
      "max_connections": 1000,
      "max_bandwidth": 100
    }
  }'
```

### 租户配置参数说明

| 参数 | 类型 | 说明 |
|------|------|------|
| `id` | string | 租户唯一标识（必填） |
| `name` | string | 租户名称（必填） |
| `description` | string | 租户描述（可选） |
| `quota.max_clients` | int | 最大客户端数量 |
| `quota.max_proxies` | int | 最大代理数量 |
| `quota.max_connections` | int | 最大并发连接数 |
| `quota.max_bandwidth` | int | 最大带宽（MB/s） |

### 租户状态管理

| 状态 | 说明 |
|------|------|
| `active` | 正常运行状态 |
| `inactive` | 非活跃状态 |
| `suspended` | 暂停状态（欠费或违规） |

### 更新租户状态示例

```bash
curl -X PUT http://localhost:48088/api/v1/tenants/tenant-001 \
  -H "Content-Type: application/json" \
  -d '{
    "status": "suspended"
  }'
```

### 功能开关配置

每个租户可以独立配置启用/禁用特定功能：

| 功能 | 说明 |
|------|------|
| `enable_tcp_proxy` | TCP代理 |
| `enable_udp_proxy` | UDP代理 |
| `enable_socks5_proxy` | SOCKS5代理 |
| `enable_http_proxy` | HTTP代理 |

### 多租户典型配置场景

#### 场景1：企业客户
```json
{
  "id": "enterprise-001",
  "name": "某大型企业",
  "quota": {
    "max_clients": 100,
    "max_proxies": 50,
    "max_connections": 5000,
    "max_bandwidth": 500
  }
}
```

#### 场景2：中小企业
```json
{
  "id": "smb-001",
  "name": "某中小企业",
  "quota": {
    "max_clients": 10,
    "max_proxies": 5,
    "max_connections": 100,
    "max_bandwidth": 50
  }
}
```

#### 场景3：个人用户
```json
{
  "id": "personal-001",
  "name": "个人用户张三",
  "quota": {
    "max_clients": 1,
    "max_proxies": 1,
    "max_connections": 10,
    "max_bandwidth": 1
  }
}
```

## 配置说明

配置文件支持JSON、YAML、INI、TOML格式，详情请参考配置文件模板。

### 服务端配置示例（server.yaml）

```yaml
control_bind_addr: 0.0.0.0:48086
data_bind_addr: 0.0.0.0:48087
metrics_bind_addr: 0.0.0.0:48088
log_level: info
log_format: json

yamux:
  accept_backlog: 256
  enable_keepalive: true
  keepalive_interval: 30
  max_stream_window_size: 1048576

tls:
  enable: false
  cert_file: ""
  key_file: ""

alert:
  email:
    enable: false
    smtp_server: smtp.example.com:587
    smtp_username: alert@example.com
    smtp_password: password
    from: alert@example.com
    to:
      - admin@example.com
  dingtalk:
    enable: false
    webhook_url: https://oapi.dingtalk.com/robot/send?access_token=xxx
  webhook:
    enable: false
    url: https://example.com/webhook/alert
  rules:
    - name: high_connection_count
      description: 高连接数告警
      type: gauge
      metric: connections
      operator: ">"
      threshold: 1000
      duration: 60
      severity: warning
    - name: high_error_rate
      description: 高错误率告警
      type: rate
      metric: errors
      operator: ">"
      threshold: 0.1
      duration: 60
      severity: critical
    - name: client_disconnect
      description: 客户端断开连接
      type: event
      metric: client_disconnect
      severity: info
```

### 客户端配置示例（client.yaml）

```yaml
server_control_addr: server.example.com:48086
server_data_addr: server.example.com:48087
client_id: client-001
auth_token: your_auth_token

yamux:
  accept_backlog: 256
  enable_keepalive: true
  keepalive_interval: 30
  max_stream_window_size: 1048576

tls:
  enable: false
  cert_file: ""
  key_file: ""

proxies:
  - name: tcp-web
    type: tcp
    remote_addr: 0.0.0.0:8080
    local_addr: 127.0.0.1:80
  - name: udp-dns
    type: udp
    remote_addr: 0.0.0.0:5353
    local_addr: 127.0.0.1:53
  - name: socks5-proxy
    type: socks5
    remote_addr: 0.0.0.0:48090
    auth:
      username: testuser
      password: testpass
  - name: http-proxy
    type: http
    remote_addr: 0.0.0.0:48091
    auth:
      username: testuser
      password: testpass

p2p:
  enable_nat: true
  stun_servers:
    - stun.l.google.com:19302
    - stun.cloudflare.com:3478

rate_limit:
  enabled: true
  rate: 100
  burst: 200
```

## 使用示例

### SOCKS5代理
```bash
curl --socks5 127.0.0.1:48093 http://httpbin.org/get
curl --socks5 127.0.0.1:48090 --proxy-user testuser:testpass http://httpbin.org/get
```

### HTTP代理
```bash
curl -x http://127.0.0.1:48094 http://httpbin.org/get
curl -x http://testuser:testpass@127.0.0.1:48091 http://httpbin.org/get
```

### TCP端口转发
```bash
# 将远程8080端口转发到本地80端口
# 配置后直接访问 server:8080 即可访问本地服务
```

## 许可证

MIT

