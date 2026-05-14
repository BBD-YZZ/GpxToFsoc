# 配置文件说明

## 配置文件格式

支持以下配置文件格式：
- JSON
- YAML
- INI
- TOML

## 服务端配置

### 配置文件示例

```json
{
  "log_level": "info",
  "control_bind_addr": ":48086",
  "data_bind_addr": ":48087",
  "metrics_bind_addr": ":48088",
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

### 配置参数说明

| 参数 | 类型 | 说明 | 默认值 |
|------|------|------|--------|
| log_level | string | 日志级别 (debug, info, warn, error) | info |
| control_bind_addr | string | 控制连接绑定地址 | :48086 |
| data_bind_addr | string | 数据连接绑定地址 | :48087 |
| metrics_bind_addr | string | 监控指标绑定地址 | :48088 |
| metrics_auth | object | 监控指标认证信息 | {"username": "admin", "password": "admin"} |
| yamux | object | Yamux协议配置 | - |
| yamux.keepalive_interval | int | 心跳间隔（纳秒） | 10000000000 |
| yamux.connection_write_timeout | int | 连接写入超时（纳秒） | 10000000000 |
| yamux.stream_close_timeout | int | 流关闭超时（纳秒） | 5000000000 |
| auth_token | string | 认证令牌 | - |
| heartbeat_ttl | int | 心跳超时时间（纳秒） | 45000000000 |

## 客户端配置

### 配置文件示例

```json
{
  "log_level": "info",
  "server_control_addr": "115.190.148.146:48086",
  "server_data_addr": "115.190.148.146:48087",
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
      "remote_addr": ":48089",
      "local_addr": "127.0.0.1:8080",
      "allow_cidrs": ["0.0.0.0/0"],
      "idle_timeout": 60000000000
    }
  ]
}
```

### 配置参数说明

| 参数 | 类型 | 说明 | 默认值 |
|------|------|------|--------|
| log_level | string | 日志级别 (debug, info, warn, error) | info |
| server_control_addr | string | 服务端控制地址 | - |
| server_data_addr | string | 服务端数据地址 | - |
| yamux | object | Yamux协议配置 | - |
| yamux.keepalive_interval | int | 心跳间隔（纳秒） | 10000000000 |
| yamux.connection_write_timeout | int | 连接写入超时（纳秒） | 10000000000 |
| yamux.stream_close_timeout | int | 流关闭超时（纳秒） | 5000000000 |
| auth_token | string | 认证令牌 | - |
| client_id | string | 客户端ID | - |
| heartbeat_interval | int | 心跳间隔（纳秒） | 15000000000 |
| reconnect_min | int | 最小重连时间（纳秒） | 1000000000 |
| reconnect_max | int | 最大重连时间（纳秒） | 30000000000 |
| dial | object | 网络连接配置 | - |
| dial.timeout | int | 连接超时（纳秒） | 8000000000 |
| dial.keep_alive | int | 保持连接时间（纳秒） | 30000000000 |
| dial.fallback_delay | int | 回退延迟（纳秒） | 300000000 |
| dial.failure_threshold | int | 失败阈值 | 5 |
| dial.cool_down | int | 冷却时间（纳秒） | 30000000000 |
| dial.dns_strategy | string | DNS策略 (system, custom) | system |
| dial.dns_servers | array | DNS服务器列表 | ["1.1.1.1:53", "8.8.8.8:53"] |
| dial.dns_timeout | int | DNS超时（纳秒） | 2000000000 |
| proxies | array | 代理配置列表 | - |

### 代理配置参数

| 参数 | 类型 | 说明 | 适用类型 |
|------|------|------|----------|
| name | string | 代理名称 | 所有 |
| type | string | 代理类型 (tcp, socks5, http) | 所有 |
| remote_addr | string | 远程地址 | 所有 |
| local_addr | string | 本地地址 | tcp |
| auth | object | 认证信息 | socks5, http |
| auth.username | string | 用户名 | socks5, http |
| auth.password | string | 密码 | socks5, http |
| allow_cidrs | array | 允许的CIDR列表 | 所有 |
| idle_timeout | int | 空闲超时（纳秒） | 所有 |

## 环境变量配置

可以通过环境变量覆盖配置文件中的参数。环境变量的命名规则为：

- 服务端：`GPX_SERVER_<参数名>`
- 客户端：`GPX_CLIENT_<参数名>`

例如：
- `GPX_SERVER_AUTH_TOKEN=xyyhtl`
- `GPX_CLIENT_SERVER_CONTROL_ADDR=115.190.148.146:48086`

## 命令行参数

可以通过命令行参数覆盖配置文件中的参数。命令行参数的命名规则为：

- 服务端：`--<参数名>`
- 客户端：`--<参数名>`

例如：
- `./server --auth_token=xyyhtl`
- `./client --server_control_addr=115.190.148.146:48086`
