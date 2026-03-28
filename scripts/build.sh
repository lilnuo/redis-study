#!/bin/bash

# Redis Study - 构建脚本

set -e

echo "=== Redis Study 构建脚本 ==="

# 1. 检查 Go 环境
echo "[1/4] 检查 Go 环境..."
if ! command -v go &> /dev/null; then
    echo "错误: 未找到 Go，请先安装 Go 1.20+"
    exit 1
fi
go version

# 2. 检查 Redis
echo "[2/4] 检查 Redis..."
if command -v redis-cli &> /dev/null; then
    if redis-cli ping &> /dev/null; then
        echo "Redis 已运行"
    else
        echo "警告: Redis 未运行，请运行: redis-server"
    fi
else
    echo "警告: 未找到 redis-cli (可选)"
fi

# 3. 下载依赖
echo "[3/4] 下载 Go 依赖..."
go mod tidy

# 4. 构建
echo "[4/4] 构建项目..."
go build -o bin/stageA ./StageA/
go build -o bin/stageD ./StageD/

echo ""
echo "=== 构建完成 ==="
echo "可执行文件: bin/stageA, bin/stageD"
echo ""
echo "运行示例:"
echo "  ./bin/stageA  # 运行 StageA 示例"
echo "  ./bin/stageD  # 运行 StageD 示例"
