#!/bin/bash

# 测试脚本
set -e

# 测试类型：unit, integration, all
TEST_TYPE=${TEST_TYPE:-"all"}
# 是否生成覆盖率报告
COVERAGE=${COVERAGE:-"false"}

# 运行单元测试
run_unit_tests() {
    echo "Running unit tests..."
    if [ "$COVERAGE" = "true" ]; then
        go test -v -coverprofile=coverage.out ./...
        go tool cover -html=coverage.out -o coverage.html
        echo "Coverage report generated: coverage.html"
    else
        go test -v ./...
    fi
}

# 运行集成测试
run_integration_tests() {
    echo "Running integration tests..."
    # 这里可以添加集成测试的具体命令
    # 例如：go test -v ./internal/integration/...
    echo "Integration tests not implemented yet"
}

# 根据测试类型执行测试
case "$TEST_TYPE" in
    "unit")
        run_unit_tests
        ;;
    "integration")
        run_integration_tests
        ;;
    "all")
        run_unit_tests
        run_integration_tests
        ;;
    *)
        echo "Invalid test type: $TEST_TYPE"
        echo "Valid types: unit, integration, all"
        exit 1
        ;;
esac

echo "Test completed!"
