# GpxToFsoc 部署指南

## 1. 部署准备

### 1.1 系统要求
- **服务端**：
  - Linux、Windows或macOS操作系统
  - 公网IP地址
  - 开放相应端口（默认：48086-48088）
- **客户端**：
  - Linux、Windows或macOS操作系统
  - 能够访问互联网

### 1.2 构建产物
在部署前，需要先运行构建脚本生成构建产物：

```bash
# 运行构建脚本
bash scripts/build.sh
```

构建完成后，会在 `output` 目录生成以下平台的构建产物：
- `linux_amd64`：Linux平台
- `windows_amd64`：Windows平台
- `darwin_amd64`：macOS平台

## 2. 服务端部署

### 2.1 使用部署脚本

#### 2.1.1 安装服务端

```bash
# 在Linux/macOS上
bash scripts/deploy/deploy_server.sh --install --platform linux

# 在Windows上（使用Git Bash或WSL）
bash scripts/deploy/deploy_server.sh --install --platform windows
```

#### 2.1.2 启动服务端

```bash
# 启动服务端
bash scripts/deploy/deploy_server.sh --start

# 查看服务端状态
bash scripts/deploy/deploy_server.sh --status

# 停止服务端
bash scripts/deploy/deploy_server.sh --stop

# 重启服务端
bash scripts/deploy/deploy_server.sh --restart
```

### 2.2 手动部署

#### 2.2.1 Linux平台

1. **复制文件**：
   ```bash
   mkdir -p /opt/gpxtofsoc/server/{bin,configs,logs}
   cp output/linux_amd64/server /opt/gpxtofsoc/server/bin/
   cp -r configs/* /opt/gpxtofsoc/server/configs/
   chmod +x /opt/gpxtofsoc/server/bin/server
   ```

2. **创建systemd服务**：
   ```bash
   cat > /etc/systemd/system/gpxtofsoc-server.service << EOF
   [Unit]
   Description=GpxToFsoc Server
   After=network.target

   [Service]
   Type=simple
   WorkingDirectory=/opt/gpxtofsoc/server
   ExecStart=/opt/gpxtofsoc/server/bin/server -config /opt/gpxtofsoc/server/configs/server.json
   Restart=on-failure
   RestartSec=5s

   [Install]
   WantedBy=multi-user.target
   EOF
   ```

3. **启动服务**：
   ```bash
   systemctl daemon-reload
   systemctl enable gpxtofsoc-server
   systemctl start gpxtofsoc-server
   ```

#### 2.2.2 Windows平台

