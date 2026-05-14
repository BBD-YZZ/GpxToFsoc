# 代理软件API文档

## 目录

1. [API概述](#1-api概述)
2. [服务端API](#2-服务端api)
3. [客户端API](#3-客户端api)
4. [通信协议](#4-通信协议)
5. [消息格式](#5-消息格式)
6. [错误码](#6-错误码)
7. [认证机制](#7-认证机制)
8. [使用示例](#8-使用示例)
9. [最佳实践](#9-最佳实践)

## 1. API概述

本API文档描述了代理软件的服务端和客户端之间的通信接口，以及服务端提供的监控API。代理软件采用客户端主动连接服务端的模式，通过控制连接和数据连接进行通信。

### 1.1 连接类型

- **控制连接**：用于客户端与服务端之间的控制通信，如认证、心跳、代理注册等
- **数据连接**：用于数据传输，使用Yamux多路复用
- **监控连接**：服务端提供的HTTP API，用于监控和管理

### 1.2 协议栈

| 层级 | 协议 | 用途 |
|------|------|------|
| 应用层 | 自定义协议 | 控制通信 |
| 传输层 | TCP + TLS | 加密传输 |
| 多路复用 | Yamux | 连接复用 |
| 网络层 | IP | 网络传输 |

## 2. 服务端API

### 2.1 控制接口

#### 2.1.1 基本信息

- **地址**：`control_bind_addr`配置的地址（默认为 `:48086`）
- **协议**：TCP + TLS
- **用途**：处理客户端控制连接
- **消息格式**：JSON

#### 2.1.2 认证请求

**请求**：

```json
{
  "type": "auth",
  "token": "xyyhtl",
  "client_id": "node-a",
  "version": "v1.0.0"
}
```

**参数说明**：

| 参数 | 类型 | 说明 | 必需 |
|------|------|------|------|
| type | string | 消息类型，固定为 "auth" | 是 |
| token | string | 认证令牌，与服务端配置一致 | 是 |
| client_id | string | 客户端唯一标识 | 是 |
| version | string | 客户端版本号 | 否 |

**响应**：

```json
{
  "type": "auth_resp",
  "success": true,
  "error": ""
}
```

**响应参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| type | string | 消息类型，固定为 "auth_resp" |
| success | boolean | 认证是否成功 |
| error | string | 错误信息，成功时为空 |

#### 2.1.3 心跳请求

**请求**：

```json
{
  "type": "heartbeat"
}
```

**参数说明**：

| 参数 | 类型 | 说明 | 必需 |
|------|------|------|------|
| type | string | 消息类型，固定为 "heartbeat" | 是 |

**响应**：

```json
{
  "type": "heartbeat_resp"
}
```

**响应参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| type | string | 消息类型，固定为 "heartbeat_resp" |

#### 2.1.4 代理注册

**请求**：

```json
{
  "type": "register_proxy",
  "proxy": {
    "name": "web",
    "type": "tcp",
    "remote_addr": "0.0.0.0:48089",
    "local_addr": "127.0.0.1:8080",
    "allow_cidrs": ["0.0.0.0/0"],
    "idle_timeout": 60000000000
  }
}
```

**参数说明**：

| 参数 | 类型 | 说明 | 必需 |
|------|------|------|------|
| type | string | 消息类型，固定为 "register_proxy" | 是 |
| proxy | object | 代理配置 | 是 |
| proxy.name | string | 代理名称 | 是 |
| proxy.type | string | 代理类型 (tcp, socks5, http) | 是 |
| proxy.remote_addr | string | 远程地址 | 是 |
| proxy.local_addr | string | 本地地址（仅tcp类型） | 否 |
| proxy.auth | object | 认证信息（仅socks5, http类型） | 否 |
| proxy.allow_cidrs | array | 允许的CIDR列表 | 否 |
| proxy.idle_timeout | number | 空闲超时（纳秒） | 否 |

**响应**：

```json
{
  "type": "register_proxy_resp",
  "success": true,
  "error": ""
}
```

**响应参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| type | string | 消息类型，固定为 "register_proxy_resp" |
| success | boolean | 注册是否成功 |
| error | string | 错误信息，成功时为空 |

#### 2.1.5 代理注销

**请求**：

```json
{
  "type": "unregister_proxy",
  "name": "web"
}
```

**参数说明**：

| 参数 | 类型 | 说明 | 必需 |
|------|------|------|------|
| type | string | 消息类型，固定为 "unregister_proxy" | 是 |
| name | string | 代理名称 | 是 |

**响应**：

```json
{
  "type": "unregister_proxy_resp",
  "success": true,
  "error": ""
}
```

**响应参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| type | string | 消息类型，固定为 "unregister_proxy_resp" |
| success | boolean | 注销是否成功 |
| error | string | 错误信息，成功时为空 |

### 2.2 数据接口

#### 2.2.1 基本信息

- **地址**：`data_bind_addr`配置的地址（默认为 `:48087`）
- **协议**：TCP + TLS
- **用途**：处理数据传输
- **消息格式**：二进制流，使用Yamux多路复用

#### 2.2.2 数据传输

数据接口使用Yamux协议进行多路复用，每个代理连接对应一个Yamux流。数据传输为双向二进制流，无需特定的消息格式。

### 2.3 监控接口

#### 2.3.1 基本信息

- **地址**：`metrics_bind_addr`配置的地址（默认为 `:48088`）
- **协议**：HTTP/HTTPS
- **用途**：提供Web仪表盘和metrics接口
- **认证**：Basic认证（用户名：admin，密码：admin）

#### 2.3.2 Web仪表盘

- **路径**：`/`
- **方法**：GET
- **用途**：Web监控仪表盘
- **响应**：HTML页面

#### 2.3.3 Prometheus指标

- **路径**：`/metrics`
- **方法**：GET
- **用途**：Prometheus metrics接口
- **响应**：文本格式的metrics数据

#### 2.3.4 客户端列表

- **路径**：`/api/clients`
- **方法**：GET
- **用途**：获取客户端列表
- **响应**：

```json
[
  {
    "client_id": "node-a",
    "remote_addr": "192.168.1.100:12345",
    "connected_at": "2024-01-01T12:00:00Z",
    "last_heartbeat": "2024-01-01T12:05:00Z",
    "version": "v1.0.0"
  }
]
```

#### 2.3.5 代理列表

- **路径**：`/api/proxies`
- **方法**：GET
- **用途**：获取代理列表
- **响应**：

```json
[
  {
    "name": "web",
    "type": "tcp",
    "client_id": "node-a",
    "remote_addr": "0.0.0.0:48089",
    "local_addr": "127.0.0.1:8080",
    "created_at": "2024-01-01T12:00:00Z",
    "status": "active"
  }
]
```

#### 2.3.6 系统状态

- **路径**：`/api/status`
- **方法**：GET
- **用途**：获取系统状态
- **响应**：

```json
{
  "version": "v1.0.0",
  "uptime": 3600,
  "clients": 2,
  "proxies": 5,
  "connections": 10,
  "cpu_usage": 0.1,
  "memory_usage": 0.2
}
```

## 3. 客户端API

### 3.1 本地代理接口

#### 3.1.1 TCP端口转发

- **地址**：配置的本地服务地址（如 `127.0.0.1:8080`）
- **协议**：TCP
- **用途**：本地服务访问

#### 3.1.2 SOCKS5代理

- **地址**：配置的SOCKS5服务地址（如 `127.0.0.1:1080`）
- **协议**：SOCKS5
- **认证**：支持用户名密码认证
- **用途**：通用代理

#### 3.1.3 HTTP代理

- **地址**：配置的HTTP服务地址（如 `127.0.0.1:8081`）
- **协议**：HTTP
- **认证**：支持基本认证
- **用途**：HTTP/HTTPS代理

### 3.2 配置接口

#### 3.2.1 配置文件

支持JSON、YAML、INI、TOML格式的配置文件。

#### 3.2.2 命令行参数

支持通过命令行参数覆盖配置文件中的参数：

```bash
gpxtofsoc-client -c client.json --server_control_addr=192.168.1.100:48086
```

#### 3.2.3 环境变量

支持通过环境变量覆盖配置文件中的参数：

```bash
# Linux/macOS
export GPX_CLIENT_SERVER_CONTROL_ADDR=192.168.1.100:48086

# Windows
set GPX_CLIENT_SERVER_CONTROL_ADDR=192.168.1.100:48086
```

## 4. 通信协议

### 4.1 控制协议

控制协议使用基于JSON的消息格式，通过控制连接传输。每个消息包含以下字段：

- **type**：消息类型
- **其他字段**：根据消息类型不同而变化

### 4.2 数据协议

数据协议使用Yamux多路复用，每个代理连接对应一个Yamux流。数据传输为双向二进制流，无需特定的消息格式。

### 4.3 监控协议

监控协议使用HTTP/HTTPS，提供RESTful API和Web仪表盘。

## 5. 消息格式

### 5.1 控制消息格式

#### 5.1.1 认证消息

**请求**：

```json
{
  "type": "auth",
  "token": "xyyhtl",
  "client_id": "node-a",
  "version": "v1.0.0"
}
```

**响应**：

```json
{
  "type": "auth_resp",
  "success": true,
  "error": ""
}
```

#### 5.1.2 心跳消息

**请求**：

```json
{
  "type": "heartbeat"
}
```

**响应**：

```json
{
  "type": "heartbeat_resp"
}
```

#### 5.1.3 代理注册消息

**请求**：

```json
{
  "type": "register_proxy",
  "proxy": {
    "name": "web",
    "type": "tcp",
    "remote_addr": "0.0.0.0:48089",
    "local_addr": "127.0.0.1:8080",
    "allow_cidrs": ["0.0.0.0/0"],
    "idle_timeout": 60000000000
  }
}
```

**响应**：

```json
{
  "type": "register_proxy_resp",
  "success": true,
  "error": ""
}
```

### 5.2 数据消息格式

数据消息为二进制流，无特定格式，直接传输原始数据。

### 5.3 监控消息格式

监控消息使用JSON格式，具体格式见监控接口部分。

## 6. 错误码

### 6.1 控制协议错误码

| 错误码 | 描述 | 解决方案 |
|--------|------|----------|
| 1001 | 认证失败 | 检查token是否正确 |
| 1002 | 客户端ID重复 | 使用不同的client_id |
| 1003 | 代理名称重复 | 使用不同的proxy name |
| 1004 | 端口已被占用 | 选择其他端口 |
| 1005 | 配置错误 | 检查代理配置 |
| 1006 | 连接超时 | 检查网络连接 |
| 1007 | 服务器错误 | 检查服务器日志 |

### 6.2 数据协议错误码

| 错误码 | 描述 | 解决方案 |
|--------|------|----------|
| 2001 | 连接被拒绝 | 检查代理配置和权限 |
| 2002 | 连接超时 | 检查本地服务是否运行 |
| 2003 | 网络错误 | 检查网络连接 |
| 2004 | 资源不足 | 检查服务器资源 |

### 6.3 监控协议错误码

| 错误码 | 描述 | 解决方案 |
|--------|------|----------|
| 3001 | 认证失败 | 检查用户名密码 |
| 3002 | 权限不足 | 检查用户权限 |
| 3003 | 资源不存在 | 检查请求的资源是否存在 |
| 3004 | 服务器错误 | 检查服务器日志 |

## 7. 认证机制

### 7.1 服务端与客户端认证

服务端和客户端之间使用token认证：

1. 客户端在启动时生成认证请求，包含token和client_id
2. 服务端验证token是否与配置一致
3. 服务端检查client_id是否重复
4. 服务端返回认证结果

### 7.2 代理认证

SOCKS5和HTTP代理支持用户名密码认证：

1. 客户端在配置文件中设置代理的认证信息
2. 服务端存储这些认证信息
3. 外部用户访问代理时需要提供用户名和密码
4. 服务端验证认证信息是否正确

### 7.3 监控接口认证

监控接口使用Basic认证：

- 用户名：admin
- 密码：admin

可以在服务端配置文件中修改：

```json
{
  "metrics_auth": {
    "username": "admin",
    "password": "your-new-password"
  }
}
```

## 8. 使用示例

### 8.1 服务端启动示例

```bash
# 基本启动
gpxtofsoc-server -c server.json

# 指定TLS证书
gpxtofsoc-server -c server.json --tls-cert=/path/to/server.crt --tls-key=/path/to/server.key

# 命令行参数覆盖配置
gpxtofsoc-server -c server.json --auth_token=xyyhtl --control_bind_addr=:48086
```

### 8.2 客户端启动示例

```bash
# 基本启动
gpxtofsoc-client -c client.json

# 命令行参数覆盖配置
gpxtofsoc-client -c client.json --server_control_addr=192.168.1.100:48086

# 环境变量覆盖配置
export GPX_CLIENT_AUTH_TOKEN=xyyhtl
export GPX_CLIENT_SERVER_CONTROL_ADDR=192.168.1.100:48086
gpxtofsoc-client -c client.json
```

### 8.3 监控接口使用示例

#### 8.3.1 访问Web仪表盘

```bash
# 使用curl访问
telnet your-server-ip 48088
# 然后在浏览器中访问 http://your-server-ip:48088
```

#### 8.3.2 获取客户端列表

```bash
curl -u admin:admin http://your-server-ip:48088/api/clients
```

#### 8.3.3 获取代理列表

```bash
curl -u admin:admin http://your-server-ip:48088/api/proxies
```

#### 8.3.4 获取系统状态

```bash
curl -u admin:admin http://your-server-ip:48088/api/status
```

### 8.4 代理使用示例

#### 8.4.1 TCP端口转发

```bash
# 访问Web服务
curl http://your-server-ip:48089

# 访问SSH服务
ssh -p 48092 user@your-server-ip
```

#### 8.4.2 SOCKS5代理

```bash
# 使用curl通过SOCKS5代理
curl --socks5 username:password@your-server-ip:48090 http://example.com

# 使用wget通过SOCKS5代理
wget -e use_proxy=yes -e socks5://username:password@your-server-ip:48090 http://example.com
```

#### 8.4.3 HTTP代理

```bash
# 使用curl通过HTTP代理
curl --proxy http://username:password@your-server-ip:48091 http://example.com

# 使用wget通过HTTP代理
wget -e http_proxy=http://username:password@your-server-ip:48091 http://example.com
```

## 9. 最佳实践

### 9.1 配置最佳实践

- **认证令牌**：使用强密码作为auth_token，定期更换
- **端口选择**：使用非标准端口，避免端口冲突
- **IP限制**：使用allow_cidrs限制访问来源
- **超时设置**：合理设置idle_timeout，避免资源浪费
- **日志级别**：生产环境使用info或warn级别，开发环境使用debug级别

### 9.2 部署最佳实践

- **服务端**：部署在公网服务器，确保防火墙开放对应端口
- **客户端**：部署在内网环境，确保可以访问服务端
- **TLS证书**：使用有效的TLS证书，提高安全性
- **监控**：定期检查监控仪表盘，了解系统运行状态
- **备份**：定期备份配置文件

### 9.3 安全最佳实践

- **定期更新**：及时更新软件版本，修复安全漏洞
- **访问控制**：使用IP白名单限制访问
- **认证管理**：定期更换认证令牌和密码
- **流量监控**：监控异常流量，防止滥用
- **防火墙**：合理配置防火墙规则

### 9.4 故障排查最佳实践

- **日志分析**：查看服务端和客户端日志
- **网络测试**：使用telnet测试端口连通性
- **配置验证**：验证配置文件格式和参数
- **资源检查**：检查服务器资源使用情况
- **版本兼容**：确保服务端和客户端版本匹配

## 附录

### 附录A：完整配置示例

#### 服务端配置

```json
{
  "log_level": "info",
  "control_bind_addr": "0.0.0.0:48086",
  "data_bind_addr": "0.0.0.0:48087",
  "metrics_bind_addr": "0.0.0.0:48088",
  "metrics_auth": {
    "username": "admin",
    "password": "admin"
  },
  "yamux": {
    "keepalive_interval": 10000000000,
    "connection_write_timeout": 10000000000,
    "stream_close_timeout": 5000000000
  },
  "auth_token": "xyyhtl",
  "heartbeat_ttl": 45000000000
}
```

#### 客户端配置

```json
{
  "log_level": "info",
  "server_control_addr": "your-server-ip:48086",
  "server_data_addr": "your-server-ip:48087",
  "yamux": {
    "keepalive_interval": 10000000000,
    "connection_write_timeout": 10000000000,
    "stream_close_timeout": 5000000000
  },
  "auth_token": "xyyhtl",
  "client_id": "node-a",
  "heartbeat_interval": 15000000000,
  "reconnect_min": 1000000000,
  "reconnect_max": 30000000000,
  "dial": {
    "timeout": 8000000000,
    "keep_alive": 30000000000,
    "fallback_delay": 300000000,
    "failure_threshold": 5,
    "cool_down": 30000000000,
    "dns_strategy": "system",
    "dns_servers": ["1.1.1.1:53", "8.8.8.8:53"],
    "dns_timeout": 2000000000
  },
  "proxies": [
    {
      "name": "web",
      "type": "tcp",
      "remote_addr": "0.0.0.0:48089",
      "local_addr": "127.0.0.1:8080",
      "allow_cidrs": ["0.0.0.0/0"],
      "idle_timeout": 60000000000
    }
  ]
}
```

### 附录B：端口用途说明

| 端口 | 用途 | 协议 |
|------|------|------|
| 48086 | 控制连接 | TCP |
| 48087 | 数据传输 | TCP |
| 48088 | 监控仪表盘 | HTTP |
| 48089 | TCP代理端口 | TCP |
| 48090 | SOCKS5代理端口 | TCP |
| 48091 | HTTP代理端口 | TCP |
| 48092 | SSH代理端口 | TCP |

### 附录C：错误处理示例

#### 客户端认证失败

```json
{
  "type": "auth_resp",
  "success": false,
  "error": "invalid token"
}
```

#### 代理注册失败

```json
{
  "type": "register_proxy_resp",
  "success": false,
  "error": "proxy name already exists"
}
```

#### 监控接口认证失败

```
HTTP/1.1 401 Unauthorized
WWW-Authenticate: Basic realm="Metrics"
Content-Type: text/plain; charset=utf-8

Unauthorized
```

### 附录D：API版本管理

| 版本 | 说明 | 兼容性 |
|------|------|--------|
| v1.0.0 | 初始版本 | 完全兼容 |
| v1.1.0 | 添加P2P支持 | 向后兼容 |
| v1.2.0 | 添加流量混淆 | 向后兼容 |
| v2.0.0 | 协议变更 | 不兼容 |

API版本通过客户端和服务端的version字段进行协商。
