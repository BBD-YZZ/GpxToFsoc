#!/bin/bash

# 发布脚本
set -e

VERSION=$1

if [ -z "$VERSION" ]; then
    echo "Usage: ./release.sh <version>"
    exit 1
fi

echo "Releasing version $VERSION..."

# 创建输出目录
mkdir -p output

# 构建
./scripts/build.sh

# 生成发布说明
echo "Generating release notes..."
cat > output/RELEASE_NOTES.md << EOF
# GpxToFsoc Release Notes

## Version $VERSION

### Changes
- Initial release
- Support for TCP, UDP, HTTP, HTTPS, XTCP, STCP protocols
- Support for SOCKS5 and HTTP proxies
- P2P connection mode
- Traffic obfuscation and anti-antivirus detection
- Multi-platform support (Linux, Windows, macOS)
- Web dashboard and metrics

### Installation
1. Download the appropriate package for your platform
2. Extract the package
3. Configure the server and client settings
4. Run the server and client

### Configuration
See the configs directory for example configuration files.
EOF

echo "Release completed!"
echo "Build artifacts available in output directory:"
ls -la output/
