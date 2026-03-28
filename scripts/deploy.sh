#!/bin/bash

# Redis Study - 打包并提交到 GitHub
# 使用方法: ./scripts/deploy.sh [仓库名称]

set -e

REPO_NAME="${1:-redis-study}"
PROJECT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "$PROJECT_DIR"

echo "=== Redis Study 打包脚本 ==="
echo "项目目录: $PROJECT_DIR"
echo "仓库名称: $REPO_NAME"
echo ""

# 1. 创建 bin 目录（构建输出）
mkdir -p bin

# 2. 初始化 git 仓库（如果未初始化）
if [ ! -d ".git" ]; then
    echo "[1/6] 初始化 Git 仓库..."
    git init
    git config user.name "Your Name"
    git config user.email "your.email@example.com"
else
    echo "[1/6] Git 仓库已存在，跳过初始化"
fi

# 3. 添加所有文件
echo "[2/6] 添加文件到 Git..."
git add -A

# 4. 查看状态
echo "[3/6] 查看变更..."
git status --short

# 5. 创建提交
echo "[4/6] 创建提交..."
git commit -m "feat: Redis 学习项目 - StageA & StageD

- StageA: 核心数据类型示例 (String/Hash/List/Set/ZSet/HLL/Geo)
- StageD: 设计模式实现 (缓存/排行榜/限流/UV/Geo)
- Go 代码示例与练习清单
- 构建脚本"

# 6. 推送到 GitHub
echo "[5/6] 推送到 GitHub..."

# 检查是否有 remote
if git remote get-url origin &> /dev/null; then
    echo "远程仓库已配置: $(git remote get-url origin)"
    echo "推送到 master/main 分支..."
    git push -u origin master
else
    echo ""
    echo "=== 远程仓库配置 ==="
    echo "请选择以下方式之一:"
    echo ""
    echo "方式 A: 使用 GitHub CLI (推荐)"
    echo "  1. 安装: brew install gh"
    echo "  2. 登录: gh auth login"
    echo "  3. 运行: gh repo create $REPO_NAME --private --source=. --push"
    echo ""
    echo "方式 B: 使用 Git 命令"
    echo "  1. 在 GitHub 创建空仓库: https://github.com/new"
    echo "  2. 运行以下命令:"
    echo "     git remote add origin https://github.com/YOUR_USERNAME/$REPO_NAME.git"
    echo "     git push -u origin master"
    echo ""
    echo "方式 C: 本地保留（不推送）"
    echo "  仓库已创建在本地，可稍后手动推送"
    echo ""
    
    # 提示用户选择
    read -p "请选择方式 (A/B/C): " choice
    case "$choice" in
        A|a)
            if command -v gh &> /dev/null; then
                gh repo create "$REPO_NAME" --private --source=. --push
            else
                echo "错误: gh 未安装"
                echo "请先安装: brew install gh"
                exit 1
            fi
            ;;
        B|b)
            echo "请先在 GitHub 创建仓库，然后运行:"
            echo "  git remote add origin https://github.com/YOUR_USERNAME/$REPO_NAME.git"
            echo "  git push -u origin master"
            ;;
        C|c)
            echo "本地仓库创建完成"
            ;;
        *)
            echo "无效选择，本地仓库创建完成"
            ;;
    esac
fi

echo ""
echo "=== 打包完成 ==="
echo ""
echo "后续步骤:"
echo "1. 克隆仓库: git clone https://github.com/YOUR_USERNAME/$REPO_NAME.git"
echo "2. 安装依赖: go mod tidy"
echo "3. 启动 Redis: docker run --name redis -p 6379:6379 redis:7-alpine"
echo "4. 运行示例: go run ./StageA/Main.go"
