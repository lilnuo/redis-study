# StageD 运行与测试指引

## 运行步骤

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 确保 Redis 运行

```bash
# Docker 启动
docker run --name redis-study -p 6379:6379 redis:7-alpine

# 本地启动
redis-server
```

### 3. 运行 StageD 演示

```bash
go run ./StageD/Main.go
```

## 测试

### 单元测试

```bash
go test ./StageD/... -v
```

### 单独测试某个模式

```bash
# 测试缓存模式
go test -run TestCache -v ./StageD/...

# 测试限流模式
go test -run TestLimiter -v ./StageD/...
```

## 常见问题

### Redis 连接失败

```bash
# 检查 Redis 状态
redis-cli ping
# 应返回 PONG
```

### 端口占用

```bash
# 检查 6379 端口
lsof -i :6379

# 或使用其他端口
redis-server --port 6380
```

### Go 依赖问题

```bash
# 清理并重新下载
go clean -modcache
go mod tidy
```

## 开发建议

1. **先跑通示例**: 确保 Redis 连接正常，运行 Main.go 无报错
2. **逐个练习**: 按 Exercises.md 清单逐个实现
3. **对比官方**: 不确定时查看 Redis 官方文档
4. **调试技巧**: 使用 `redis-cli MONITOR` 查看命令执行