1. **复制文件**：
   - 创建目录 `C:\gpxtofsoc\server\{bin,configs,logs}`
   - 复制 `output\windows_amd64\server.exe` 到 `C:\gpxtofsoc\server\bin\`
   - 复制 `configs` 目录下的文件到 `C:\gpxtofsoc\server\configs\`

2. **创建启动脚本**：
   ```batch
   @echo off
   cd "C:\gpxtofsoc\server"
   bin\server.exe -config configs\server.json
   ```

3. **设置为系统服务**（可选）：
   使用 `NSSM` 或其他工具将客户端注册为系统服务。

#### 2.2.3 macOS平台

1. **复制文件**：
   ```bash
   mkdir -p /usr/local/gpxtofsoc/server/{bin,configs,logs}
   cp output/darwin_amd64/server /usr/local/gpxtofsoc/server/bin/
   cp -r configs/* /usr/local/gpxtofsoc/server/configs/
   chmod +x /usr/local/gpxtofsoc/server/bin/server
   ```

2. **创建启动脚本**：
   ```bash
   #!/bin/bash
   cd /usr/local/gpxtofsoc/server
   bin/server -config configs/server.json
   ```

3. **启动服务**：
   ```bash
   cd /usr/local/gpxtofsoc/server
   ./start_server.sh &
   ```

### 2.3 配置说明

服务端配置文件 `server.json` 主要参数说明：

| 参数 | 说明 | 默认值 |
|------|------|--------|
| `log_level` | 日志级别（debug, info, warn, error） | info |
| `control_bind_addr` | 控制连接绑定地址 | 0.0.0.0:48086 |
| `data_bind_addr` | 数据连接绑定地址 | 0.0.0.0:48087 |
| `metrics_bind_addr` | 监控指标绑定地址 | 0.0.0.0:48088 |
| `metrics_auth` | 监控指标认证信息 | {"username": "admin", "password": "admin"} |
| `auth_token` | 认证令牌 | xyyhtl |
| `heartbeat_ttl` | 心跳超时时间（纳秒） | 45000000000 |

## 3. 客户端部署

### 3.1 使用部署脚本

#### 3.1.1 安装客户端

```bash
# 在Linux/macOS上
bash scripts/deploy/deploy_client.sh --install --platform linux --server 115.190.148.146:48086

# 在Windows上（使用Git Bash或WSL）
bash scripts/deploy/deploy_client.sh --install --platform windows --server 115.190.148.146:48086
```

#### 3.1.2 启动客户端

```bash
# 启动客户端
bash scripts/deploy/deploy_client.sh --start

# 查看客户端状态
bash scripts/deploy/deploy_client.sh --status

# 停止客户端
bash scripts/deploy/deploy_client.sh --stop

# 重启客户端
bash scripts/deploy/deploy_client.sh --restart
```

### 3.2 手动部署

#### 3.2.1 Linux平台

1. **复制文件**：
   ```bash
   mkdir -p /opt/gpxtofsoc/client/{bin,configs,logs}
   cp output/linux_amd64/client /opt/gpxtofsoc/client/bin/
   cp -r configs/* /opt/gpxtofsoc/client/configs/
   chmod +x /opt/gpxtofsoc/client/bin/client
   ```

2. **创建systemd服务**：
   ```bash
   cat > /etc/systemd/system/gpxtofsoc-client.service << EOF
   [Unit]
   Description=GpxToFsoc Client
   After=network.target

   [Service]
   Type=simple
   WorkingDirectory=/opt/gpxtofsoc/client
   ExecStart=/opt/gpxtofsoc/client/bin/client -config /opt/gpxtofsoc/client/configs/client.json
   Restart=on-failure
   RestartSec=5s

   [Install]
   WantedBy=multi-user.target
   EOF
   ```

3. **启动服务**：
   ```bash
   systemctl daemon-reload
   systemctl enable gpxtofsoc-client
   systemctl start gpxtofsoc-client
   ```

#### 3.2.2 Windows平台

1. **复制文件**：
   - 创建目录 `C:\gpxtofsoc\client\{bin,configs,logs}`
   - 复制 `output\windows_amd64\client.exe` 到 `C:\gpxtofsoc\client\bin\`
   - 复制 `configs` 目录下的文件到 `C:\gpxtofsoc\client\configs\`

2. **创建启动脚本**：
   ```batch
   @echo off
   cd "C:\gpxtofsoc\client"
   bin\client.exe -config configs\client.json
   ```

3. **设置为系统服务**（可选）：
   使用 `NSSM` 或其他工具将客户端注册为系统服务。

#### 3.2.3 macOS平台

1. **复制文件**：
   ```bash
   mkdir -p /usr/local/gpxtofsoc/client/{bin,configs,logs}
   cp output/darwin_amd64/client /usr/local/gpxtofsoc/client/bin/
   cp -r configs/* /usr/local/gpxtofsoc/client/configs/
   chmod +x /usr/local/gpxtofsoc/client/bin/client
   ```

2. **创建启动脚本**：
   ```bash
   #!/bin/bash
   cd /usr/local/gpxtofsoc/client
   bin/client -config configs/client.json
   ```

3. **启动服务**：
   ```bash
   cd /usr/local/gpxtofsoc/client
   ./start_client.sh &
   ```

### 3.3 配置说明

客户端配置文件 `client.json` 主要参数说明：

| 参数 | 说明 | 默认值 |
|------|------|--------|
| `log_level` | 日志级别（debug, info, warn, error） | info |
| `server_control_addr` | 服务端控制地址 | 115.190.148.146:48086 |
| `server_data_addr` | 服务端数据地址 | 115.190.148.146:48087 |
| `auth_token` | 认证令牌 | xyyhtl |
| `client_id` | 客户端ID | node-a |
| `heartbeat_interval` | 心跳间隔（纳秒） | 15000000000 |
| `reconnect_min` | 最小重连时间（纳秒） | 1000000000 |
| `reconnect_max` | 最大重连时间（纳秒） | 30000000000 |
| `proxies` | 代理配置列表 | 包含TCP和SOCKS5代理 |

## 4. Docker部署

### 4.1 服务端Docker部署

1. **创建Dockerfile**：
   ```dockerfile
   FROM alpine:latest

   WORKDIR /app

   COPY output/linux_amd64/server /app/
   COPY configs /app/configs/

   EXPOSE 48086 48087 48088

   CMD ["./server", "-config", "configs/server.json"]
   ```

2. **构建镜像**：
   ```bash
   docker build -t gpxtofsoc-server .
   ```

3. **运行容器**：
   ```bash
   docker run -d --name gpxtofsoc-server -p 48086:48086 -p 48087:48087 -p 48088:48088 gpxtofsoc-server
   ```

### 4.2 客户端Docker部署

1. **创建Dockerfile**：
   ```dockerfile
   FROM alpine:latest

   WORKDIR /app

   COPY output/linux_amd64/client /app/
   COPY configs /app/configs/

   CMD ["./client", "-config", "configs/client.json"]
   ```

2. **构建镜像**：
   ```bash
   docker build -t gpxtofsoc-client .
   ```

3. **运行容器**：
   ```bash
   docker run -d --name gpxtofsoc-client gpxtofsoc-client
   ```

## 5. 常见问题处理

### 5.1 端口占用

如果遇到端口占用问题，可以修改配置文件中的端口号：

```json
{
  "control_bind_addr": "0.0.0.0:48086",
  "data_bind_addr": "0.0.0.0:48087",
  "metrics_bind_addr": "0.0.0.0:48088"
}
```

### 5.2 连接失败

1. **检查网络连接**：确保客户端能够访问服务端
2. **检查防火墙**：确保服务端端口已开放
3. **检查认证令牌**：确保客户端和服务端的 `auth_token` 一致
4. **检查配置文件**：确保配置文件中的服务端地址正确

### 5.3 性能优化

1. **调整Yamux配置**：
   ```json
   "yamux": {
     "keepalive_interval": 10000000000,
     "connection_write_timeout": 10000000000,
     "stream_close_timeout": 5000000000
   }
   ```

2. **调整心跳设置**：
   ```json
   "heartbeat_interval": 15000000000,
   "heartbeat_ttl": 45000000000
   ```

### 5.4 日志查看

- **服务端日志**：
  ```bash
  # Linux
  journalctl -u gpxtofsoc-server
  
  # Windows
  查看启动目录下的日志文件
  ```

- **客户端日志**：
  ```bash
  # Linux
  journalctl -u gpxtofsoc-client
  
  # Windows
  查看启动目录下的日志文件
  ```

## 6. 安全注意事项

1. **修改认证令牌**：默认的 `auth_token` 为 `xyyhtl`，请在生产环境中修改为强密码
2. **限制访问**：使用 `allow_cidrs` 限制允许访问的IP范围
3. **加密传输**：确保使用TLS加密传输
4. **定期更新**：定期更新软件版本以修复安全漏洞

## 7. 升级指南

1. **停止服务**：
   ```bash
   bash scripts/deploy/deploy_server.sh --stop
   bash scripts/deploy/deploy_client.sh --stop
   ```

2. **重新构建**：
   ```bash
   bash scripts/build.sh
   ```

3. **重新安装**：
   ```bash
   bash scripts/deploy/deploy_server.sh --install
   bash scripts/deploy/deploy_client.sh --install
   ```

4. **启动服务**：
   ```bash
   bash scripts/deploy/deploy_server.sh --start
   bash scripts/deploy/deploy_client.sh --start
   ```

## 8. 故障排除

### 8.1 服务无法启动

1. **检查配置文件**：确保配置文件格式正确
2. **检查权限**：确保可执行文件有执行权限
3. **检查端口**：确保端口未被占用
4. **查看日志**：查看日志文件了解具体错误

### 8.2 客户端无法连接服务端

1. **检查网络**：确保客户端能够访问服务端IP和端口
2. **检查防火墙**：确保服务端防火墙已开放相应端口
3. **检查认证令牌**：确保客户端和服务端的认证令牌一致
4. **检查配置**：确保客户端配置文件中的服务端地址正确

### 8.3 代理服务无法访问

1. **检查代理配置**：确保代理配置正确
2. **检查本地服务**：确保本地服务正常运行
3. **检查防火墙**：确保本地防火墙允许代理访问
4. **查看日志**：查看客户端日志了解具体错误

## 9. 总结

本部署指南提供了GpxToFsoc的详细部署步骤和配置方法，包括：

- 服务端和客户端的部署方式
- 不同平台的部署步骤
- Docker部署方法
- 常见问题处理
- 安全注意事项
- 升级指南
- 故障排除

通过本指南，您应该能够成功部署和运行GpxToFsoc服务，实现安全、高效的内网穿透功能。
