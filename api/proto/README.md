# 协议定义文档

## 概述

本文档定义了服务端和客户端之间的通信协议，包括控制连接和数据连接的消息格式。

## 消息格式

所有消息均使用JSON格式，包含一个`type`字段用于标识消息类型。

### 基本消息结构

```json
{
  "type": "message_type"
}
```

## 消息类型

### 1. 认证请求 (auth)

客户端向服务端发送认证请求，用于建立连接。

**请求格式：**
```json
{
  "type": "auth",
  "token": "xyyhtl",
  "client_id": "node-a"
}
```

**字段说明：**
- `type`：消息类型，固定为"auth"
- `token`：认证令牌，与服务端配置的auth_token一致
- `client_id`：客户端唯一标识符

### 2. 认证响应 (auth_resp)

服务端对认证请求的响应。

**响应格式：**
```json
{
  "type": "auth_resp",
  "success": true,
  "error": ""
}
```

**字段说明：**
- `type`：消息类型，固定为"auth_resp"
- `success`：认证是否成功
- `error`：错误信息，认证成功时为空字符串

### 3. 心跳请求 (heartbeat)

客户端定期向服务端发送心跳请求，用于保持连接活跃。

**请求格式：**
```json
{
  "type": "heartbeat"
}
```

**字段说明：**
- `type`：消息类型，固定为"heartbeat"

### 4. 心跳响应 (heartbeat_resp)

服务端对心跳请求的响应。

**响应格式：**
```json
{
  "type": "heartbeat_resp"
}
```

**字段说明：**
- `type`：消息类型，固定为"heartbeat_resp"

### 5. 注册代理 (register_proxy)

客户端向服务端注册代理服务。

**请求格式：**
```json
{
  "type": "register_proxy",
  "proxy": {
    "name": "web",
    "type": "tcp",
    "remote_addr": ":48089",
    "local_addr": "127.0.0.1:8080",
    "allow_cidrs": ["0.0.0.0/0"],
    "idle_timeout": 60000000000
  }
}
```

**字段说明：**
- `type`：消息类型，固定为"register_proxy"
- `proxy`：代理配置对象

**代理配置字段说明：**
- `name`：代理名称，唯一标识符
- `type`：代理类型，支持"tcp"、"socks5"、"http"
- `remote_addr`：远程监听地址
- `local_addr`：本地服务地址（TCP类型需要）
- `auth`：认证信息（SOCKS5和HTTP类型需要）
- `allow_cidrs`：允许访问的CIDR列表
- `idle_timeout`：空闲超时时间（纳秒）

### 6. 注册代理响应 (register_proxy_resp)

服务端对代理注册请求的响应。

**响应格式：**
```json
{
  "type": "register_proxy_resp",
  "success": true,
  "error": ""
}
```

**字段说明：**
- `type`：消息类型，固定为"register_proxy_resp"
- `success`：注册是否成功
- `error`：错误信息，注册成功时为空字符串

## 通信流程

### 1. 认证流程

```
客户端                          服务端
  |                               |
  |-------- auth request --------->|
  |                               |
  |<------- auth response --------|
  |                               |
```

### 2. 心跳流程

```
客户端                          服务端
  |                               |
  |----- heartbeat request ------>|
  |                               |
  |<---- heartbeat response -----|
  |                               |
```

### 3. 代理注册流程

```
客户端                          服务端
  |                               |
  |---- register proxy request --->|
  |                               |
  |<-- register proxy response --|
  |                               |
```

## 数据连接

数据连接使用二进制流传输，使用Yamux协议进行多路复用。

### Yamux流类型

- **控制流**：用于传输控制消息
- **数据流**：用于传输代理数据

### 数据流格式

数据流直接传输二进制数据，不进行JSON编码。

## 错误处理

所有响应消息都可能包含错误信息，客户端应根据`success`字段判断操作是否成功，并在失败时处理错误信息。

### 常见错误码

- `invalid_token`：认证令牌无效
- `client_already_connected`：客户端已连接
- `proxy_already_registered`：代理已注册
- `invalid_proxy_config`：代理配置无效
- `internal_error`：内部错误

## 安全考虑

1. **TLS加密**：所有通信均使用TLS加密
2. **令牌认证**：使用令牌进行身份验证
3. **心跳检测**：定期检测连接状态
4. **超时处理**：设置合理的超时时间

## 扩展性

协议设计考虑了扩展性，可以通过添加新的消息类型来扩展功能，而不影响现有功能。

## 版本历史

- **v1.0**：初始版本，支持基本的认证、心跳和代理注册功能
