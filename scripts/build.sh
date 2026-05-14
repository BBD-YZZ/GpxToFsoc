#!/bin/bash

# 构建脚本
set -e

# 创建输出目录
mkdir -p output

# 默认构建配置
DEFAULT_PLATFORMS=("linux/amd64" "windows/amd64" "darwin/amd64")
if [ -z "$PLATFORMS" ]; then
    PLATFORMS=("${DEFAULT_PLATFORMS[@]}")
fi

# 构建函数
build() {
    local platform=$1
    local os=$(echo $platform | cut -d'/' -f1)
    local arch=$(echo $platform | cut -d'/' -f2)
    local output_dir="output/${os}_${arch}"
    
    # 清理旧的构建产物
    rm -rf "$output_dir"
    mkdir -p "$output_dir"
    
    echo "Building for $platform..."
    
    # 设置环境变量
    export GOOS=$os
    export GOARCH=$arch
    
    # 构建服务端
    if [ "$os" = "windows" ]; then
        go build -o "$output_dir/server.exe" cmd/server/main.go
    else
        go build -o "$output_dir/server" cmd/server/main.go
    fi
    
    # 构建客户端
    if [ "$os" = "windows" ]; then
        go build -o "$output_dir/client.exe" cmd/client/main.go
    else
        go build -o "$output_dir/client" cmd/client/main.go
    fi
    
    # 复制配置文件
    cp -r configs "$output_dir/"
    
    echo "Build for $platform completed!"
}

# 构建所有平台
for platform in "${PLATFORMS[@]}"; do
    build "$platform"
done

echo "Build completed!"
