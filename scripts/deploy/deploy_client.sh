#!/bin/bash

# 客户端部署脚本
set -e

# 脚本配置
DEPLOY_DIR="./gpxtofsoc-client"
CONFIG_DIR="${DEPLOY_DIR}/configs"
BIN_DIR="${DEPLOY_DIR}/bin"
LOG_DIR="${DEPLOY_DIR}/logs"
SCRIPT_LOG="${DEPLOY_DIR}/deploy.log"

# 颜色输出
GREEN="\033[0;32m"
YELLOW="\033[1;33m"
RED="\033[0;31m"
NC="\033[0m" # No Color

# 日志记录函数
log() {
    local level=$1
    local message=$2
    local timestamp=$(date +"%Y-%m-%d %H:%M:%S")
    echo "[$timestamp] [$level] $message"
    if [ -d "$(dirname "$SCRIPT_LOG")" ]; then
        echo "[$timestamp] [$level] $message" >> "$SCRIPT_LOG"
    fi
}

# 错误处理函数
error_exit() {
    local message=$1
    log "ERROR" "$message"
    echo -e "${RED}错误: $message${NC}"
    exit 1
}

# 警告处理函数
warning() {
    local message=$1
    log "WARNING" "$message"
    echo -e "${YELLOW}警告: $message${NC}"
}

# 信息处理函数
info() {
    local message=$1
    log "INFO" "$message"
    echo -e "${GREEN}$message${NC}"
}

# 确保日志目录存在
mkdir -p "$(dirname "$SCRIPT_LOG")"

info "===== GpxToFsoc 客户端部署脚本 ====="

# 显示帮助信息
show_help() {
    echo "使用方法: ./deploy_client.sh [选项]"
    echo "选项:"
    echo "  --help, -h          显示帮助信息"
    echo "  --install           安装客户端"
    echo "  --uninstall         卸载客户端"
    echo "  --start             启动客户端"
    echo "  --stop              停止客户端"
    echo "  --restart           重启客户端"
    echo "  --status            查看客户端状态"
    echo "  --platform PLATFORM 指定平台 (linux, windows, darwin)"
    echo "  --version VERSION   指定版本号"
    echo "  --config CONFIG     指定配置文件路径"
    echo "  --server SERVER     指定服务端地址"
}

# 解析命令行参数
install=false
uninstall=false
start=false
stop=false
restart=false
status=false
platform=$(uname -s | tr '[:upper:]' '[:lower:]')
version="1.0.0"
config=""
server=""

while [[ $# -gt 0 ]]; do
    case $1 in
        --help|-h)
            show_help
            exit 0
            ;;
        --install)
            install=true
            ;;
        --uninstall)
            uninstall=true
            ;;
        --start)
            start=true
            ;;
        --stop)
            stop=true
            ;;
        --restart)
            restart=true
            ;;
        --status)
            status=true
            ;;
        --platform)
            platform=$2
            shift
            ;;
        --version)
            version=$2
            shift
            ;;
        --config)
            config=$2
            shift
            ;;
        --server)
            server=$2
            shift
            ;;
        *)
            error_exit "未知选项: $1"
            show_help
            exit 1
            ;;
    esac
    shift
done

# 检查平台
case "$platform" in
    linux|windows|darwin)
        info "部署平台: $platform"
        ;;
    *)
        error_exit "不支持的平台: $platform"
        ;;
esac

