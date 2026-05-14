#!/bin/bash

# 服务端部署脚本
set -e

# 脚本配置
DEPLOY_DIR="./gpxtofsoc-server"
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

info "===== GpxToFsoc 服务端部署脚本 ====="

# 显示帮助信息
show_help() {
    echo "使用方法: ./deploy_server.sh [选项]"
    echo "选项:"
    echo "  --help, -h          显示帮助信息"
    echo "  --install           安装服务端"
    echo "  --uninstall         卸载服务端"
    echo "  --start             启动服务端"
    echo "  --stop              停止服务端"
    echo "  --restart           重启服务端"
    echo "  --status            查看服务端状态"
    echo "  --platform PLATFORM 指定平台 (linux, windows, darwin)"
    echo "  --version VERSION   指定版本号"
    echo "  --config CONFIG     指定配置文件路径"
    echo "  --port PORT         指定控制端口"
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
port="48086"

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
        --port)
            port=$2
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

# 安装服务端
install_server() {
    info "开始安装服务端..."
    
    # 创建部署目录
    mkdir -p "${DEPLOY_DIR}" "${CONFIG_DIR}" "${BIN_DIR}" "${LOG_DIR}"
    
    # 复制配置文件
    if [ -f "configs/server.json" ]; then
        cp -r configs/* "${CONFIG_DIR}/"
        info "配置文件已复制"
    else
        warning "未找到配置文件，将使用默认配置"
        # 创建默认配置文件
        cat > "${CONFIG_DIR}/server.json" << EOF
{
  "log_level": "info",
  "control_bind_addr": "0.0.0.0:${port}",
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
EOF
        info "默认配置文件已创建"
    fi
    
    # 复制可执行文件
    if [ -d "output" ]; then
        case "$platform" in
            linux)
                if [ -f "output/linux_amd64/server" ]; then
                    cp "output/linux_amd64/server" "${BIN_DIR}/"
                    chmod +x "${BIN_DIR}/server"
                    info "Linux服务端可执行文件已复制"
                else
                    error_exit "未找到Linux服务端可执行文件"
                fi
                ;;
            windows)
                if [ -f "output/windows_amd64/server.exe" ]; then
                    cp "output/windows_amd64/server.exe" "${BIN_DIR}/"
                    info "Windows服务端可执行文件已复制"
                else
                    error_exit "未找到Windows服务端可执行文件"
                fi
                ;;
            darwin)
                if [ -f "output/darwin_amd64/server" ]; then
                    cp "output/darwin_amd64/server" "${BIN_DIR}/"
                    chmod +x "${BIN_DIR}/server"
                    info "macOS服务端可执行文件已复制"
                else
                    error_exit "未找到macOS服务端可执行文件"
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
            cat > "${DEPLOY_DIR}/gpxtofsoc-server.service" << EOF
[Unit]
Description=GpxToFsoc Server
After=network.target

[Service]
Type=simple
WorkingDirectory=${DEPLOY_DIR}
ExecStart=${BIN_DIR}/server -config ${CONFIG_DIR}/server.json
Restart=on-failure
RestartSec=5s

[Install]
WantedBy=multi-user.target
EOF
            info "systemd服务文件已创建"
            ;;
        windows)
            # 创建Windows启动脚本
            cat > "${DEPLOY_DIR}/start_server.bat" << EOF
@echo off
cd "%~dp0"
bin\server.exe -config configs\server.json
EOF
            info "Windows启动脚本已创建"
            ;;
        darwin)
            # 创建macOS启动脚本
            cat > "${DEPLOY_DIR}/start_server.sh" << EOF
#!/bin/bash
cd "$(dirname "$0")"
bin/server -config configs/server.json
EOF
            chmod +x "${DEPLOY_DIR}/start_server.sh"
            info "macOS启动脚本已创建"
            ;;
    esac
    
    info "服务端安装完成"
}

# 卸载服务端
uninstall_server() {
    info "开始卸载服务端..."
    
    # 停止服务
    if [ -f "${DEPLOY_DIR}/gpxtofsoc-server.service" ]; then
        sudo systemctl stop gpxtofsoc-server
        sudo systemctl disable gpxtofsoc-server
        info "systemd服务已停止并禁用"
    fi
    
    # 删除部署目录
    if [ -d "${DEPLOY_DIR}" ]; then
        rm -rf "${DEPLOY_DIR}"
        info "部署目录已删除"
    else
        warning "部署目录不存在"
    fi
    
    info "服务端卸载完成"
}

# 启动服务端
start_server() {
    info "开始启动服务端..."
    
    if [ ! -d "${DEPLOY_DIR}" ]; then
        error_exit "部署目录不存在，请先安装服务端"
    fi
    
    case "$platform" in
        linux)
            if [ -f "${DEPLOY_DIR}/gpxtofsoc-server.service" ]; then
                sudo systemctl start gpxtofsoc-server
                info "服务端已启动 (systemd)"
            else
                # 直接启动
                cd "${DEPLOY_DIR}" && "${BIN_DIR}/server" -config "${CONFIG_DIR}/server.json" &
                info "服务端已启动 (直接运行)"
            fi
            ;;
        windows)
            if [ -f "${DEPLOY_DIR}/start_server.bat" ]; then
                start "GpxToFsoc Server" "${DEPLOY_DIR}/start_server.bat"
                info "服务端已启动"
            else
                error_exit "启动脚本不存在"
            fi
            ;;
        darwin)
            if [ -f "${DEPLOY_DIR}/start_server.sh" ]; then
                cd "${DEPLOY_DIR}" && ./start_server.sh &
                info "服务端已启动"
            else
                error_exit "启动脚本不存在"
            fi
            ;;
    esac
    
    info "服务端启动完成"
}

# 停止服务端
stop_server() {
    info "开始停止服务端..."
    
    case "$platform" in
        linux)
            if [ -f "${DEPLOY_DIR}/gpxtofsoc-server.service" ]; then
                sudo systemctl stop gpxtofsoc-server
                info "服务端已停止 (systemd)"
            else
                # 查找进程并停止
                PID=$(ps aux | grep "server -config" | grep -v grep | awk '{print $2}')
                if [ ! -z "$PID" ]; then
                    kill $PID
                    info "服务端已停止 (进程 $PID)"
                else
                    warning "服务端进程未找到"
                fi
            fi
            ;;
        windows)
            # Windows停止逻辑
            taskkill /F /IM server.exe 2>/dev/null || warning "服务端进程未找到"
            info "服务端已停止"
            ;;
        darwin)
            # 查找进程并停止
            PID=$(ps aux | grep "server -config" | grep -v grep | awk '{print $2}')
            if [ ! -z "$PID" ]; then
                kill $PID
                info "服务端已停止 (进程 $PID)"
            else
                warning "服务端进程未找到"
            fi
            ;;
    esac
    
    info "服务端停止完成"
}

# 重启服务端
restart_server() {
    info "开始重启服务端..."
    stop_server
    sleep 2
    start_server
    info "服务端重启完成"
}

# 查看服务端状态
status_server() {
    info "查看服务端状态..."
    
    case "$platform" in
        linux)
            if [ -f "${DEPLOY_DIR}/gpxtofsoc-server.service" ]; then
                sudo systemctl status gpxtofsoc-server
            else
                # 查找进程
                PID=$(ps aux | grep "server -config" | grep -v grep | awk '{print $2}')
                if [ ! -z "$PID" ]; then
                    info "服务端正在运行 (进程 $PID)"
                else
                    warning "服务端未运行"
                fi
            fi
            ;;
        windows)
            # Windows状态检查
            tasklist | findstr server.exe >nul
            if [ $? -eq 0 ]; then
                info "服务端正在运行"
            else
                warning "服务端未运行"
            fi
            ;;
        darwin)
            # 查找进程
            PID=$(ps aux | grep "server -config" | grep -v grep | awk '{print $2}')
            if [ ! -z "$PID" ]; then
                info "服务端正在运行 (进程 $PID)"
            else
                warning "服务端未运行"
            fi
            ;;
    esac
}

# 执行命令
if $install; then
    install_server
elif $uninstall; then
    uninstall_server
elif $start; then
    start_server
elif $stop; then
    stop_server
elif $restart; then
    restart_server
elif $status; then
    status_server
else
    show_help
    exit 1
fi

info "部署脚本执行完成"
