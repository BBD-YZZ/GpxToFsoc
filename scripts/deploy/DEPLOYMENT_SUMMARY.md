# GpxToFsoc 部署脚本和指南使用总结

## 1. 部署脚本概述

本项目提供了一套完整的部署脚本，用于在不同平台上部署GpxToFsoc服务端和客户端。部署脚本具有以下特点：

- **跨平台支持**：支持Linux、Windows和macOS平台
- **功能完整**：包含安装、卸载、启动、停止、重启和状态查看功能
- **错误处理**：完善的错误处理和日志记录机制
- **配置灵活**：支持通过命令行参数自定义配置
- **系统服务集成**：在Linux平台上支持systemd服务管理

## 2. 部署脚本使用方法

### 2.1 服务端部署脚本

#### 2.1.1 基本用法

```bash
# 显示帮助信息
bash scripts/deploy/deploy_server.sh --help

# 安装服务端
bash scripts/deploy/deploy_server.sh --install --platform linux

# 启动服务端
bash scripts/deploy/deploy_server.sh --start

# 停止服务端
bash scripts/deploy/deploy_server.sh --stop

# 重启服务端
bash scripts/deploy/deploy_server.sh --restart

# 查看服务端状态
bash scripts/deploy/deploy_server.sh --status

# 卸载服务端
bash scripts/deploy/deploy_server.sh --uninstall
```

#### 2.1.2 自定义参数

```bash
# 指定平台
bash scripts/deploy/deploy_server.sh --install --platform windows

# 指定控制端口
bash scripts/deploy/deploy_server.sh --install --port 48086

# 指定版本号
bash scripts/deploy/deploy_server.sh --install --version 1.0.0
```

### 2.2 客户端部署脚本

#### 2.2.1 基本用法

```bash
# 显示帮助信息
bash scripts/deploy/deploy_client.sh --help

# 安装客户端
bash scripts/deploy/deploy_client.sh --install --platform linux --server 115.190.148.146:48086

# 启动客户端
bash scripts/deploy/deploy_client.sh --start

# 停止客户端
bash scripts/deploy/deploy_client.sh --stop

# 重启客户端
bash scripts/deploy/deploy_client.sh --restart

# 查看客户端状态
bash scripts/deploy/deploy_client.sh --status

# 卸载客户端
bash scripts/deploy/deploy_client.sh --uninstall
```

#### 2.2.2 自定义参数

```bash
# 指定平台
bash scripts/deploy/deploy_client.sh --install --platform windows

# 指定服务端地址
bash scripts/deploy/deploy_client.sh --install --server 192.168.1.100:48086

# 指定版本号
bash scripts/deploy/deploy_client.sh --install --version 1.0.0
```

## 3. 部署指南主要内容

部署指南文档 `DEPLOYMENT_GUIDE.md` 包含以下主要内容：

### 3.1 部署准备
- 系统要求
- 构建产物说明

### 3.2 服务端部署
- 使用部署脚本部署
- 手动部署步骤
- 配置说明

### 3.3 客户端部署
- 使用部署脚本部署
- 手动部署步骤
- 配置说明

### 3.4 Docker部署
- 服务端Docker部署
- 客户端Docker部署

### 3.5 常见问题处理
- 端口占用
- 连接失败
- 性能优化
- 日志查看

### 3.6 安全注意事项
- 修改认证令牌
- 限制访问
- 加密传输
- 定期更新

### 3.7 升级指南
- 停止服务
- 重新构建
- 重新安装
- 启动服务

### 3.8 故障排除
- 服务无法启动
- 客户端无法连接服务端
- 代理服务无法访问

## 4. 部署目录结构

部署完成后，会在当前目录创建以下结构：

### 4.1 服务端部署目录

```
gpxtofsoc-server/
├── bin/             # 可执行文件
│   ├── server       # Linux/macOS可执行文件
│   └── server.exe   # Windows可执行文件
├── configs/         # 配置文件
│   └── server.json  # 服务端配置
├── logs/            # 日志文件
├── deploy.log       # 部署脚本日志
└── gpxtofsoc-server.service  # systemd服务文件 (Linux)
```

### 4.2 客户端部署目录

```
gpxtofsoc-client/
├── bin/             # 可执行文件
│   ├── client       # Linux/macOS可执行文件
│   └── client.exe   # Windows可执行文件
├── configs/         # 配置文件
│   └── client.json  # 客户端配置
├── logs/            # 日志文件
├── deploy.log       # 部署脚本日志
└── gpxtofsoc-client.service  # systemd服务文件 (Linux)
```

## 5. 日志管理

部署脚本会生成详细的日志记录，帮助排查问题：

- **部署脚本日志**：`gpxtofsoc-server/deploy.log` 或 `gpxtofsoc-client/deploy.log`
- **应用程序日志**：`gpxtofsoc-server/logs/` 或 `gpxtofsoc-client/logs/` 目录下

## 6. 常见问题解决

### 6.1 部署脚本执行失败

- **问题**：脚本无法执行
  **解决**：确保脚本有执行权限，或使用 `bash` 命令运行

- **问题**：找不到构建产物
  **解决**：先运行 `bash scripts/build.sh` 生成构建产物

- **问题**：端口被占用
  **解决**：修改配置文件中的端口号，或停止占用端口的进程

### 6.2 服务启动失败

- **问题**：服务无法启动
  **解决**：查看日志文件，检查配置文件是否正确

- **问题**：认证失败
  **解决**：确保服务端和客户端的 `auth_token` 一致

- **问题**：连接超时
  **解决**：检查网络连接，确保服务端地址正确

## 7. 最佳实践

### 7.1 生产环境部署

1. **修改认证令牌**：在生产环境中，务必修改默认的 `auth_token`
2. **使用系统服务**：在Linux平台上，建议使用systemd服务管理
3. **配置防火墙**：确保开放必要的端口，限制不必要的访问
4. **定期备份**：定期备份配置文件和重要数据
5. **监控服务**：设置监控系统，及时发现和解决问题

### 7.2 性能优化

1. **调整Yamux配置**：根据网络环境调整Yamux参数
2. **优化心跳设置**：根据网络延迟调整心跳间隔
3. **合理配置代理**：根据实际需求配置代理服务
4. **资源分配**：为服务分配足够的CPU和内存资源

## 8. 总结

GpxToFsoc部署脚本和指南提供了一套完整的部署解决方案，支持在不同平台上快速部署和管理服务。通过使用这些工具，您可以：

- 快速部署服务端和客户端
- 方便地管理服务状态
- 灵活配置服务参数
- 及时排查和解决问题

部署脚本和指南的设计考虑了多平台兼容性、错误处理和日志记录，确保了部署过程的可靠性和可维护性。在使用过程中，如有任何问题，请参考部署指南中的故障排除部分，或查看日志文件了解详细信息。