# 安装客户端
install_client() {
    info "开始安装客户端..."
    
    # 创建部署目录
    mkdir -p "${DEPLOY_DIR}" "${CONFIG_DIR}" "${BIN_DIR}" "${LOG_DIR}"
    
    # 复制配置文件
    if [ -f "configs/client.json" ]; then
        cp -r configs/* "${CONFIG_DIR}/"
        info "配置文件已复制"
    else
        warning "未找到配置文件，将使用默认配置"
        # 创建默认配置文件
        cat > "${CONFIG_DIR}/client.json" << EOF
{
  "log_level": "info",
  "server_control_addr": "${server:-115.190.148.146:48086}",
  "server_data_addr": "${server:-115.190.148.146:48087}",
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
    },
    {
      "name": "socks",
      "type": "socks5",
      "remote_addr": "0.0.0.0:48090",
      "auth": { "username": "admin123", "password": "admin123" },
      "allow_cidrs": ["0.0.0.0/0"],
      "idle_timeout": 60000000000
    }
  ]
}
EOF
        info "默认配置文件已创建"
    fi
    
    # 复制可执行文件
    if [ -d "output" ]; then
        case "$platform" in
            linux)
                if [ -f "output/linux_amd64/client" ]; then
                    cp "output/linux_amd64/client" "${BIN_DIR}/"
                    chmod +x "${BIN_DIR}/client"
                    info "Linux客户端可执行文件已复制"
                else
                    error_exit "未找到Linux客户端可执行文件"
                fi
                ;;
            windows)
                if [ -f "output/windows_amd64/client.exe" ]; then
                    cp "output/windows_amd64/client.exe" "${BIN_DIR}/"
                    info "Windows客户端可执行文件已复制"
                else
                    error_exit "未找到Windows客户端可执行文件"
                fi
                ;;
            darwin)
                if [ -f "output/darwin_amd64/client" ]; then
                    cp "output/darwin_amd64/client" "${BIN_DIR}/"
                    chmod +x "${BIN_DIR}/client"
                    info "macOS客户端可执行文件已复制"
                else
                    error_exit "未找到macOS客户端可执行文件"
                fi
                ;;
        esac
    else
        error_exit "未找到输出目录，请先运行构建脚本"
    fi
    
    # 创建启动脚本
    case "$platform" in
        linux)
            # 创建systemd服务文件
            cat > "${DEPLOY_DIR}/gpxtofsoc-client.service" << EOF
[Unit]
Description=GpxToFsoc Client
After=network.target

[Service]
Type=simple
WorkingDirectory=${DEPLOY_DIR}
ExecStart=${BIN_DIR}/client -config ${CONFIG_DIR}/client.json
Restart=on-failure
RestartSec=5s

[Install]
WantedBy=multi-user.target
EOF
            info "systemd服务文件已创建"
            ;;
        windows)
            # 创建Windows启动脚本
            cat > "${DEPLOY_DIR}/start_client.bat" << EOF
@echo off
cd "%~dp0"
bin\client.exe -config configs\client.json
EOF
            info "Windows启动脚本已创建"
            ;;
        darwin)
            # 创建macOS启动脚本
            cat > "${DEPLOY_DIR}/start_client.sh" << EOF
#!/bin/bash
cd "$(dirname "$0")"
bin/client -config configs/client.json
EOF
            chmod +x "${DEPLOY_DIR}/start_client.sh"
            info "macOS启动脚本已创建"
            ;;
    esac
    
    info "客户端安装完成"
}

# 卸载客户端
uninstall_client() {
    info "开始卸载客户端..."
    
    # 停止服务
    if [ -f "${DEPLOY_DIR}/gpxtofsoc-client.service" ]; then
        sudo systemctl stop gpxtofsoc-client
        sudo systemctl disable gpxtofsoc-client
        info "systemd服务已停止并禁用"
    fi
    
    # 删除部署目录
    if [ -d "${DEPLOY_DIR}" ]; then
        rm -rf "${DEPLOY_DIR}"
        info "部署目录已删除"
    else
        warning "部署目录不存在"
    fi
    
    info "客户端卸载完成"
}

# 启动客户端
start_client() {
    info "开始启动客户端..."
    
    if [ ! -d "${DEPLOY_DIR}" ]; then
        error_exit "部署目录不存在，请先安装客户端"
    fi
    
    case "$platform" in
        linux)
            if [ -f "${DEPLOY_DIR}/gpxtofsoc-client.service" ]; then
                sudo systemctl start gpxtofsoc-client
                info "客户端已启动 (systemd)"
            else
                # 直接启动
                cd "${DEPLOY_DIR}" && "${BIN_DIR}/client" -config "${CONFIG_DIR}/client.json" &
                info "客户端已启动 (直接运行)"
            fi
            ;;
        windows)
            if [ -f "${DEPLOY_DIR}/start_client.bat" ]; then
                start "GpxToFsoc Client" "${DEPLOY_DIR}/start_client.bat"
                info "客户端已启动"
            else
                error_exit "启动脚本不存在"
            fi
            ;;
        darwin)
            if [ -f "${DEPLOY_DIR}/start_client.sh" ]; then
                cd "${DEPLOY_DIR}" && ./start_client.sh &
                info "客户端已启动"
            else
                error_exit "启动脚本不存在"
            fi
            ;;
    esac
    
    info "客户端启动完成"
}

# 停止客户端
stop_client() {
    info "开始停止客户端..."
    
    case "$platform" in
        linux)
            if [ -f "${DEPLOY_DIR}/gpxtofsoc-client.service" ]; then
                sudo systemctl stop gpxtofsoc-client
                info "客户端已停止 (systemd)"
            else
                # 查找进程并停止
                PID=$(ps aux | grep "client -config" | grep -v grep | awk '{print $2}')
                if [ ! -z "$PID" ]; then
                    kill $PID
                    info "客户端已停止 (进程 $PID)"
                else
                    warning "客户端进程未找到"
                fi
            fi
            ;;
        windows)
            # Windows停止逻辑
            taskkill /F /IM client.exe 2>/dev/null || warning "客户端进程未找到"
            info "客户端已停止"
            ;;
        darwin)
            # 查找进程并停止
            PID=$(ps aux | grep "client -config" | grep -v grep | awk '{print $2}')
            if [ ! -z "$PID" ]; then
                kill $PID
                info "客户端已停止 (进程 $PID)"
            else
                warning "客户端进程未找到"
            fi
            ;;
    esac
    
    info "客户端停止完成"
}

# 重启客户端
restart_client() {
    info "开始重启客户端..."
    stop_client
    sleep 2
    start_client
    info "客户端重启完成"
}

# 查看客户端状态
status_client() {
    info "查看客户端状态..."
    
    case "$platform" in
        linux)
            if [ -f "${DEPLOY_DIR}/gpxtofsoc-client.service" ]; then
                sudo systemctl status gpxtofsoc-client
            else
                # 查找进程
                PID=$(ps aux | grep "client -config" | grep -v grep | awk '{print $2}')
                if [ ! -z "$PID" ]; then
                    info "客户端正在运行 (进程 $PID)"
                else
                    warning "客户端未运行"
                fi
            fi
            ;;
        windows)
            # Windows状态检查
            tasklist | findstr client.exe >nul
            if [ $? -eq 0 ]; then
                info "客户端正在运行"
            else
                warning "客户端未运行"
            fi
            ;;
        darwin)
            # 查找进程
            PID=$(ps aux | grep "client -config" | grep -v grep | awk '{print $2}')
            if [ ! -z "$PID" ]; then
                info "客户端正在运行 (进程 $PID)"
            else
                warning "客户端未运行"
            fi
            ;;
    esac
}

# 执行命令
if $install; then
    install_client
elif $uninstall; then
    uninstall_client
elif $start; then
    start_client
elif $stop; then
    stop_client
elif $restart; then
    restart_client
elif $status; then
    status_client
else
    show_help
    exit 1
fi

info "部署脚本执行完成"
